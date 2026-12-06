# LLD: signup creates customer, tenant, organisation, and trial subscription

`POST /api/v1/central/customer/signup`

No code changes until this LLD is confirmed. Existing plan and subscription rules stay. Signup is the only new orchestrator.

## Request

```json
{
  "fullname": "Ada Lovelace",
  "mobile_no": "9876543210",
  "email": "ada@acme.com",
  "clinic_name": "Acme Clinic",
  "pincode": "560001",
  "facility_type_id": "6f1c0c3e-1a2b-4c5d-8e9f-0a1b2c3d4e5f"
}
```

| JSON key | Lands on |
|---|---|
| `fullname` | `customers.full_name` |
| `email` | `customers.work_email` (column name unchanged, unique, stored lower-case) |
| `mobile_no` | `customers.mobile_no` (new, unique, normalised) |
| `clinic_name` | `organisations.hospital_name` and `tenants.name` |
| `pincode` | `organisations.pincode` (new) |
| `facility_type_id` | `organisations.facility_type_id` |

`clinic_name` and `pincode` are not copied onto `customers`. The organisation row is the clinic record.

The client does not send `tenant_type` or `organisation_type`. Signup writes them:

| Column | Value |
|---|---|
| `tenants.tenant_type` | `private hospital` |
| `organisations.organisation_type` | `clinic` |

Both values already exist in the allowed sets used by tenant and organisation validation.

## Still open

1. **Password.** The body has no password. `customers.password_hash` is `NOT NULL`, and `POST /api/v1/central/customer/login` still checks that hash. Proposed: signup writes a random hash and does not return or email it. Customer login cannot succeed until a later set-password step. Hospital-admin temp password is a separate user, created after commit.
2. **Verification delivery.** Signup does not send email. The 6-digit code is stored and returned in the signup response until mobile OTP is added. The access token is still issued after commit. A token failure cannot roll the database back.

## What one signup writes

```mermaid
sequenceDiagram
    participant API as POST /central/customer/signup
    participant TX as Central DB transaction
    participant Mail as Token

    API->>API: validate body
    API->>TX: begin
    API->>TX: insert tenants (name = clinic_name, status = pending)
    API->>TX: insert organisations (hospital_name, pincode, clinic, facility_type_id)
    API->>TX: link departments for that facility type
    API->>TX: insert customers (tenant_id set)
    API->>TX: insert subscriptions (existing free-trial row)
    API->>TX: set tenants.status = active
    API->>TX: insert customer_signup_codes
    alt any step fails
        API->>TX: rollback
    else all succeed
        API->>TX: commit
        API->>Mail: issue access token and return the verification code
    end
```

Order matches current foreign-key direction: tenant, then organisation and customer, then subscription.

| Step | Reuses | Signup-specific |
|---|---|---|
| Tenant | `tenants.Tenant` shape, status `pending` then `active` | Name is `clinic_name`. `tenant_type` is `private hospital`. No address. Does not call `CreateTenant` (that method commits its own transaction and requires address). |
| Organisation | `OrganisationRepo.Create(tx)` and `DepartmentService.LinkByFacilityTypeID(tx)` | `hospital_name`, `pincode`, `is_primary=true`, `status=active`, `organisation_type=clinic`, `facility_type_id` from the body. Department link runs in the same transaction. A link failure rolls signup back. `license_number`, `license_expiry`, `gstin`, `address`, `data_sharing` stay null. Does not call `AddOrganisation`, which commits when it owns the transaction. |
| Customer | email uniqueness, verification-code row, bcrypt column | New mobile uniqueness. `tenant_id` is set in the same insert. |
| Subscription | Seeded plan name `free trial`. `buildSubscription` already sets status `active`, price `0`, billing cycle `7d`, `start_at=now`, `end_at=now+7 days`. No Razorpay order. | Lookup plan with existing `PlanRepo.GetByName("free trial")`. Insert with `SubscriptionRepo.Create(log, tx, sub)`. Missing seed plan rolls the signup back. A new plan row is not created per customer. |
| Tenant activate | Same status write as `TenantRepo.UpdateStatusByID` | Pass the signup `tx`. Current `CreateSubscription` calls `Activate` with a nil transaction, which would commit on another connection and would not roll back with the customer. |

`POST /api/v1/central/subscription/create` and `POST /api/v1/central/subscription/update` stay as they are, including paid billing cycles `3`, `6`, and `12` and Razorpay. Signup does not go through those handlers.

Hospital-admin provisioning stays after commit, same as tenant create today. It writes the hospital user database, so it cannot join this transaction. `firstUserFromCustomer` will pass `customers.mobile_no` into `MobileNumber`.

## Organisation model

Comments on `central/organisations/models.go`:

| Field today | Tag today | Change |
|---|---|---|
| `LegalEntityName` `legal_entity_name` `varchar(255)` | no `not null` | Rename column, struct, and JSON to `hospital_name`. Signup requires it via `clinic_name`. |
| `LicenseNumber` | `varchar(100)`, no `not null` | Keep optional. Signup sends nothing. |
| `LicenseExpiry` | `*time.Time` | Already optional. Signup sends nothing. |
| `GSTIN` | `varchar(20)`, no `not null` | Keep optional. Signup sends nothing. |
| `Address` | `jsonb` value, not a pointer | AutoMigrate can create this `NOT NULL`. Migration drops `NOT NULL`. Signup writes SQL `NULL`. Pincode is a real column, not a key inside the address JSON. |
| `DataSharing` | `jsonb` value, not a pointer | Same `DROP NOT NULL`. Signup writes SQL `NULL`. |
| `FacilityTypeID` | `*uuid` | Required on signup and on the public organisation add API. Signup rejects a missing or non-UUID value with `400` before the transaction starts. |

`OrganisationPayload`, organisation responses, tenant create/update payloads, and the raw SQL in `central/organisations/services.go` switch `legal_entity_name` to `hospital_name`. Tenant create stops requiring `address1`, `city`, and `state`. License, GSTIN, address, and data sharing stay accepted on later update APIs when the client sends them.

## Schema

Next migration: `shared/migration/sql/000010_signup_clinic_profile.up.sql`.

```sql
ALTER TABLE organisations RENAME COLUMN legal_entity_name TO hospital_name;

ALTER TABLE organisations
  ADD COLUMN IF NOT EXISTS pincode varchar(6);

ALTER TABLE organisations
  ALTER COLUMN license_number DROP NOT NULL,
  ALTER COLUMN license_expiry DROP NOT NULL,
  ALTER COLUMN gstin DROP NOT NULL,
  ALTER COLUMN address DROP NOT NULL,
  ALTER COLUMN data_sharing DROP NOT NULL;

ALTER TABLE customers
  ADD COLUMN IF NOT EXISTS mobile_no varchar(15);

CREATE UNIQUE INDEX IF NOT EXISTS idx_customers_mobile_no
  ON customers (mobile_no)
  WHERE mobile_no IS NOT NULL AND mobile_no <> '';
```

Down migration reverses the rename, drops `pincode` and `mobile_no`, and does not put `NOT NULL` back on license, GSTIN, address, or data sharing.

GORM models match these columns. `customers.full_name` and `customers.work_email` stay.

## Signup service

`CustomerService` gets the shared `*gorm.DB` plus the existing tenant repository, organisation repository, plan repository, and subscription repository. Container wiring in `central/container/container.go` passes those in. Signup does not construct a second plan or subscription implementation.

`Signup`:

1. Validate: non-empty `fullname` (max 255), `IsValidEmail`, `NormalizeMobile` (digits, length 10–15), non-empty `clinic_name` (max 255), pincode of 6 digits with a non-zero first digit, and `facility_type_id` as a UUID.
2. `Begin`. On begin failure return `500`.
3. Reject duplicate email or mobile with `409` / `customer already exists`.
4. Insert tenant, organisation, customer, subscription, tenant activation, and signup code on that `tx`.
5. On any error `Rollback` and return the domain error (`400`, `409`, or `500`). No partial customer row remains.
6. `Commit`.
7. Issue the access token.
8. Return the stored verification code in the response. Do not enqueue email. Mobile OTP replaces this later. The enqueue helper stays in the service for that change.

Customer and signup-code repository methods gain a `*gorm.DB` argument, same pattern as `SubscriptionRepo.Create` and `TenantRepo.Create`. A nil transaction keeps current callers on the repo database.

Response:

```json
{
  "message": "customer signed up successfully",
  "customer_id": "...",
  "email": "ada@acme.com",
  "tenant_id": "...",
  "organisation_id": "...",
  "subscription_id": "...",
  "user_id": "...",
  "status": "active",
  "code": "123456",
  "access_token": "..."
}
```

Logs use ids and `reason` only.

## Tests

- Signup service: validation failures, including a missing or bad `facility_type_id`, duplicate email, duplicate mobile, missing free-trial plan, organisation insert failure, department-link failure, subscription insert failure. Each failure asserts rollback (no leftover customer). Success asserts tenant type `private hospital`, organisation type `clinic`, the request `facility_type_id`, `hospital_name`, `pincode`, null address and data sharing, one customer, one active `7d` subscription, and tenant status `active`.
- Signup controller: missing each key, including `facility_type_id`, returns `400`. Full body returns `200` with the ids above.
- Organisation and tenant tests that select or send `legal_entity_name` use `hospital_name`.
- Subscription create/update tests stay on the public methods and still cover paid orders and the free-trial branch.

## Left unchanged

- Login body (`work_email`, `password`) and `POST /central/customer/verifyEmail`.
- Plan seed rows (`free trial`, `standard`) and paid subscription pricing.
- Public organisation add still requires `facility_type_id`.
- Razorpay checkout and subscription update.
