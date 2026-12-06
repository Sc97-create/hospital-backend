package facilitytypes_test

import (
	"errors"
	"testing"

	"hospital-backend/central/facilitytypes"
	"hospital-backend/internal/testutil/servicetest"
	wrapError "hospital-backend/shared/error"

	"go.uber.org/zap"
)

type stubRepo struct {
	rows []facilitytypes.FacilityType
	err  error
}

func (s stubRepo) ListActive(*zap.Logger) ([]facilitytypes.FacilityType, error) {
	if s.err != nil {
		return nil, s.err
	}
	return s.rows, nil
}

func TestServiceList(t *testing.T) {
	log := servicetest.NopLogger()

	t.Run("repo failure", func(t *testing.T) {
		svc := facilitytypes.NewFacilityTypeService(stubRepo{err: errors.New("db")})
		_, err := svc.List(log)
		if !errors.Is(err, wrapError.ErrFacilityTypeFetchFailed) {
			t.Fatalf("err=%v", err)
		}
	})

	t.Run("success", func(t *testing.T) {
		svc := facilitytypes.NewFacilityTypeService(stubRepo{rows: []facilitytypes.FacilityType{
			{ID: "ft-2", Code: "#AAAAAA", Name: "General Clinic"},
			{ID: "ft-1", Code: "#BBBBBB", Name: "Dentistry"},
		}})
		got, err := svc.List(log)
		if err != nil {
			t.Fatalf("unexpected err: %v", err)
		}
		if len(got) != 2 || got[0].Name != "General Clinic" || got[1].ID != "ft-1" {
			t.Fatalf("got %+v", got)
		}
	})
}
