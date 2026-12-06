package patient

import (
	"hospital-backend/central/organisations"
	"time"
)

type Status string
type UHID string

var (
	Code UHID = "CLI"
)

const (
	StatusPending Status = "pending"
	StatusActive  Status = "active"
	StatusDisable Status = "disable"
)

type Rooms struct {
	ID         string    `json:"id" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	RoomType   string    `json:"room_type" gorm:"not null"`
	WardNumber string    `json:"ward_number" gorm:"not null"`
	Status     string    `json:"status" gorm:"default:'available'"`
	CreatedAt  time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt  time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}
type Bed struct {
	ID          string    `json:"id" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	RoomID      string    `json:"room_id" gorm:"type:uuid;not null"`
	Status      string    `json:"status" gorm:"default:'available'"`
	CreatedAt   time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt   time.Time `json:"updated_at" gorm:"autoUpdateTime"`
	PricePerDay float64   `json:"price_per_day"`
}

type Patient struct {
	ID             string     `json:"id" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	UHID           string     `json:"uh_id" gorm:"not null;unique"`
	Name           string     `json:"name" gorm:"type:text;not null"`
	Age            int        `json:"age"`
	Gender         string     `json:"gender" gorm:"not null"`
	Weight         int        `json:"weight"`
	EmailID        string     `json:"email_id" gorm:"column:email_id;type:text"`
	MobileNumber   string     `json:"mobile_no" gorm:"column:mobile_number;unique"`
	City           string     `json:"city" gorm:"column:city;type:varchar(100)"`
	DateOfBirth    *time.Time `json:"date_of_birth" gorm:"column:date_of_birth;type:date"`
	PolicyNumber   string     `json:"policy_number" gorm:"column:policy_number;type:text"`
	PhotoLink      string     `json:"photo_link" gorm:"column:photo_link;type:text"`
	BloodGroup     string     `json:"blood_group" gorm:"type:varchar(10)"`
	LastVisitDate  time.Time  `json:"last_visit_date"`
	CreatedBy      string     `json:"created_by" gorm:"type:uuid"`
	OrganisationID string     `json:"organisation_id" gorm:"type:uuid"`

	Organisation organisations.Organisation `gorm:"foreignKey:OrganisationID"`
	Status       Status                     `json:"status" gorm:"default:'free'"`
	CreatedAt    time.Time                  `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt    time.Time                  `json:"updated_at" gorm:"autoUpdateTime"`
	UpdatedBy    string                     `json:"updated_by" gorm:"column:updated_by"`
	Address      string                     `json:"address" gorm:"type:varchar(500)"`
	TotalVisit   int                        `json:"total_visit"`
	LastVisit    time.Time                  `json:"last_visit" gorm:"type:timestamp"`
}
