package facilitytypes

import (
	dto "hospital-backend/central/facilitytypes/dto"
	wrapError "hospital-backend/shared/error"

	"go.uber.org/zap"
)

type FacilityTypeService struct {
	Repo FacilityTypeRepository
}

func NewFacilityTypeService(repo FacilityTypeRepository) *FacilityTypeService {
	return &FacilityTypeService{Repo: repo}
}

func (s *FacilityTypeService) List(log *zap.Logger) ([]dto.FacilityType, error) {
	log = ensureLog(log)
	rows, err := s.Repo.ListActive(log)
	if err != nil {
		log.Error("facility type list failed", zap.String("reason", "db_list"), zap.Error(err))
		return nil, wrapError.ErrFacilityTypeFetchFailed
	}
	out := make([]dto.FacilityType, 0, len(rows))
	for _, row := range rows {
		out = append(out, dto.FacilityType{
			ID:   row.ID,
			Code: row.Code,
			Name: row.Name,
		})
	}
	log.Info("facility type list success", zap.Int("count", len(out)))
	return out, nil
}
