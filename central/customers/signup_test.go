package customers_test

import (
	"errors"
	"testing"

	"hospital-backend/central/customers"
	dto "hospital-backend/central/customers/dto"
	"hospital-backend/central/organisations"
	"hospital-backend/central/plans"
	"hospital-backend/central/subscriptions"
	"hospital-backend/central/tenants"
	"hospital-backend/internal/testutil/servicetest"
	"hospital-backend/pkg/constants"
	wrapError "hospital-backend/shared/error"

	"github.com/google/uuid"
	"go.uber.org/zap"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

const signupFacilityID = "6f1c0c3e-1a2b-4c5d-8e9f-0a1b2c3d4e5f"

type stubSignupDepts struct {
	err      error
	called   bool
	facility string
	sawTx    bool
}

func (s *stubSignupDepts) LinkByFacilityTypeID(_ *zap.Logger, tx *gorm.DB, _, facilityTypeID string) error {
	s.called = true
	s.facility = facilityTypeID
	s.sawTx = tx != nil
	return s.err
}

type stubSignupAdmin struct {
	err      error
	tenantID string
	orgID    string
}

func (s *stubSignupAdmin) ProvisionHospitalAdmin(_ *zap.Logger, tenantID, organisationID string) (string, error) {
	s.tenantID = tenantID
	s.orgID = organisationID
	if s.err != nil {
		return "", s.err
	}
	return "user-1", nil
}

func openSignupDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open("file:"+uuid.NewString()+"?mode=memory&cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	err = db.AutoMigrate(
		&tenants.Tenant{},
		&plans.Plan{},
		&subscriptions.Subscription{},
		&customers.Customer{},
		&customers.SignupCode{},
		&organisations.Organisation{},
	)
	if err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return db
}

func seedFreeTrial(t *testing.T, db *gorm.DB) {
	t.Helper()
	plan := plans.Plan{
		ID:     uuid.NewString(),
		Name:   plans.PlanNameFreeTrial,
		Status: constants.StatusActive,
	}
	if err := db.Create(&plan).Error; err != nil {
		t.Fatalf("seed plan: %v", err)
	}
}

func signupPayload(email, mobile string) dto.SignupPayload {
	return dto.SignupPayload{
		FullName:       "Ada Lovelace",
		MobileNo:       mobile,
		Email:          email,
		ClinicName:     "Acme Clinic",
		Pincode:        "560001",
		FacilityTypeID: signupFacilityID,
	}
}

func newSignupService(t *testing.T, db *gorm.DB, depts *stubSignupDepts, admin *stubSignupAdmin) *customers.CustomerService {
	t.Helper()
	svc := customers.NewCustomerService(customers.NewCustomerRepo(db), accessTokenAPI(t), &stubNotifier{})
	svc.DB = db
	svc.Tenants = tenants.NewTenantRepo(db)
	svc.Orgs = organisations.NewOrganisationRepo(db)
	svc.Plans = plans.NewPlanRepo(db)
	svc.Subs = subscriptions.NewSubscriptionRepo(db)
	svc.Departments = depts
	svc.Admin = admin
	return svc
}

func TestSignupSuccess(t *testing.T) {
	log := servicetest.NopLogger()
	db := openSignupDB(t)
	seedFreeTrial(t, db)
	depts := &stubSignupDepts{}
	admin := &stubSignupAdmin{}
	notify := &stubNotifier{}
	svc := newSignupService(t, db, depts, admin)
	svc.Notifications = notify

	got, err := svc.Signup(log, signupPayload("Ada@Acme.com", "9876543210"))
	if err != nil {
		t.Fatalf("signup: %v", err)
	}
	if got.Email != "ada@acme.com" || got.AccessToken != "tok-signup" || len(got.Code) != 6 {
		t.Fatalf("result: %+v", got)
	}
	if got.TenantID == "" || got.OrganisationID == "" || got.SubscriptionID == "" || got.CustomerID == "" || got.UserID != "user-1" {
		t.Fatalf("missing ids: %+v", got)
	}
	if notify.last != nil {
		t.Fatal("verification email was enqueued")
	}
	if !depts.called || !depts.sawTx || depts.facility != signupFacilityID {
		t.Fatalf("departments: %+v", depts)
	}
	if admin.tenantID != got.TenantID || admin.orgID != got.OrganisationID {
		t.Fatalf("admin: %+v", admin)
	}

	var tenant tenants.Tenant
	if err := db.First(&tenant, "id = ?", got.TenantID).Error; err != nil {
		t.Fatalf("tenant: %v", err)
	}
	if tenant.TenantType != "private hospital" || tenant.Status != constants.StatusActive || tenant.Name != "Acme Clinic" {
		t.Fatalf("tenant row: %+v", tenant)
	}

	var org organisations.Organisation
	if err := db.First(&org, "id = ?", got.OrganisationID).Error; err != nil {
		t.Fatalf("org: %v", err)
	}
	if org.HospitalName != "Acme Clinic" || org.OrganisationType != "clinic" || org.Pincode != "560001" || !org.IsPrimary {
		t.Fatalf("org row: %+v", org)
	}
	if org.FacilityTypeID == nil || *org.FacilityTypeID != signupFacilityID {
		t.Fatalf("facility: %+v", org.FacilityTypeID)
	}
	if org.Address != nil || org.DataSharing != nil {
		t.Fatalf("expected null address and data sharing, got %+v %+v", org.Address, org.DataSharing)
	}

	var sub subscriptions.Subscription
	if err := db.First(&sub, "id = ?", got.SubscriptionID).Error; err != nil {
		t.Fatalf("subscription: %v", err)
	}
	if sub.Status != "active" || sub.BillingCycle != "7d" || sub.Price != 0 || sub.TenantID != got.TenantID {
		t.Fatalf("subscription row: %+v", sub)
	}

	var customer customers.Customer
	if err := db.First(&customer, "id = ?", got.CustomerID).Error; err != nil {
		t.Fatalf("customer: %v", err)
	}
	if customer.MobileNo != "9876543210" || customer.WorkEmail != "ada@acme.com" || customer.TenantID == nil {
		t.Fatalf("customer row: %+v", customer)
	}
}

func TestSignupRollsBack(t *testing.T) {
	log := servicetest.NopLogger()
	tests := []struct {
		name    string
		seed    bool
		depts   *stubSignupDepts
		payload dto.SignupPayload
		want    error
	}{
		{
			name:    "duplicate email",
			seed:    true,
			depts:   &stubSignupDepts{},
			payload: signupPayload("ada@acme.com", "9876543211"),
			want:    wrapError.ErrCustomerAlreadyExists,
		},
		{
			name:    "duplicate mobile",
			seed:    true,
			depts:   &stubSignupDepts{},
			payload: signupPayload("other@acme.com", "9876543210"),
			want:    wrapError.ErrCustomerAlreadyExists,
		},
		{
			name:    "missing free trial plan",
			depts:   &stubSignupDepts{},
			payload: signupPayload("ada@acme.com", "9876543210"),
			want:    wrapError.ErrSubscriptionCreateFailed,
		},
		{
			name:    "department link fails",
			seed:    true,
			depts:   &stubSignupDepts{err: errors.New("link")},
			payload: signupPayload("ada@acme.com", "9876543210"),
			want:    wrapError.ErrOrganisationCreateFailed,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db := openSignupDB(t)
			if tt.seed {
				seedFreeTrial(t, db)
			}
			if tt.name == "duplicate email" || tt.name == "duplicate mobile" {
				svc := newSignupService(t, db, &stubSignupDepts{}, &stubSignupAdmin{})
				if _, err := svc.Signup(log, signupPayload("ada@acme.com", "9876543210")); err != nil {
					t.Fatalf("seed signup: %v", err)
				}
			}
			before := countRows(t, db, &customers.Customer{})
			svc := newSignupService(t, db, tt.depts, &stubSignupAdmin{})
			_, err := svc.Signup(log, tt.payload)
			if !errors.Is(err, tt.want) {
				t.Fatalf("err=%v want=%v", err, tt.want)
			}
			if got := countRows(t, db, &customers.Customer{}); got != before {
				t.Fatalf("customers=%d want=%d", got, before)
			}
			if tt.name == "missing free trial plan" || tt.name == "department link fails" {
				if countRows(t, db, &tenants.Tenant{}) != 0 || countRows(t, db, &organisations.Organisation{}) != 0 {
					t.Fatal("rolled back rows were committed")
				}
			}
		})
	}
}

func countRows(t *testing.T, db *gorm.DB, model any) int64 {
	t.Helper()
	var count int64
	if err := db.Model(model).Count(&count).Error; err != nil {
		t.Fatalf("count: %v", err)
	}
	return count
}
