package customers

import (
	"crypto/rand"
	"encoding/hex"
	"strings"
	"time"

	dto "hospital-backend/central/customers/dto"
	"hospital-backend/central/organisations"
	"hospital-backend/central/plans"
	"hospital-backend/central/subscriptions"
	"hospital-backend/central/tenants"
	"hospital-backend/pkg/constants"
	wrapError "hospital-backend/shared/error"

	"github.com/google/uuid"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

const (
	signupTenantType       = "private hospital"
	signupOrganisationType = "clinic"
)

// facilityDepartmentLinker copies facility departments inside the caller's transaction.
// The caller owns commit and rollback.
type facilityDepartmentLinker interface {
	LinkByFacilityTypeID(log *zap.Logger, tx *gorm.DB, organisationID, facilityTypeID string) error
}

// hospitalAdminProvisioner creates the hospital admin after the central transaction commits.
type hospitalAdminProvisioner interface {
	ProvisionHospitalAdmin(log *zap.Logger, tenantID, organisationID string) (string, error)
}

type signupProfile struct {
	FullName       string
	Email          string
	Mobile         string
	ClinicName     string
	Pincode        string
	FacilityTypeID string
}

type signupRecords struct {
	CustomerID     string
	Email          string
	TenantID       string
	OrganisationID string
	SubscriptionID string
	Status         string
	Code           string
}

func (s *CustomerService) Signup(log *zap.Logger, payload dto.SignupPayload) (dto.SignupResult, error) {
	log = ensureLog(log)
	profile, err := normalizeSignup(payload)
	if err != nil {
		log.Warn("customer signup failed", zap.String("reason", "validation"))
		return dto.SignupResult{}, wrapError.ErrInvalidRequest
	}
	if err := s.ensureSignupDeps(log); err != nil {
		return dto.SignupResult{}, err
	}

	tx := s.DB.Begin()
	if tx.Error != nil {
		log.Error("customer signup failed", zap.String("reason", "begin_tx"), zap.Error(tx.Error))
		return dto.SignupResult{}, wrapError.ErrCustomerCreateFailed
	}
	records, err := s.persistSignup(log, tx, profile)
	if err != nil {
		_ = tx.Rollback()
		return dto.SignupResult{}, err
	}
	if err := tx.Commit().Error; err != nil {
		log.Error("customer signup failed", zap.String("reason", "commit_tx"), zap.Error(err))
		return dto.SignupResult{}, wrapError.ErrCustomerCreateFailed
	}
	return s.finishSignup(log, records)
}

func (s *CustomerService) ensureSignupDeps(log *zap.Logger) error {
	if s.DB == nil || s.Tenants == nil || s.Orgs == nil || s.Plans == nil || s.Subs == nil || s.Departments == nil {
		log.Error("customer signup failed", zap.String("reason", "missing_deps"))
		return wrapError.ErrCustomerCreateFailed
	}
	return nil
}

func (s *CustomerService) persistSignup(log *zap.Logger, tx *gorm.DB, profile signupProfile) (signupRecords, error) {
	if err := s.rejectExistingSignup(log, tx, profile); err != nil {
		return signupRecords{}, err
	}
	tenantID, err := s.insertSignupTenant(log, tx, profile.ClinicName)
	if err != nil {
		return signupRecords{}, err
	}
	orgID, err := s.insertSignupOrganisation(log, tx, tenantID, profile)
	if err != nil {
		return signupRecords{}, err
	}
	if err := s.linkSignupDepartments(log, tx, orgID, profile.FacilityTypeID); err != nil {
		return signupRecords{}, err
	}
	customer, err := s.insertSignupCustomer(log, tx, tenantID, profile)
	if err != nil {
		return signupRecords{}, err
	}
	subID, err := s.insertSignupTrial(log, tx, tenantID)
	if err != nil {
		return signupRecords{}, err
	}
	if err := s.activateSignupTenant(log, tx, tenantID); err != nil {
		return signupRecords{}, err
	}
	code, err := s.saveSignupCode(log, tx, customer.ID)
	if err != nil {
		return signupRecords{}, err
	}
	return signupRecords{
		CustomerID:     customer.ID,
		Email:          customer.WorkEmail,
		TenantID:       tenantID,
		OrganisationID: orgID,
		SubscriptionID: subID,
		Status:         customer.Status,
		Code:           code,
	}, nil
}

func (s *CustomerService) rejectExistingSignup(log *zap.Logger, tx *gorm.DB, profile signupProfile) error {
	emailTaken, err := s.Repo.ExistsByWorkEmail(log, tx, profile.Email)
	if err != nil {
		log.Error("customer signup failed", zap.String("reason", "email_lookup"), zap.Error(err))
		return wrapError.ErrCustomerCreateFailed
	}
	if emailTaken {
		log.Warn("customer signup failed", zap.String("reason", "email_exists"))
		return wrapError.ErrCustomerAlreadyExists
	}
	mobileTaken, err := s.Repo.ExistsByMobile(log, tx, profile.Mobile)
	if err != nil {
		log.Error("customer signup failed", zap.String("reason", "mobile_lookup"), zap.Error(err))
		return wrapError.ErrCustomerCreateFailed
	}
	if mobileTaken {
		log.Warn("customer signup failed", zap.String("reason", "mobile_exists"))
		return wrapError.ErrCustomerAlreadyExists
	}
	return nil
}

func (s *CustomerService) insertSignupTenant(log *zap.Logger, tx *gorm.DB, clinicName string) (string, error) {
	now := time.Now()
	tenant := tenants.Tenant{
		ID:         uuid.NewString(),
		Name:       clinicName,
		TenantType: signupTenantType,
		Status:     constants.StatusPending,
		CreatedAt:  now,
		UpdatedAt:  now,
	}
	if err := s.Tenants.Create(log, tx, tenant); err != nil {
		log.Error("customer signup failed", zap.String("reason", "tenant_create"), zap.Error(err))
		return "", wrapError.ErrTenantCreateFailed
	}
	return tenant.ID, nil
}

func (s *CustomerService) insertSignupOrganisation(log *zap.Logger, tx *gorm.DB, tenantID string, profile signupProfile) (string, error) {
	now := time.Now()
	facilityID := profile.FacilityTypeID
	org := organisations.Organisation{
		ID:               uuid.NewString(),
		TenantID:         tenantID,
		IsPrimary:        true,
		HospitalName:     profile.ClinicName,
		OrganisationType: signupOrganisationType,
		FacilityTypeID:   &facilityID,
		Pincode:          profile.Pincode,
		Status:           constants.StatusActive,
		CreatedAt:        now,
		UpdatedAt:        now,
	}
	if err := s.Orgs.Create(log, tx, org); err != nil {
		log.Error("customer signup failed", zap.String("tenant_id", tenantID), zap.String("reason", "org_create"), zap.Error(err))
		return "", wrapError.ErrOrganisationCreateFailed
	}
	return org.ID, nil
}

func (s *CustomerService) linkSignupDepartments(log *zap.Logger, tx *gorm.DB, organisationID, facilityTypeID string) error {
	if err := s.Departments.LinkByFacilityTypeID(log, tx, organisationID, facilityTypeID); err != nil {
		log.Error("customer signup failed",
			zap.String("organisation_id", organisationID),
			zap.String("facility_type_id", facilityTypeID),
			zap.String("reason", "link_departments"),
			zap.Error(err),
		)
		return wrapError.ErrOrganisationCreateFailed
	}
	return nil
}

func (s *CustomerService) insertSignupCustomer(log *zap.Logger, tx *gorm.DB, tenantID string, profile signupProfile) (Customer, error) {
	hash, err := randomPasswordHash()
	if err != nil {
		log.Error("customer signup failed", zap.String("reason", "hash_password"), zap.Error(err))
		return Customer{}, wrapError.ErrCustomerCreateFailed
	}
	now := time.Now()
	customer := Customer{
		ID:           uuid.NewString(),
		FullName:     profile.FullName,
		WorkEmail:    profile.Email,
		MobileNo:     profile.Mobile,
		PasswordHash: hash,
		Status:       constants.StatusActive,
		TenantID:     &tenantID,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if err := s.Repo.Create(log, tx, customer); err != nil {
		if isUniqueViolation(err) {
			log.Warn("customer signup failed", zap.String("reason", "duplicate"))
			return Customer{}, wrapError.ErrCustomerAlreadyExists
		}
		log.Error("customer signup failed", zap.String("reason", "db_create"), zap.Error(err))
		return Customer{}, wrapError.ErrCustomerCreateFailed
	}
	return customer, nil
}

func (s *CustomerService) insertSignupTrial(log *zap.Logger, tx *gorm.DB, tenantID string) (string, error) {
	plan, err := s.Plans.GetByName(log, plans.PlanNameFreeTrial)
	if err != nil {
		log.Error("customer signup failed", zap.String("tenant_id", tenantID), zap.String("reason", "plan_lookup"), zap.Error(err))
		return "", wrapError.ErrSubscriptionCreateFailed
	}
	sub, err := subscriptions.NewFreeTrial(plan, tenantID)
	if err != nil {
		log.Error("customer signup failed", zap.String("tenant_id", tenantID), zap.String("reason", "trial_build"), zap.Error(err))
		return "", wrapError.ErrSubscriptionCreateFailed
	}
	if err := s.Subs.Create(log, tx, sub); err != nil {
		log.Error("customer signup failed", zap.String("tenant_id", tenantID), zap.String("reason", "subscription_create"), zap.Error(err))
		return "", wrapError.ErrSubscriptionCreateFailed
	}
	return sub.ID, nil
}

func (s *CustomerService) activateSignupTenant(log *zap.Logger, tx *gorm.DB, tenantID string) error {
	if err := s.Tenants.UpdateStatusByID(log, tx, tenantID, constants.StatusActive); err != nil {
		log.Error("customer signup failed", zap.String("tenant_id", tenantID), zap.String("reason", "tenant_activate"), zap.Error(err))
		return wrapError.ErrTenantUpdateFailed
	}
	return nil
}

func (s *CustomerService) saveSignupCode(log *zap.Logger, tx *gorm.DB, customerID string) (string, error) {
	code, err := generateSignupCode()
	if err != nil {
		log.Error("customer signup failed", zap.String("customer_id", customerID), zap.String("reason", "code_generate"), zap.Error(err))
		return "", wrapError.ErrCustomerCreateFailed
	}
	now := time.Now()
	row := SignupCode{
		ID:        uuid.NewString(),
		UserID:    customerID,
		Code:      code,
		ExpiresAt: now.Add(time.Duration(constants.CustomerEmailVerifyExpiryMinutes) * time.Minute),
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := s.Repo.CreateSignupCode(log, tx, row); err != nil {
		log.Error("customer signup failed", zap.String("customer_id", customerID), zap.String("reason", "code_persist"), zap.Error(err))
		return "", wrapError.ErrCustomerCreateFailed
	}
	return code, nil
}

func (s *CustomerService) finishSignup(log *zap.Logger, records signupRecords) (dto.SignupResult, error) {
	token, err := s.issueSignupToken(log, records.CustomerID)
	if err != nil {
		return dto.SignupResult{}, err
	}
	userID, err := s.provisionSignupAdmin(log, records)
	if err != nil {
		return dto.SignupResult{}, err
	}
	log.Info("customer signup success",
		zap.String("customer_id", records.CustomerID),
		zap.String("user_id", userID),
		zap.String("tenant_id", records.TenantID),
		zap.String("organisation_id", records.OrganisationID),
		zap.String("subscription_id", records.SubscriptionID),
	)
	return dto.SignupResult{
		CustomerID:     records.CustomerID,
		Email:          records.Email,
		TenantID:       records.TenantID,
		OrganisationID: records.OrganisationID,
		SubscriptionID: records.SubscriptionID,
		UserID:         userID,
		Status:         records.Status,
		Code:           records.Code,
		AccessToken:    token,
	}, nil
}

func (s *CustomerService) issueSignupToken(log *zap.Logger, customerID string) (string, error) {
	if s.API == nil {
		log.Error("customer signup failed", zap.String("customer_id", customerID), zap.String("reason", "token_client"))
		return "", wrapError.ErrCustomerCreateFailed
	}
	token, err := s.API.AccessToken(customerID, "")
	if err != nil {
		log.Error("customer signup failed", zap.String("customer_id", customerID), zap.String("reason", "issue_token"), zap.Error(err))
		return "", wrapError.ErrCustomerCreateFailed
	}
	return token, nil
}

func (s *CustomerService) provisionSignupAdmin(log *zap.Logger, records signupRecords) (string, error) {
	if s.Admin == nil {
		log.Error("customer signup failed",
			zap.String("organisation_id", records.OrganisationID),
			zap.String("reason", "hospital_admin_missing"),
		)
		return "", wrapError.ErrOrganisationSetupFailed
	}
	userID, err := s.Admin.ProvisionHospitalAdmin(log, records.TenantID, records.OrganisationID)
	if err != nil {
		log.Error("customer signup failed",
			zap.String("tenant_id", records.TenantID),
			zap.String("organisation_id", records.OrganisationID),
			zap.String("reason", "hospital_admin"),
			zap.Error(err),
		)
		return "", err
	}
	if strings.TrimSpace(userID) == "" {
		log.Error("customer signup failed",
			zap.String("organisation_id", records.OrganisationID),
			zap.String("reason", "missing_user"),
		)
		return "", wrapError.ErrOrganisationSetupFailed
	}
	return userID, nil
}

func randomPasswordHash() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hashPassword(hex.EncodeToString(buf))
}

func isUniqueViolation(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "duplicate") || strings.Contains(msg, "unique") || strings.Contains(msg, "23505")
}
