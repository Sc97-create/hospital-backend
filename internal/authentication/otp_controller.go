package authentication

import (
	"errors"

	"hospital-backend/pkg/middleware"
	wrapError "hospital-backend/shared/error"
	"hospital-backend/shared/params"

	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
)

func (a *AuthController) LoginWithOTP(c *fiber.Ctx) error {
	logger := middleware.GetLogger(c)
	mobile, err := otpMobile(c)
	if err != nil {
		logger.Warn("otp login request invalid", zap.Error(err))
		return wrapError.Wrap(wrapError.ErrInvalidRequest, c, fiber.StatusBadRequest)
	}
	resp, err := a.AuthService.LoginWithOTP(logger, mobile)
	if err != nil {
		return wrapError.Wrap(otpClientError(err), c, otpHTTPStatus(err))
	}
	return c.Status(fiber.StatusOK).JSON(resp)
}

func (a *AuthController) VerifyOTP(c *fiber.Ctx) error {
	logger := middleware.GetLogger(c)
	mobile, code, err := otpVerifyFields(c)
	if err != nil {
		logger.Warn("otp verify request invalid", zap.Error(err))
		return wrapError.Wrap(wrapError.ErrInvalidRequest, c, fiber.StatusBadRequest)
	}
	resp, err := a.AuthService.VerifyOTP(logger, mobile, code)
	if err != nil {
		return wrapError.Wrap(otpClientError(err), c, otpHTTPStatus(err))
	}
	a.setRefreshToken(c, resp.RefreshToken)
	return c.Status(fiber.StatusOK).JSON(resp)
}

func otpMobile(c *fiber.Ctx) (string, error) {
	payload, err := params.New(c)
	if err != nil {
		return "", err
	}
	mobile, err := payload.Getstring("mobile_no")
	if err != nil {
		return "", err
	}
	return mobile, nil
}

func otpVerifyFields(c *fiber.Ctx) (string, string, error) {
	payload, err := params.New(c)
	if err != nil {
		return "", "", err
	}
	mobile, err := payload.Getstring("mobile_no")
	if err != nil {
		return "", "", err
	}
	code, err := payload.Getstring("code")
	if err != nil {
		return "", "", err
	}
	return mobile, code, nil
}

func otpHTTPStatus(err error) int {
	switch {
	case errors.Is(err, wrapError.ErrInvalidRequest), errors.Is(err, wrapError.ErrVerificationCodeExpired):
		return fiber.StatusBadRequest
	case errors.Is(err, wrapError.ErrInvalidCredentials):
		return fiber.StatusUnauthorized
	case errors.Is(err, ErrAmbiguousPhone):
		return fiber.StatusConflict
	default:
		return fiber.StatusInternalServerError
	}
}

func otpClientError(err error) error {
	if errors.Is(err, ErrAmbiguousPhone) {
		return wrapError.ErrInvalidRequest
	}
	return err
}
