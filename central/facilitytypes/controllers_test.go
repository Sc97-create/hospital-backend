package facilitytypes_test

import (
	"errors"
	"net/http"
	"strings"
	"testing"

	"hospital-backend/central/facilitytypes"
	dto "hospital-backend/central/facilitytypes/dto"
	"hospital-backend/internal/testutil/controllertest"
	wrapError "hospital-backend/shared/error"

	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
)

type stubService struct {
	rows []dto.FacilityType
	err  error
}

func (s stubService) List(*zap.Logger) ([]dto.FacilityType, error) {
	if s.err != nil {
		return nil, s.err
	}
	return s.rows, nil
}

func TestControllerList(t *testing.T) {
	t.Run("service error", func(t *testing.T) {
		ctrl := facilitytypes.NewIFacilityTypeController(stubService{err: errors.New("db")})
		app := controllertest.NewApp(t, func(app *fiber.App) {
			app.Get("/list", ctrl.List)
		})
		resp, _ := controllertest.Do(t, app, controllertest.Request{
			Method: http.MethodGet,
			Path:   "/list",
		})
		controllertest.AssertStatus(t, resp, fiber.StatusInternalServerError)
	})

	t.Run("success", func(t *testing.T) {
		ctrl := facilitytypes.NewIFacilityTypeController(stubService{rows: []dto.FacilityType{
			{ID: "ft-1", Code: "#4F8A1C", Name: "Dentistry"},
		}})
		app := controllertest.NewApp(t, func(app *fiber.App) {
			app.Get("/list", ctrl.List)
		})
		resp, body := controllertest.Do(t, app, controllertest.Request{
			Method: http.MethodGet,
			Path:   "/list",
		})
		controllertest.AssertStatus(t, resp, fiber.StatusOK)
		if !strings.Contains(string(body), "Dentistry") || !strings.Contains(string(body), "ft-1") {
			t.Fatalf("body: %s", body)
		}
	})
}

func TestControllerListMapsDomainError(t *testing.T) {
	ctrl := facilitytypes.NewIFacilityTypeController(stubService{err: wrapError.ErrFacilityTypeFetchFailed})
	app := controllertest.NewApp(t, func(app *fiber.App) {
		app.Get("/list", ctrl.List)
	})
	resp, body := controllertest.Do(t, app, controllertest.Request{
		Method: http.MethodGet,
		Path:   "/list",
	})
	controllertest.AssertStatus(t, resp, fiber.StatusInternalServerError)
	if !strings.Contains(string(body), "failed to fetch facility types") {
		t.Fatalf("body: %s", body)
	}
}
