package department_test

import (
	"errors"
	"net/http"
	"strings"
	"testing"

	"hospital-backend/internal/department"
	"hospital-backend/internal/department/dto"
	"hospital-backend/internal/department/mocks"
	"hospital-backend/internal/testutil/controllertest"
	wrapError "hospital-backend/shared/error"

	"github.com/gofiber/fiber/v2"
	"go.uber.org/mock/gomock"
)

func TestFindMany(t *testing.T) {
	tests := []struct {
		name       string
		query      string
		setup      func(*mocks.MockDepartmentServicer)
		wantStatus int
	}{
		{
			name:  "success default page",
			query: "?organisation_id=org-1&limit=10",
			setup: func(m *mocks.MockDepartmentServicer) {
				m.EXPECT().FindMany(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).Return([]department.Department{{ID: "dept-1", Name: "Cardiology"}}, int64(1), nil)
			},
			wantStatus: fiber.StatusOK,
		},
		{
			name:  "service error",
			query: "?organisation_id=org-1&limit=10&page=2",
			setup: func(m *mocks.MockDepartmentServicer) {
				m.EXPECT().FindMany(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).Return(nil, int64(0), errors.New("db error"))
			},
			wantStatus: fiber.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			mock := mocks.NewMockDepartmentServicer(ctrl)
			if tt.setup != nil {
				tt.setup(mock)
			}
			deptCtrl := department.NewDepartmentControllerInterface(mock)
			app := controllertest.NewApp(t, func(app *fiber.App) {
				app.Get("/departments", deptCtrl.FindMany)
			})
			resp, _ := controllertest.Do(t, app, controllertest.Request{
				Method: http.MethodGet,
				Path:   "/departments" + tt.query,
			})
			controllertest.AssertStatus(t, resp, tt.wantStatus)
		})
	}
}

func TestGetDepartmentsByFacilityTypeID(t *testing.T) {
	facilityTypeID := "6f1c0c3e-1a2b-4c5d-8e9f-0a1b2c3d4e5f"

	t.Run("invalid id", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		mock := mocks.NewMockDepartmentServicer(ctrl)
		mock.EXPECT().FindByFacilityTypeID(gomock.Any(), "nope").Return(nil, wrapError.ErrInvalidRequest)
		app := controllertest.NewApp(t, func(app *fiber.App) {
			app.Get("/getdepartmentsbyfacilitytypeId/:facility_type_id", department.NewDepartmentControllerInterface(mock).GetDepartmentsByFacilityTypeID)
		})
		resp, body := controllertest.Do(t, app, controllertest.Request{
			Method: http.MethodGet,
			Path:   "/getdepartmentsbyfacilitytypeId/nope",
		})
		controllertest.AssertStatus(t, resp, fiber.StatusBadRequest)
		if !strings.Contains(string(body), "invalid") {
			t.Fatalf("body: %s", body)
		}
	})

	t.Run("service error", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		mock := mocks.NewMockDepartmentServicer(ctrl)
		mock.EXPECT().FindByFacilityTypeID(gomock.Any(), facilityTypeID).Return(nil, errors.New("db error"))
		app := controllertest.NewApp(t, func(app *fiber.App) {
			app.Get("/getdepartmentsbyfacilitytypeId/:facility_type_id", department.NewDepartmentControllerInterface(mock).GetDepartmentsByFacilityTypeID)
		})
		resp, _ := controllertest.Do(t, app, controllertest.Request{
			Method: http.MethodGet,
			Path:   "/getdepartmentsbyfacilitytypeId/" + facilityTypeID,
		})
		controllertest.AssertStatus(t, resp, fiber.StatusInternalServerError)
	})

	t.Run("success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		mock := mocks.NewMockDepartmentServicer(ctrl)
		mock.EXPECT().FindByFacilityTypeID(gomock.Any(), facilityTypeID).Return([]dto.FacilityDepartment{{
			ID:             "d1",
			Name:           "Vaccination",
			Description:    "Immunisation services",
			FacilityTypeID: facilityTypeID,
		}}, nil)
		app := controllertest.NewApp(t, func(app *fiber.App) {
			app.Get("/getdepartmentsbyfacilitytypeId/:facility_type_id", department.NewDepartmentControllerInterface(mock).GetDepartmentsByFacilityTypeID)
		})
		resp, body := controllertest.Do(t, app, controllertest.Request{
			Method: http.MethodGet,
			Path:   "/getdepartmentsbyfacilitytypeId/" + facilityTypeID,
		})
		controllertest.AssertStatus(t, resp, fiber.StatusOK)
		if !strings.Contains(string(body), "Vaccination") || !strings.Contains(string(body), "Immunisation services") {
			t.Fatalf("body: %s", body)
		}
	})
}

func TestGetDepartmentsByOrganisationID(t *testing.T) {
	organisationID := "6f1c0c3e-1a2b-4c5d-8e9f-0a1b2c3d4e5f"

	t.Run("invalid id", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		mock := mocks.NewMockDepartmentServicer(ctrl)
		mock.EXPECT().FindByOrganisationID(gomock.Any(), "nope").Return(nil, wrapError.ErrInvalidRequest)
		app := controllertest.NewApp(t, func(app *fiber.App) {
			app.Get("/getdepartmentsbyorganisationId/:organisation_id", department.NewDepartmentControllerInterface(mock).GetDepartmentsByOrganisationID)
		})
		resp, _ := controllertest.Do(t, app, controllertest.Request{
			Method: http.MethodGet,
			Path:   "/getdepartmentsbyorganisationId/nope",
		})
		controllertest.AssertStatus(t, resp, fiber.StatusBadRequest)
	})

	t.Run("success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		mock := mocks.NewMockDepartmentServicer(ctrl)
		mock.EXPECT().FindByOrganisationID(gomock.Any(), organisationID).Return([]dto.OrganisationDepartment{{
			ID:     "d1",
			Name:   "Endodontics",
			Status: "active",
		}}, nil)
		app := controllertest.NewApp(t, func(app *fiber.App) {
			app.Get("/getdepartmentsbyorganisationId/:organisation_id", department.NewDepartmentControllerInterface(mock).GetDepartmentsByOrganisationID)
		})
		resp, body := controllertest.Do(t, app, controllertest.Request{
			Method: http.MethodGet,
			Path:   "/getdepartmentsbyorganisationId/" + organisationID,
		})
		controllertest.AssertStatus(t, resp, fiber.StatusOK)
		if !strings.Contains(string(body), "Endodontics") {
			t.Fatalf("body: %s", body)
		}
	})
}
