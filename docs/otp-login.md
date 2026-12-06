# LLD: OTP login against `users`

Hospital login by the mobile number stored on `users`. This pass returns the 6-digit code in the API response so the user can copy it. SMS delivery is a later swap on the same request and verify flow. Username and password login stays.

This is not central customer login. `POST /api/v1/central/customer/login` and `POST /api/v1/central/customer/verifyEmail` stay as they are. Signup still returns `user_id` from the `users` row created for the hospital admin. That row is the account this OTP logs in.

## Account

`users.phone_number` holds the mobile. Employee create writes the normalised `mobile_number` into `phone_number`. Signup’s first user does the same from `customers.mobile_no`.

`users.phone_number` is not unique today. Request OTP proceeds only when exactly one active row matches the normalised number.

| Matches | Result |
|---|---|
| 0 | `401` / `invalid credentials` |
| 1 and `is_active = true` | Create the code |
| More than 1 | `409` / `invalid request` |

Inactive users are not a match. The client cannot tell a missing number from an inactive one.

## This pass

Two public routes next to the existing login. Neither requires a JWT. Add both paths to `PublicRoutes` in `pkg/middleware/rbac_routes.go` when they are built.

| Method | Path | Purpose |
|---|---|---|
| `POST` | `/api/v1/authentication/loginwithotp` | Create a login code for one active user and return it |
| `POST` | `/api/v1/authentication/verifyotp` | Check the code and return the same session as password login |

`POST /api/v1/authentication/login` stays `user_name` + `password`.

```mermaid
sequenceDiagram
    participant Client
    participant API as Authentication API
    participant DB as users

    Client->>API: POST /loginwithotp mobile_no
    API->>DB: find one active user by phone_number
    API->>API: store code in memory against user_id
    API-->>Client: user_id and code
    Client->>API: POST /verifyotp mobile_no and code
    API->>API: match the in-memory code
    API-->>Client: token, user_id, organisation_id, role, permissions
```

### Request OTP

```json
{
  "mobile_no": "9876543210"
}
```

`mobile_no` is normalised with `internal/employee/utils.NormalizeMobile` (digits, length 10–15, optional leading `+`). A bad number is `400` / `invalid request`.

Lookup:

```sql
SELECT id, organisation_id, role_id, is_active
FROM users
WHERE phone_number = $1
  AND is_active = true
```

Success stores one row and returns the code the user copies. It is not emailed.

```json
{
  "message": "otp created",
  "user_id": "...",
  "mobile_no": "9876543210",
  "code": "123456",
  "expires_in_minutes": 15
}
```

Logs record `user_id` and `reason` only.

### Verify OTP

```json
{
  "mobile_no": "9876543210",
  "code": "482913"
}
```

Both fields are required. The code is exactly 6 digits. Lookup is the in-memory code stored for that `user_id`.

| Case | HTTP | Error |
|---|---|---|
| Unknown mobile, inactive user, or no matching code | 401 | `invalid credentials` |
| More than one active user for the mobile | 409 | `invalid request` |
| `expires_at` is in the past | 400 | `verification code expired` |
| Token or role lookup fails | 500 | `login failed` |

Success reuses `UserService.Login` after the password check. Same access token (`user_id` + `organisation_id`), same refresh-token create or update, same `last_login_attempt` increment, same role permissions. The controller sets the `refresh_token` cookie the way `AuthController.Login` does.

```json
{
  "message": "Login successful",
  "token": "...",
  "user_id": "...",
  "organisation_id": "...",
  "role_id": "...",
  "is_admin": true,
  "permissions": [],
  "password_cleared": false
}
```

`password_cleared` is false. OTP does not clear `temp_password` and does not compare `password_hash`.

A used code is deleted and cannot be used again. A new `loginwithotp` for the same `user_id` replaces the previous code. The store is process memory: it does not survive a restart and is not shared across instances. A table can replace it later. Signup codes in `customer_signup_codes` stay on the customer and cannot open a hospital session.

## Storage

In-memory map keyed by `users.id`. No table in this pass.

| Field | Notes |
|---|---|
| `user_id` | `users.id` |
| `code` | Plain 6-digit code |
| `expires_at` | `now + 15` minutes |

The code generator is a 6-digit crypto random value. A matching code is removed on verify. An expired match is removed and returns `verification code expired`. A wrong code leaves the stored code in place.

## Service shape

`internal/authentication` owns the flow. The controller binds JSON, sets the refresh cookie, and maps errors. The service owns the rules.

`UserRepository` gains `ListActiveByPhone(log, phone) ([]employee.User, error)` reading `id`, `organisation_id`, `role_id`, `is_active`, `phone_number`, `last_login_attempt`.

`loginwithotp` writes the code into the in-memory store. `verifyotp` matches it, then calls the existing token, refresh, last-login, and role-access steps used by `Login`. Password comparison stays only on `Login`.

## SMS later

The notification worker sends email only. `internal/notifications` registers `EmailChannel` (`EMAIL`). `PPayload` stores `recipient_email`. The worker calls `factory.Get(channel)` and `sender.Send` with that email. There is no SMS sender.

When SMS is added, `loginwithotp` keeps the same body. The response drops `code`. Delivery moves to the worker. The in-memory store can be swapped for a table at the same time.

1. Add channel `SMS` next to `EmailChannel`.
2. Add `recipient_phone` on `PPayload`. The worker passes that value as `dto.Request.Recipient` when the channel is `SMS`. Email notifications keep using `recipient_email`.
3. Register an SMS sender on the factory in `internal/notifications/module`, beside the Resend email sender. The sender talks to the SMS provider. The provider is chosen when the integration starts. The login service does not call the provider.
4. Add notification type `user_login_otp`. The template data is `verification_code` and `expiry_minutes`, which already exist on `notificationdto.NotificationModel`.
5. After the login-code insert commits, enqueue one notification. `organisation_id` is the user’s organisation. `employee_id` is `users.id`.

```json
{
  "notification_type": "user_login_otp",
  "channel": "SMS",
  "recipient_phone": "9876543210",
  "organisation_id": "...",
  "employee_id": "...",
  "verification_code": "482913",
  "expiry_minutes": "15"
}
```

6. `loginwithotp` response becomes:

```json
{
  "message": "otp sent",
  "expires_in_minutes": 15
}
```

No `code` and no `user_id`. Unknown, inactive, and ambiguous mobiles return that same body so the client cannot learn whether the number is registered. That generic response waits until the code is no longer in the HTTP body.

Enqueue failure after the code is stored returns `500`. The code remains in memory and can be requested again. Verify is unchanged.

## Tests

- `loginwithotp`: bad mobile `400`, no active user `401`, two active users with the same phone `409`, success returns a 6-digit `code` stored in memory for 15 minutes.
- `verifyotp`: wrong code `401`, expired code `400`, second submit of the same code `401`, success returns `token`, `user_id`, `organisation_id`, `role_id`, and permissions, and sets the refresh cookie.
- `POST /authentication/login` tests stay on `user_name` and `password`.

## Left unchanged in this pass

- `POST /api/v1/authentication/login`.
- Central customer login, signup `code`, and `customer_signup_codes`.
- `users.password_hash` and `users.temp_password`.
- Notification factory, worker, and email channel. SMS is the follow-up above.
