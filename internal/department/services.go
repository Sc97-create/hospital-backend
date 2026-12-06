package department

import (
	"strings"
	"time"

	"hospital-backend/internal/department/dto"
	wrapError "hospital-backend/shared/error"

	"github.com/google/uuid"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type DepartmentService struct {
	DepRepo DepartmentRepository
}

func NewDepartmentService(repo DepartmentRepository) *DepartmentService {
	return &DepartmentService{DepRepo: repo}
}

func (DeptService *DepartmentService) FindMany(log *zap.Logger, organisationID string, limit int, skip int) ([]Department, int64, error) {
	log = ensureLog(log)
	departments, err := DeptService.DepRepo.FindMany(log, organisationID, limit, skip)
	if err != nil {
		log.Error("department list failed",
			zap.String("reason", "db_list"),
			zap.Error(err),
		)
		return nil, 0, wrapError.ErrDepartmentsFetchFailed
	}
	total, err := DeptService.DepRepo.Count(log, organisationID)
	if err != nil {
		log.Error("department list failed",
			zap.String("reason", "db_count"),
			zap.Error(err),
		)
		return nil, 0, wrapError.ErrDepartmentsFetchFailed
	}
	return departments, total, nil
}

func (DeptService *DepartmentService) InsertMany(log *zap.Logger, tx *gorm.DB, organisationID string) error {
	log = ensureLog(log)
	missing, err := DeptService.missingDepartments(log, organisationID)
	if err != nil {
		return err
	}
	if len(missing) > 0 {
		if err = DeptService.DepRepo.BatchInsert(log, tx, missing); err != nil {
			log.Error("department seed failed",
				zap.String("reason", "db_insert"),
				zap.Error(err),
			)
			return err
		}
	}
	if err = DeptService.DepRepo.LinkByNames(log, tx, organisationID, []string(DefaultDeptArr)); err != nil {
		log.Error("department seed failed",
			zap.String("reason", "link_organisation"),
			zap.Error(err),
		)
		return err
	}
	log.Info("department seed success", zap.Int("count", len(missing)))
	return nil
}

func (DeptService *DepartmentService) missingDepartments(log *zap.Logger, organisationID string) ([]Department, error) {
	var missing []Department
	for _, dept := range DeptService.createDeptArray() {
		existing, err := DeptService.FindDeptByName(log, organisationID, dept.Name)
		if err != nil {
			return nil, err
		}
		if strings.TrimSpace(existing.ID) == "" {
			missing = append(missing, dept)
		}
	}
	return missing, nil
}

func (DeptService *DepartmentService) createDeptArray() []Department {
	var defaultDepartments []Department
	for _, each := range DefaultDeptArr {
		defaultDepartments = append(defaultDepartments, Department{
			ID:        uuid.NewString(),
			Name:      each,
			CreatedAt: time.Now(),
			IsActive:  true,
		})
	}
	return defaultDepartments
}

func (DeptService *DepartmentService) FindByFacilityTypeID(log *zap.Logger, facilityTypeID string) ([]dto.FacilityDepartment, error) {
	log = ensureLog(log)
	facilityTypeID = strings.TrimSpace(facilityTypeID)
	if _, err := uuid.Parse(facilityTypeID); err != nil {
		log.Warn("department list by facility failed", zap.String("reason", "invalid_facility_type"))
		return nil, wrapError.ErrInvalidRequest
	}
	rows, err := DeptService.DepRepo.FindByFacilityTypeID(log, facilityTypeID)
	if err != nil {
		log.Error("department list by facility failed",
			zap.String("facility_type_id", facilityTypeID),
			zap.String("reason", "db_list"),
			zap.Error(err),
		)
		return nil, wrapError.ErrDepartmentsFetchFailed
	}
	return toFacilityDepartments(rows), nil
}

func (DeptService *DepartmentService) FindByOrganisationID(log *zap.Logger, organisationID string) ([]dto.OrganisationDepartment, error) {
	log = ensureLog(log)
	organisationID = strings.TrimSpace(organisationID)
	if _, err := uuid.Parse(organisationID); err != nil {
		log.Warn("department list by organisation failed", zap.String("reason", "invalid_organisation"))
		return nil, wrapError.ErrInvalidRequest
	}
	rows, err := DeptService.DepRepo.FindByOrganisationID(log, organisationID)
	if err != nil {
		log.Error("department list by organisation failed",
			zap.String("organisation_id", organisationID),
			zap.String("reason", "db_list"),
			zap.Error(err),
		)
		return nil, wrapError.ErrDepartmentsFetchFailed
	}
	return toOrganisationDepartments(rows), nil
}

// LinkByFacilityTypeID stores every active department of facilityTypeID on the organisation.
// tx is the caller transaction; nil uses the department database. The caller owns commit and rollback.
func (DeptService *DepartmentService) LinkByFacilityTypeID(log *zap.Logger, tx *gorm.DB, organisationID, facilityTypeID string) error {
	log = ensureLog(log)
	organisationID = strings.TrimSpace(organisationID)
	facilityTypeID = strings.TrimSpace(facilityTypeID)
	if _, err := uuid.Parse(organisationID); err != nil {
		log.Warn("link facility departments failed", zap.String("reason", "invalid_organisation"))
		return wrapError.ErrInvalidRequest
	}
	if _, err := uuid.Parse(facilityTypeID); err != nil {
		log.Warn("link facility departments failed", zap.String("reason", "invalid_facility_type"))
		return wrapError.ErrInvalidRequest
	}
	if err := DeptService.DepRepo.LinkByFacilityTypeID(log, tx, organisationID, facilityTypeID); err != nil {
		log.Error("link facility departments failed",
			zap.String("organisation_id", organisationID),
			zap.String("facility_type_id", facilityTypeID),
			zap.String("reason", "db_link"),
			zap.Error(err),
		)
		return err
	}
	return nil
}

func toOrganisationDepartments(rows []LinkedDepartment) []dto.OrganisationDepartment {
	out := make([]dto.OrganisationDepartment, 0, len(rows))
	for _, row := range rows {
		out = append(out, dto.OrganisationDepartment{
			ID:             row.ID,
			Name:           row.Name,
			Description:    row.Description,
			FacilityTypeID: facilityTypeValue(row.FacilityTypeID),
			Status:         row.Status,
		})
	}
	return out
}

func toFacilityDepartments(rows []Department) []dto.FacilityDepartment {
	out := make([]dto.FacilityDepartment, 0, len(rows))
	for _, row := range rows {
		out = append(out, dto.FacilityDepartment{
			ID:             row.ID,
			Name:           row.Name,
			Description:    row.Description,
			FacilityTypeID: facilityTypeValue(row.FacilityTypeID),
		})
	}
	return out
}

func facilityTypeValue(id *string) string {
	if id == nil {
		return ""
	}
	return *id
}

func (DeptService *DepartmentService) FindDeptByName(log *zap.Logger, organisationID string, name string) (Department, error) {
	log = ensureLog(log)
	dept, err := DeptService.DepRepo.FindDeptByName(log, organisationID, name)
	if err != nil {
		log.Error("department lookup failed",
			zap.String("reason", "db_read"),
			zap.Error(err),
		)
		return Department{}, err
	}
	return dept, nil
}

func (DeptService *DepartmentService) FindByID(log *zap.Logger, id string) (Department, error) {
	log = ensureLog(log)
	dept, err := DeptService.DepRepo.FindByID(log, id)
	if err != nil {
		log.Error("department lookup failed",
			zap.String("department_id", id),
			zap.String("reason", "db_read"),
			zap.Error(err),
		)
		return Department{}, err
	}
	return dept, nil
}
