package facilitytypes

import (
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type FacilityTypeRepository interface {
	ListActive(log *zap.Logger) ([]FacilityType, error)
}

type FacilityTypeRepo struct {
	db *gorm.DB
}

func NewFacilityTypeRepo(db *gorm.DB) *FacilityTypeRepo {
	return &FacilityTypeRepo{db: db}
}

func (r *FacilityTypeRepo) ListActive(log *zap.Logger) ([]FacilityType, error) {
	log = ensureLog(log)
	var rows []FacilityType
	err := r.db.Raw(`
		SELECT id, code, name
		FROM facility_types
		WHERE is_active = true
		ORDER BY name
	`).Scan(&rows).Error
	if err != nil {
		log.Error("facility type repo error", zap.String("op", "ListActive"), zap.Error(err))
		return nil, err
	}
	return rows, nil
}
