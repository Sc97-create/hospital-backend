package dto

type LoginUser struct {
	Username string `json:"user_name"`
	Password string `json:"password"`
}

// OTPLoginRequest asks for a login code for the mobile stored on users.phone_number.
type OTPLoginRequest struct {
	MobileNo string `json:"mobile_no"`
}

// OTPVerifyRequest submits the code returned by loginwithotp.
type OTPVerifyRequest struct {
	MobileNo string `json:"mobile_no"`
	Code     string `json:"code"`
}

// OTPLoginResponse returns the code so it can be copied until SMS delivery exists.
type OTPLoginResponse struct {
	Message          string `json:"message"`
	UserID           string `json:"user_id"`
	MobileNo         string `json:"mobile_no"`
	Code             string `json:"code"`
	ExpiresInMinutes int    `json:"expires_in_minutes"`
}

type UpdatePasswordRequest struct {
	Token           string `json:"token"`
	Password        string `json:"password"`
	ConfirmPassword string `json:"confirm_password"`
}

type FirstLoginPasswordRequest struct {
	Password        string `json:"password"`
	ConfirmPassword string `json:"confirm_password"`
}

type RequestPasswordResetRequest struct {
	EmailID string `json:"email_id"`
}
