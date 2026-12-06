package authentication

import (
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
	"time"

	"hospital-backend/internal/authentication/dto"
	"hospital-backend/internal/employee"
	emputils "hospital-backend/internal/employee/utils"
	"hospital-backend/pkg/constants"
	wrapError "hospital-backend/shared/error"

	"go.uber.org/zap"
)

const otpCodeDigits = 6

// ErrAmbiguousPhone is more than one active user for the same phone_number.
var ErrAmbiguousPhone = errors.New("invalid request")

func (a *UserService) LoginWithOTP(log *zap.Logger, mobile string) (dto.OTPLoginResponse, error) {
	log = ensureLog(log)
	phone, err := normaliseOTPMobile(mobile)
	if err != nil {
		log.Warn("otp login failed", zap.String("reason", "validation"))
		return dto.OTPLoginResponse{}, err
	}
	user, err := a.oneActiveUserByPhone(log, phone)
	if err != nil {
		return dto.OTPLoginResponse{}, err
	}
	code, err := newLoginCode()
	if err != nil {
		log.Error("otp login failed", zap.String("user_id", user.ID), zap.String("reason", "code_generate"), zap.Error(err))
		return dto.OTPLoginResponse{}, wrapError.ErrLoginFailed
	}
	expires := time.Now().Add(time.Duration(constants.CustomerEmailVerifyExpiryMinutes) * time.Minute)
	a.loginCodes.Save(user.ID, code, expires)
	log.Info("otp login code created", zap.String("user_id", user.ID))
	return dto.OTPLoginResponse{
		Message:          "otp created",
		UserID:           user.ID,
		MobileNo:         phone,
		Code:             code,
		ExpiresInMinutes: constants.CustomerEmailVerifyExpiryMinutes,
	}, nil
}

func (a *UserService) VerifyOTP(log *zap.Logger, mobile, code string) (dto.LoginResponse, error) {
	log = ensureLog(log)
	phone, err := normaliseOTPMobile(mobile)
	if err != nil {
		log.Warn("otp verify failed", zap.String("reason", "validation"))
		return dto.LoginResponse{}, err
	}
	if len(code) != otpCodeDigits {
		log.Warn("otp verify failed", zap.String("reason", "validation"))
		return dto.LoginResponse{}, wrapError.ErrInvalidRequest
	}
	user, err := a.oneActiveUserByPhone(log, phone)
	if err != nil {
		return dto.LoginResponse{}, err
	}
	if err = a.consumeLoginCode(log, user.ID, code); err != nil {
		return dto.LoginResponse{}, err
	}
	return a.issueLoginSession(log, user, false)
}

func (a *UserService) oneActiveUserByPhone(log *zap.Logger, phone string) (*employee.User, error) {
	users, err := a.Repo.ListActiveByPhone(log, phone)
	if err != nil {
		log.Error("otp login failed", zap.String("reason", "user_lookup"), zap.Error(err))
		return nil, wrapError.ErrLoginFailed
	}
	if len(users) == 0 {
		log.Warn("otp login failed", zap.String("reason", "user_not_found"))
		return nil, wrapError.ErrInvalidCredentials
	}
	if len(users) > 1 {
		log.Warn("otp login failed", zap.String("reason", "ambiguous_phone"))
		return nil, ErrAmbiguousPhone
	}
	user := users[0]
	return &user, nil
}

func (a *UserService) consumeLoginCode(log *zap.Logger, userID, code string) error {
	matched, expired := a.loginCodes.Match(userID, code, time.Now())
	if expired {
		log.Warn("otp verify failed", zap.String("user_id", userID), zap.String("reason", "code_expired"))
		return wrapError.ErrVerificationCodeExpired
	}
	if !matched {
		log.Warn("otp verify failed", zap.String("user_id", userID), zap.String("reason", "invalid_code"))
		return wrapError.ErrInvalidCredentials
	}
	return nil
}

func normaliseOTPMobile(mobile string) (string, error) {
	phone, ok := emputils.NormalizeMobile(mobile)
	if !ok {
		return "", wrapError.ErrInvalidRequest
	}
	return phone, nil
}

func newLoginCode() (string, error) {
	max := big.NewInt(1_000_000)
	n, err := rand.Int(rand.Reader, max)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%06d", n.Int64()), nil
}
