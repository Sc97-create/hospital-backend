package department_test

import (
	"errors"
	"testing"

	"hospital-backend/internal/department"
	"hospital-backend/internal/department/mocks"

	"go.uber.org/mock/gomock"
	"go.uber.org/zap"
)

func newDeptService(t *testing.T, repo department.DepartmentRepository) *department.DepartmentService {
	t.Helper()
	return department.NewDepartmentService(repo)
}

func TestServiceFindMany(t *testing.T) {
	ctrl := gomock.NewController(t)
	repo := mocks.NewMockDepartmentRepository(ctrl)

	tests := []struct {
		name      string
		setup     func()
		wantErr   bool
		wantTotal int64
	}{
		{
			name: "find many error",
			setup: func() {
				repo.EXPECT().FindMany(gomock.Any(), "org-1", 10, 0).Return(nil, errors.New("db error"))
			},
			wantErr: true,
		},
		{
			name: "count error",
			setup: func() {
				repo.EXPECT().FindMany(gomock.Any(), "org-1", 10, 0).Return([]department.Department{{ID: "d1"}}, nil)
				repo.EXPECT().Count(gomock.Any(), "org-1").Return(int64(0), errors.New("count error"))
			},
			wantErr: true,
		},
		{
			name: "success",
			setup: func() {
				repo.EXPECT().FindMany(gomock.Any(), "org-1", 10, 0).Return([]department.Department{{ID: "d1"}}, nil)
				repo.EXPECT().Count(gomock.Any(), "org-1").Return(int64(1), nil)
			},
			wantTotal: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.setup()
			svc := newDeptService(t, repo)
			depts, total, err := svc.FindMany(zap.NewNop(), "org-1", 10, 0)
			if tt.wantErr && err == nil {
				t.Fatal("expected error")
			}
			if !tt.wantErr {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				if len(depts) != 1 || total != tt.wantTotal {
					t.Fatalf("got %d depts, total %d", len(depts), total)
				}
			}
		})
	}
}

func TestServiceInsertMany(t *testing.T) {
	ctrl := gomock.NewController(t)

	t.Run("batch insert error", func(t *testing.T) {
		repo := mocks.NewMockDepartmentRepository(ctrl)
		repo.EXPECT().FindDeptByName(gomock.Any(), "org-1", gomock.Any()).Return(department.Department{}, nil).Times(len(department.DefaultDeptArr))
		repo.EXPECT().BatchInsert(gomock.Any(), gomock.Any(), gomock.Any()).Return(errors.New("insert error"))
		svc := newDeptService(t, repo)
		if err := svc.InsertMany(zap.NewNop(), nil, "org-1"); err == nil {
			t.Fatal("expected error")
		}
	})

	t.Run("success", func(t *testing.T) {
		repo := mocks.NewMockDepartmentRepository(ctrl)
		repo.EXPECT().FindDeptByName(gomock.Any(), "org-1", gomock.Any()).Return(department.Department{}, nil).Times(len(department.DefaultDeptArr))
		repo.EXPECT().BatchInsert(gomock.Any(), gomock.Any(), gomock.Any()).DoAndReturn(func(_ *zap.Logger, _ interface{}, depts []department.Department) error {
			if len(depts) != len(department.DefaultDeptArr) {
				t.Fatalf("expected %d departments, got %d", len(department.DefaultDeptArr), len(depts))
			}
			return nil
		})
		repo.EXPECT().LinkByNames(gomock.Any(), gomock.Any(), "org-1", gomock.Any()).Return(nil)
		svc := newDeptService(t, repo)
		if err := svc.InsertMany(zap.NewNop(), nil, "org-1"); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})
}

func TestServiceFindByFacilityTypeID(t *testing.T) {
	facilityTypeID := "6f1c0c3e-1a2b-4c5d-8e9f-0a1b2c3d4e5f"

	t.Run("invalid id", func(t *testing.T) {
		svc := newDeptService(t, mocks.NewMockDepartmentRepository(gomock.NewController(t)))
		if _, err := svc.FindByFacilityTypeID(zap.NewNop(), "not-a-uuid"); err == nil {
			t.Fatal("expected error")
		}
	})

	t.Run("repo error", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		repo := mocks.NewMockDepartmentRepository(ctrl)
		repo.EXPECT().FindByFacilityTypeID(gomock.Any(), facilityTypeID).Return(nil, errors.New("db error"))
		svc := newDeptService(t, repo)
		if _, err := svc.FindByFacilityTypeID(zap.NewNop(), facilityTypeID); err == nil {
			t.Fatal("expected error")
		}
	})

	t.Run("success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		repo := mocks.NewMockDepartmentRepository(ctrl)
		repo.EXPECT().FindByFacilityTypeID(gomock.Any(), facilityTypeID).Return([]department.Department{{
			ID:             "d1",
			Name:           "General Medicine",
			Description:    "General consultations and common illnesses",
			FacilityTypeID: &facilityTypeID,
		}}, nil)
		svc := newDeptService(t, repo)
		got, err := svc.FindByFacilityTypeID(zap.NewNop(), "  "+facilityTypeID+"  ")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(got) != 1 || got[0].Name != "General Medicine" || got[0].FacilityTypeID != facilityTypeID {
			t.Fatalf("unexpected departments: %+v", got)
		}
		if got[0].Description != "General consultations and common illnesses" {
			t.Fatalf("description: %q", got[0].Description)
		}
	})
}

func TestServiceLinkByFacilityTypeID(t *testing.T) {
	organisationID := "6f1c0c3e-1a2b-4c5d-8e9f-0a1b2c3d4e5f"
	facilityTypeID := "aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee"

	t.Run("invalid organisation", func(t *testing.T) {
		svc := newDeptService(t, mocks.NewMockDepartmentRepository(gomock.NewController(t)))
		if err := svc.LinkByFacilityTypeID(zap.NewNop(), nil, "nope", facilityTypeID); err == nil {
			t.Fatal("expected error")
		}
	})

	t.Run("invalid facility type", func(t *testing.T) {
		svc := newDeptService(t, mocks.NewMockDepartmentRepository(gomock.NewController(t)))
		if err := svc.LinkByFacilityTypeID(zap.NewNop(), nil, organisationID, "nope"); err == nil {
			t.Fatal("expected error")
		}
	})

	t.Run("repo error", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		repo := mocks.NewMockDepartmentRepository(ctrl)
		repo.EXPECT().LinkByFacilityTypeID(gomock.Any(), gomock.Any(), organisationID, facilityTypeID).Return(errors.New("db error"))
		svc := newDeptService(t, repo)
		if err := svc.LinkByFacilityTypeID(zap.NewNop(), nil, organisationID, facilityTypeID); err == nil {
			t.Fatal("expected error")
		}
	})

	t.Run("success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		repo := mocks.NewMockDepartmentRepository(ctrl)
		repo.EXPECT().LinkByFacilityTypeID(gomock.Any(), gomock.Any(), organisationID, facilityTypeID).Return(nil)
		svc := newDeptService(t, repo)
		if err := svc.LinkByFacilityTypeID(zap.NewNop(), nil, organisationID, facilityTypeID); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})
}

func TestServiceFindByOrganisationID(t *testing.T) {
	organisationID := "6f1c0c3e-1a2b-4c5d-8e9f-0a1b2c3d4e5f"
	facilityTypeID := "aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee"

	t.Run("invalid id", func(t *testing.T) {
		svc := newDeptService(t, mocks.NewMockDepartmentRepository(gomock.NewController(t)))
		if _, err := svc.FindByOrganisationID(zap.NewNop(), "not-a-uuid"); err == nil {
			t.Fatal("expected error")
		}
	})

	t.Run("repo error", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		repo := mocks.NewMockDepartmentRepository(ctrl)
		repo.EXPECT().FindByOrganisationID(gomock.Any(), organisationID).Return(nil, errors.New("db error"))
		svc := newDeptService(t, repo)
		if _, err := svc.FindByOrganisationID(zap.NewNop(), organisationID); err == nil {
			t.Fatal("expected error")
		}
	})

	t.Run("success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		repo := mocks.NewMockDepartmentRepository(ctrl)
		repo.EXPECT().FindByOrganisationID(gomock.Any(), organisationID).Return([]department.LinkedDepartment{{
			ID:             "d1",
			Name:           "General Dentistry",
			Description:    "Routine dental consultations",
			FacilityTypeID: &facilityTypeID,
			Status:         "active",
		}}, nil)
		svc := newDeptService(t, repo)
		got, err := svc.FindByOrganisationID(zap.NewNop(), organisationID)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(got) != 1 || got[0].Name != "General Dentistry" || got[0].Status != "active" || got[0].FacilityTypeID != facilityTypeID {
			t.Fatalf("unexpected departments: %+v", got)
		}
	})
}

func TestServiceFindDeptByName(t *testing.T) {
	ctrl := gomock.NewController(t)
	repo := mocks.NewMockDepartmentRepository(ctrl)

	t.Run("repo error", func(t *testing.T) {
		repo.EXPECT().FindDeptByName(gomock.Any(), "org-1", "Administration").Return(department.Department{}, errors.New("not found"))
		svc := newDeptService(t, repo)
		if _, err := svc.FindDeptByName(zap.NewNop(), "org-1", "Administration"); err == nil {
			t.Fatal("expected error")
		}
	})

	t.Run("success", func(t *testing.T) {
		want := department.Department{ID: "d1", Name: "Administration"}
		repo.EXPECT().FindDeptByName(gomock.Any(), "org-1", "Administration").Return(want, nil)
		svc := newDeptService(t, repo)
		got, err := svc.FindDeptByName(zap.NewNop(), "org-1", "Administration")
		if err != nil || got.ID != want.ID {
			t.Fatalf("got %+v err=%v", got, err)
		}
	})
}

func TestServiceFindByID(t *testing.T) {
	ctrl := gomock.NewController(t)
	repo := mocks.NewMockDepartmentRepository(ctrl)

	t.Run("repo error", func(t *testing.T) {
		repo.EXPECT().FindByID(gomock.Any(), "d1").Return(department.Department{}, errors.New("not found"))
		svc := newDeptService(t, repo)
		if _, err := svc.FindByID(zap.NewNop(), "d1"); err == nil {
			t.Fatal("expected error")
		}
	})

	t.Run("success", func(t *testing.T) {
		want := department.Department{ID: "d1", Name: "Pharmacy"}
		repo.EXPECT().FindByID(gomock.Any(), "d1").Return(want, nil)
		svc := newDeptService(t, repo)
		got, err := svc.FindByID(zap.NewNop(), "d1")
		if err != nil || got.Name != want.Name {
			t.Fatalf("got %+v err=%v", got, err)
		}
	})
}
