package dto

import "time"

type PatientInfo struct {
	UserID         string `json:"user_id"`
	Name           string `json:"name"`
	Age            string `json:"age"`
	Weight         string `json:"weight"`
	Gender         string `json:"gender"`
	EmailID        string `json:"email_id"`
	MobileNumber   string `json:"mobile_no"`
	City           string `json:"city"`
	DateOfBirth    string `json:"date_of_birth"`
	PolicyNumber   string `json:"policy_number"`
	PhotoLink      string `json:"photo_link"`
	BloodGroup     string `json:"blood_group"`
	Address        string `json:"address"`
	OrganisationID string `json:"organisation_id"`
	HospitalName   string `json:"hospital_name"`
}

// PatientSearchQuery filters patients inside one organisation.
// Empty fullname, mobile_no, and email_id together is invalid.
type PatientSearchQuery struct {
	OrganisationID string
	FullName       string
	MobileNo       string
	EmailID        string
}

type PatientSearchHit struct {
	PatientID      string `json:"patient_id"`
	PatientCode    string `json:"patient_code"`
	FullName       string `json:"fullname"`
	MobileNo       string `json:"mobile_no"`
	EmailID        string `json:"email_id"`
	City           string `json:"city"`
	Gender         string `json:"gender"`
	DateOfBirth    string `json:"date_of_birth"`
	PolicyNumber   string `json:"policy_number"`
	Address        string `json:"address"`
	PhotoLink      string `json:"photo_link"`
	OrganisationID string `json:"organisation_id"`
}

type PatientSearchResponse struct {
	Data  []PatientSearchHit `json:"data"`
	Total int                `json:"total"`
	Code  int                `json:"code"`
}

// UpdatePatientReq updates a patient scoped to an organisation.
// Profile fields are optional; only non-empty values that differ are written.
// UpdatedBy is the access-token subject. updated_at is set by the server.
type UpdatePatientReq struct {
	PatientID      string `json:"patient_id"`
	OrganisationID string `json:"organisation_id"`
	UpdatedBy      string `json:"-"`
	Name           string `json:"name"`
	Age            string `json:"age"`
	Weight         string `json:"weight"`
	Gender         string `json:"gender"`
	EmailID        string `json:"email_id"`
	MobileNumber   string `json:"mobile_number"`
	BloodGroup     string `json:"blood_group"`
	Address        string `json:"address"`
}

// PatientListReq is the POST body for patient list (search + pagination).
type PatientListReq struct {
	OrganisationID string  `json:"organisation_id"`
	Search         string  `json:"search"` // matches name OR mobile_number OR uh_id (code)
	Limit          float64 `json:"limit"`
	PageNo         float64 `json:"page_no"`
	DBLimit        int     `json:"-"`
	DBOffset       int     `json:"-"`
}

type PatientResponse struct {
	PatientID        string    `json:"patient_id"`
	PatientCode      string    `json:"patient_code"`
	PatientName      string    `json:"patient_name"`
	PatientWeight    int       `json:"patient_weight"`
	PatientGender    string    `json:"patient_gender"`
	PatientPhone     string    `json:"patient_phone"`
	PatientAddress   string    `json:"patient_address"`
	PatientEmail     string    `json:"patient_email"`
	PatientImage     string    `json:"patient_image"`
	PatientStatus    string    `json:"patient_status"`
	PatientAge       int       `json:"patient_age"`
	PatientBG        string    `json:"patient_bg"`
	PatientLVD       time.Time `json:"patient_lvd"`
	WaitingTime      string    `json:"waiting_time"`
	PatientCreatedAt time.Time `json:"patient_created_at"`
}
type PatientListResponse struct {
	Data  []PatientResponse `json:"data"`
	Total int64             `json:"total"`
	Code  int               `json:"code"`
}
