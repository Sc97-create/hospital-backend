package authentication

import (
	"errors"
	"testing"
	"time"

	"hospital-backend/internal/authentication/mocks"
	"hospital-backend/internal/employee"
	"hospital-backend/internal/jwt"
	rpdto "hospital-backend/internal/rolepermissions/dto"
	"hospital-backend/internal/testutil/servicetest"
	wrapError "hospital-backend/shared/error"

	"go.uber.org/mock/gomock"
)

func TestLoginCodeStore(t *testing.T) {
	store := newLoginCodeStore()
	store.Save("user-1", "123456", time.Now().Add(time.Minute))

	matched, expired := store.Match("user-1", "000000", time.Now())
	if matched || expired {
		t.Fatal("wrong code should not match")
	}
	matched, expired = store.Match("user-1", "123456", time.Now())
	if !matched || expired {
		t.Fatal("expected a matching code")
	}
	matched, _ = store.Match("user-1", "123456", time.Now())
	if matched {
		t.Fatal("used code should be removed")
	}

	store.Save("user-1", "654321", time.Now().Add(-time.Minute))
	matched, expired = store.Match("user-1", "654321", time.Now())
	if matched || !expired {
		t.Fatal("expected an expired code")
	}
}

func TestLoginWithOTP(t *testing.T) {
	log := servicetest.NopLogger()
	phone := "9876543210"
	user := employee.User{ID: "user-1", OrganisationID: "org-1", RoleID: "role-1", PhoneNumber: phone}

	t.Run("bad mobile", func(t *testing.T) {
		svc := &UserService{loginCodes: newLoginCodeStore()}
		_, err := svc.LoginWithOTP(log, "12")
		if !errors.Is(err, wrapError.ErrInvalidRequest) {
			t.Fatalf("expected invalid request, got %v", err)
		}
	})

	t.Run("no user", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		repo := mocks.NewMockUserRepository(ctrl)
		repo.EXPECT().ListActiveByPhone(log, phone).Return(nil, nil)
		svc := &UserService{Repo: repo, loginCodes: newLoginCodeStore()}
		_, err := svc.LoginWithOTP(log, phone)
		if !errors.Is(err, wrapError.ErrInvalidCredentials) {
			t.Fatalf("expected invalid credentials, got %v", err)
		}
	})

	t.Run("lookup error", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		repo := mocks.NewMockUserRepository(ctrl)
		repo.EXPECT().ListActiveByPhone(log, phone).Return(nil, errors.New("db"))
		svc := &UserService{Repo: repo, loginCodes: newLoginCodeStore()}
		_, err := svc.LoginWithOTP(log, phone)
		if !errors.Is(err, wrapError.ErrLoginFailed) {
			t.Fatalf("expected login failed, got %v", err)
		}
	})

	t.Run("two users", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		repo := mocks.NewMockUserRepository(ctrl)
		repo.EXPECT().ListActiveByPhone(log, phone).Return([]employee.User{user, user}, nil)
		svc := &UserService{Repo: repo, loginCodes: newLoginCodeStore()}
		_, err := svc.LoginWithOTP(log, phone)
		if !errors.Is(err, ErrAmbiguousPhone) {
			t.Fatalf("expected ambiguous phone, got %v", err)
		}
	})

	t.Run("success returns code", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		repo := mocks.NewMockUserRepository(ctrl)
		repo.EXPECT().ListActiveByPhone(log, phone).Return([]employee.User{user}, nil)
		svc := &UserService{Repo: repo, loginCodes: newLoginCodeStore()}
		resp, err := svc.LoginWithOTP(log, "98765-43210")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if resp.UserID != user.ID || resp.MobileNo != phone || len(resp.Code) != otpCodeDigits || resp.ExpiresInMinutes != 15 {
			t.Fatalf("unexpected response: %+v", resp)
		}
	})
}

func TestVerifyOTP(t *testing.T) {
	log := servicetest.NopLogger()
	phone := "9876543210"
	user := employee.User{ID: "user-1", OrganisationID: "org-1", RoleID: "role-1", PhoneNumber: phone}

	t.Run("bad mobile", func(t *testing.T) {
		svc := &UserService{loginCodes: newLoginCodeStore()}
		_, err := svc.VerifyOTP(log, "abc", "123456")
		if !errors.Is(err, wrapError.ErrInvalidRequest) {
			t.Fatalf("expected invalid request, got %v", err)
		}
	})

	t.Run("bad code", func(t *testing.T) {
		svc := &UserService{loginCodes: newLoginCodeStore()}
		_, err := svc.VerifyOTP(log, phone, "12")
		if !errors.Is(err, wrapError.ErrInvalidRequest) {
			t.Fatalf("expected invalid request, got %v", err)
		}
	})

	t.Run("wrong code", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		repo := mocks.NewMockUserRepository(ctrl)
		repo.EXPECT().ListActiveByPhone(log, phone).Return([]employee.User{user}, nil).Times(2)
		svc := &UserService{Repo: repo, loginCodes: newLoginCodeStore()}
		issued, err := svc.LoginWithOTP(log, phone)
		if err != nil {
			t.Fatal(err)
		}
		_, err = svc.VerifyOTP(log, phone, "000000")
		if !errors.Is(err, wrapError.ErrInvalidCredentials) {
			t.Fatalf("expected invalid credentials, got %v", err)
		}
		if issued.Code == "000000" {
			t.Fatal("fixture collided with the wrong code")
		}
	})

	t.Run("expired code", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		repo := mocks.NewMockUserRepository(ctrl)
		repo.EXPECT().ListActiveByPhone(log, phone).Return([]employee.User{user}, nil).Times(2)
		svc := &UserService{Repo: repo, loginCodes: newLoginCodeStore()}
		issued, err := svc.LoginWithOTP(log, phone)
		if err != nil {
			t.Fatal(err)
		}
		svc.loginCodes.Save(user.ID, issued.Code, time.Now().Add(-time.Minute))
		_, err = svc.VerifyOTP(log, phone, issued.Code)
		if !errors.Is(err, wrapError.ErrVerificationCodeExpired) {
			t.Fatalf("expected expired code, got %v", err)
		}
	})

	t.Run("success then reuse", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		repo := mocks.NewMockUserRepository(ctrl)
		jwtMock := mocks.NewMockJwtServicer(ctrl)
		roleMock := mocks.NewMockRolePermissionServicer(ctrl)
		repo.EXPECT().ListActiveByPhone(log, phone).Return([]employee.User{user}, nil).Times(3)
		jwtMock.EXPECT().AccessToken(user.ID, user.OrganisationID).Return("access", nil)
		jwtMock.EXPECT().FindIDByUserID(user.ID).Return("", nil)
		jwtMock.EXPECT().RefreshToken(user.OrganisationID, user.ID, "").Return(jwt.Claims{
			RefereshToken: "refresh",
			ExpiresAt:     time.Now().Add(time.Hour),
			JTI:           "jti-1",
		}, nil)
		jwtMock.EXPECT().InsertRefreshToken(gomock.Any(), gomock.Any(), user.ID, "jti-1").Return(nil)
		repo.EXPECT().UpdateLastLoginAttempt(log, user.ID, user.LastLoginAttempt+1).Return(nil)
		roleMock.EXPECT().FindModulesByRoleID(gomock.Any(), user.RoleID).Return(rpdto.RoleAccess{IsAdmin: true}, nil)

		svc := &UserService{Repo: repo, JwtService: jwtMock, RolePermissionSvc: roleMock, loginCodes: newLoginCodeStore()}
		issued, err := svc.LoginWithOTP(log, phone)
		if err != nil {
			t.Fatal(err)
		}
		resp, err := svc.VerifyOTP(log, phone, issued.Code)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if resp.Token != "access" || resp.RefreshToken != "refresh" || resp.UserID != user.ID || resp.PasswordCleared {
			t.Fatalf("unexpected session: %+v", resp)
		}
		_, err = svc.VerifyOTP(log, phone, issued.Code)
		if !errors.Is(err, wrapError.ErrInvalidCredentials) {
			t.Fatalf("expected reused code to fail, got %v", err)
		}
	})

	t.Run("replaced code", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		repo := mocks.NewMockUserRepository(ctrl)
		repo.EXPECT().ListActiveByPhone(log, phone).Return([]employee.User{user}, nil).Times(3)
		svc := &UserService{Repo: repo, loginCodes: newLoginCodeStore()}
		first, err := svc.LoginWithOTP(log, phone)
		if err != nil {
			t.Fatal(err)
		}
		second, err := svc.LoginWithOTP(log, phone)
		if err != nil {
			t.Fatal(err)
		}
		_, err = svc.VerifyOTP(log, phone, first.Code)
		if first.Code != second.Code && !errors.Is(err, wrapError.ErrInvalidCredentials) {
			t.Fatalf("expected the replaced code to fail, got %v", err)
		}
	})
}
