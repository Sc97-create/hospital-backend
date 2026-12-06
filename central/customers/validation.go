package customers

import (
	"strings"
	"unicode"

	dto "hospital-backend/central/customers/dto"
	emputils "hospital-backend/internal/employee/utils"
	wrapError "hospital-backend/shared/error"

	"github.com/google/uuid"
)

const (
	minPasswordLen   = 8
	maxSignupNameLen = 255
)

func normalizeSignup(payload dto.SignupPayload) (signupProfile, error) {
	profile := signupProfile{
		FullName:       strings.TrimSpace(payload.FullName),
		Email:          strings.ToLower(strings.TrimSpace(payload.Email)),
		ClinicName:     strings.TrimSpace(payload.ClinicName),
		Pincode:        strings.TrimSpace(payload.Pincode),
		FacilityTypeID: strings.TrimSpace(payload.FacilityTypeID),
	}
	mobile, mobileOK := emputils.NormalizeMobile(payload.MobileNo)
	if !validSignupProfile(profile, mobileOK) {
		return signupProfile{}, wrapError.ErrInvalidRequest
	}
	if _, err := uuid.Parse(profile.FacilityTypeID); err != nil {
		return signupProfile{}, wrapError.ErrInvalidRequest
	}
	profile.Mobile = mobile
	return profile, nil
}

func validSignupProfile(profile signupProfile, mobileOK bool) bool {
	if profile.FullName == "" || len(profile.FullName) > maxSignupNameLen {
		return false
	}
	if !emputils.IsValidEmail(profile.Email) {
		return false
	}
	if !mobileOK {
		return false
	}
	if profile.ClinicName == "" || len(profile.ClinicName) > maxSignupNameLen {
		return false
	}
	return validPincode(profile.Pincode)
}

func validPincode(value string) bool {
	if len(value) != 6 || value[0] == '0' {
		return false
	}
	for _, r := range value {
		if !unicode.IsDigit(r) {
			return false
		}
	}
	return true
}

func validateLoginPayload(payload dto.LoginPayload) error {
	email := strings.TrimSpace(payload.WorkEmail)
	if email == "" || !strings.Contains(email, "@") {
		return wrapError.ErrInvalidRequest
	}
	if len(payload.Password) < minPasswordLen {
		return wrapError.ErrInvalidRequest
	}
	return nil
}
