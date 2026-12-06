package dto

// SignupPayload registers a customer, tenant, clinic, and trial subscription.
type SignupPayload struct {
	FullName       string `json:"fullname"`
	MobileNo       string `json:"mobile_no"`
	Email          string `json:"email"`
	ClinicName     string `json:"clinic_name"`
	Pincode        string `json:"pincode"`
	FacilityTypeID string `json:"facility_type_id"`
}

// SignupResult is returned after a successful customer signup.
// Code is the verification code returned until mobile OTP delivery is wired.
type SignupResult struct {
	CustomerID     string `json:"customer_id"`
	Email          string `json:"email"`
	TenantID       string `json:"tenant_id"`
	OrganisationID string `json:"organisation_id"`
	SubscriptionID string `json:"subscription_id"`
	UserID         string `json:"user_id"`
	Status         string `json:"status"`
	Code           string `json:"code"`
	AccessToken    string `json:"access_token"`
}

// VerifyEmailPayload verifies the 6-digit signup code for the authenticated customer.
type VerifyEmailPayload struct {
	Code string `json:"code"`
}

// LoginPayload authenticates a customer by work email and password.
type LoginPayload struct {
	WorkEmail string `json:"work_email"`
	Password  string `json:"password"`
}

// LoginResult is returned after a successful customer login.
type LoginResult struct {
	CustomerID          string `json:"customer_id"`
	WorkEmail           string `json:"work_email"`
	Status              string `json:"status"`
	TenantID            string `json:"tenant_id,omitempty"`
	AccessToken         string `json:"access_token"`
	SubscriptionExpired bool   `json:"subscription_expired"`
}
