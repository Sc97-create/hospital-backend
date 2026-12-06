package facilitytypes

import "time"

// FacilityType is a shared facility catalog row, such as Dentistry or General Clinic.
type FacilityType struct {
	ID        string    `json:"id" gorm:"column:id;type:uuid;primaryKey"`
	Code      string    `json:"code" gorm:"column:code;type:text"`
	Name      string    `json:"name" gorm:"column:name;type:text"`
	IsActive  bool      `json:"is_active" gorm:"column:is_active"`
	CreatedAt time.Time `json:"created_at" gorm:"column:created_at"`
	UpdatedAt time.Time `json:"updated_at" gorm:"column:updated_at"`
}

func (FacilityType) TableName() string {
	return "facility_types"
}
