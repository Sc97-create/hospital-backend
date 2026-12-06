package patient_test

import (
	"net/http"
	"strings"
	"testing"

	"hospital-backend/internal/patient"
	"hospital-backend/internal/patient/dto"
	"hospital-backend/internal/patient/mocks"
	"hospital-backend/internal/testutil/controllertest"
	errwrap "hospital-backend/shared/error"

	"github.com/gofiber/fiber/v2"
	"go.uber.org/mock/gomock"
)

const validPatientBody = `{
	"fullname":"John Doe",
	"mobile_no":"9876543210",
	"city":"Pune",
	"gender":"male",
	"date_of_birth":"1996-01-15",
	"user_id":"user-1",
	"organisation_id":"org-1"
}`

func TestAddGeneralInfoHandler(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		setup      func(*mocks.MockPatientServicer)
		wantStatus int
	}{
		{
			name:       "invalid json",
			body:       `{`,
			wantStatus: fiber.StatusBadRequest,
		},
		{
			name:       "missing name",
			body:       `{"mobile_no":"9876543210","city":"Pune","gender":"male","date_of_birth":"1996-01-15","user_id":"u","organisation_id":"o"}`,
			wantStatus: fiber.StatusBadRequest,
		},
		{
			name:       "missing gender",
			body:       `{"fullname":"John Doe","mobile_no":"9876543210","city":"Pune","date_of_birth":"1996-01-15","user_id":"u","organisation_id":"o"}`,
			wantStatus: fiber.StatusBadRequest,
		},
		{
			name: "optional fields omitted",
			body: validPatientBody,
			setup: func(m *mocks.MockPatientServicer) {
				m.EXPECT().CreatePatientSrv(gomock.Any(), gomock.Any()).Return("pat-1", nil)
			},
			wantStatus: fiber.StatusOK,
		},
		{
			name: "patient already exists",
			body: validPatientBody,
			setup: func(m *mocks.MockPatientServicer) {
				m.EXPECT().CreatePatientSrv(gomock.Any(), gomock.Any()).Return("", errwrap.ErrPatientAlreadyExists)
			},
			wantStatus: fiber.StatusConflict,
		},
		{
			name: "success",
			body: validPatientBody,
			setup: func(m *mocks.MockPatientServicer) {
				m.EXPECT().CreatePatientSrv(gomock.Any(), gomock.Any()).Return("pat-1", nil)
			},
			wantStatus: fiber.StatusOK,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			mock := mocks.NewMockPatientServicer(ctrl)
			if tt.setup != nil {
				tt.setup(mock)
			}
			patientCtrl := patient.NewPatientControllerInterface(mock)
			app := controllertest.NewApp(t, func(app *fiber.App) {
				app.Post("/patients", patientCtrl.AddGeneralInfoHandler)
			})
			resp, _ := controllertest.Do(t, app, controllertest.Request{
				Method: http.MethodPost,
				Path:   "/patients",
				Body:   tt.body,
			})
			controllertest.AssertStatus(t, resp, tt.wantStatus)
		})
	}
}

func TestGetPatientByID(t *testing.T) {
	tests := []struct {
		name       string
		path       string
		setup      func(*mocks.MockPatientServicer)
		wantStatus int
	}{
		{
			name: "not found",
			path: "/patients/pat-1",
			setup: func(m *mocks.MockPatientServicer) {
				m.EXPECT().FindOne(gomock.Any(), gomock.Any()).Return(dto.PatientResponse{}, errwrap.ErrPatientNotFound)
			},
			wantStatus: fiber.StatusNotFound,
		},
		{
			name: "success",
			path: "/patients/pat-1",
			setup: func(m *mocks.MockPatientServicer) {
				m.EXPECT().FindOne(gomock.Any(), gomock.Any()).Return(dto.PatientResponse{PatientID: "pat-1", PatientName: "John"}, nil)
			},
			wantStatus: fiber.StatusOK,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			mock := mocks.NewMockPatientServicer(ctrl)
			if tt.setup != nil {
				tt.setup(mock)
			}
			patientCtrl := patient.NewPatientControllerInterface(mock)
			app := controllertest.NewApp(t, func(app *fiber.App) {
				app.Get("/patients/:patientID", patientCtrl.GetPatientByID)
			})
			resp, _ := controllertest.Do(t, app, controllertest.Request{
				Method: http.MethodGet,
				Path:   tt.path,
			})
			controllertest.AssertStatus(t, resp, tt.wantStatus)
		})
	}
}

func TestFindPatients(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		setup      func(*mocks.MockPatientServicer)
		wantStatus int
	}{
		{
			name:       "invalid json",
			body:       `{`,
			wantStatus: fiber.StatusBadRequest,
		},
		{
			name:       "missing organisation_id",
			body:       `{"limit":10,"page_no":1}`,
			wantStatus: fiber.StatusBadRequest,
		},
		{
			name: "success",
			body: `{"organisation_id":"org-1","limit":10,"page_no":1}`,
			setup: func(m *mocks.MockPatientServicer) {
				m.EXPECT().FindMany(gomock.Any(), gomock.Any()).Return([]dto.PatientResponse{{PatientID: "pat-1"}}, int64(1), nil)
			},
			wantStatus: fiber.StatusOK,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			mock := mocks.NewMockPatientServicer(ctrl)
			if tt.setup != nil {
				tt.setup(mock)
			}
			patientCtrl := patient.NewPatientControllerInterface(mock)
			app := controllertest.NewApp(t, func(app *fiber.App) {
				app.Post("/patients/list", patientCtrl.Find)
			})
			resp, _ := controllertest.Do(t, app, controllertest.Request{
				Method: http.MethodPost,
				Path:   "/patients/list",
				Body:   tt.body,
			})
			controllertest.AssertStatus(t, resp, tt.wantStatus)
		})
	}
}

func TestUpdatePatientHandler(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		userID     string
		setup      func(*mocks.MockPatientServicer)
		wantStatus int
	}{
		{
			name:       "missing token user",
			body:       `{"patient_id":"pat-1","organisation_id":"org-1","name":"Jane"}`,
			wantStatus: fiber.StatusUnauthorized,
		},
		{
			name:   "not found",
			body:   `{"patient_id":"pat-1","organisation_id":"org-1","name":"Jane"}`,
			userID: "user-2",
			setup: func(m *mocks.MockPatientServicer) {
				m.EXPECT().Update(gomock.Any(), gomock.Any()).Return(errwrap.ErrPatientNotFound)
			},
			wantStatus: fiber.StatusNotFound,
		},
		{
			name:   "success",
			body:   `{"patient_id":"pat-1","organisation_id":"org-1","updated_by":"ignored","name":"Jane"}`,
			userID: "user-2",
			setup: func(m *mocks.MockPatientServicer) {
				m.EXPECT().Update(gomock.Any(), dto.UpdatePatientReq{
					PatientID:      "pat-1",
					OrganisationID: "org-1",
					UpdatedBy:      "user-2",
					Name:           "Jane",
				}).Return(nil)
			},
			wantStatus: fiber.StatusOK,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			mock := mocks.NewMockPatientServicer(ctrl)
			if tt.setup != nil {
				tt.setup(mock)
			}
			patientCtrl := patient.NewPatientControllerInterface(mock)
			app := controllertest.NewApp(t, func(app *fiber.App) {
				if tt.userID != "" {
					app.Use(controllertest.WithUserID(tt.userID))
				}
				app.Patch("/patients/update", patientCtrl.Update)
			})
			resp, _ := controllertest.Do(t, app, controllertest.Request{
				Method: http.MethodPatch,
				Path:   "/patients/update",
				Body:   tt.body,
			})
			controllertest.AssertStatus(t, resp, tt.wantStatus)
		})
	}
}

func TestDeletePatientHandler(t *testing.T) {
	ctrl := gomock.NewController(t)
	mock := mocks.NewMockPatientServicer(ctrl)
	mock.EXPECT().Disable(gomock.Any(), "pat-1", "org-1", "user-2").Return(nil)
	patientCtrl := patient.NewPatientControllerInterface(mock)
	app := controllertest.NewApp(t, func(app *fiber.App) {
		app.Use(controllertest.WithUserID("user-2"))
		app.Delete("/patients/delete", patientCtrl.Delete)
	})
	resp, _ := controllertest.Do(t, app, controllertest.Request{
		Method: http.MethodDelete,
		Path:   "/patients/delete",
		Body:   `{"patient_id":"pat-1","organisation_id":"org-1"}`,
	})
	controllertest.AssertStatus(t, resp, fiber.StatusOK)
}

func TestSearchPatients(t *testing.T) {
	ctrl := gomock.NewController(t)
	mock := mocks.NewMockPatientServicer(ctrl)
	mock.EXPECT().Search(gomock.Any(), dto.PatientSearchQuery{
		OrganisationID: "org-1",
		FullName:       "Jane",
		MobileNo:       "98765",
	}).Return([]dto.PatientSearchHit{{
		PatientID: "pat-1",
		FullName:  "Jane Doe",
		MobileNo:  "9876543210",
	}}, nil)
	mock.EXPECT().Search(gomock.Any(), dto.PatientSearchQuery{
		OrganisationID: "org-1",
	}).Return(nil, errwrap.ErrInvalidRequest)
	patientCtrl := patient.NewPatientControllerInterface(mock)
	app := controllertest.NewApp(t, func(app *fiber.App) {
		app.Get("/patients/search", patientCtrl.Search)
	})
	resp, body := controllertest.Do(t, app, controllertest.Request{
		Method: http.MethodGet,
		Path:   "/patients/search?organisation_id=org-1&fullname=Jane&mobile_no=98765",
	})
	controllertest.AssertStatus(t, resp, fiber.StatusOK)
	if !strings.Contains(string(body), `"fullname":"Jane Doe"`) {
		t.Fatalf("body: %s", body)
	}

	empty := controllertest.NewApp(t, func(app *fiber.App) {
		app.Get("/patients/search", patientCtrl.Search)
	})
	resp, _ = controllertest.Do(t, empty, controllertest.Request{
		Method: http.MethodGet,
		Path:   "/patients/search?organisation_id=org-1",
	})
	controllertest.AssertStatus(t, resp, fiber.StatusBadRequest)
}
