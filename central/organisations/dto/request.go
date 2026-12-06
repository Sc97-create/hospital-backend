package dto

import "time"

type OrganisationPayload struct {
	OrganisationID   string     `json:"organisation_id"`
	TenantID         string     `json:"tenant_id"`
	IsPrimary        bool       `json:"is_primary"`
	HospitalName     string     `json:"hospital_name"`
	OrganisationType string     `json:"organisation_type"`
	FacilityTypeID   string     `json:"facility_type_id"`
	RegistrationNo   string     `json:"registration_no"`
	LicenseNumber    string     `json:"license_number"`
	LicenseExpiry    *time.Time `json:"license_expiry"`
	GSTIN            string     `json:"gstin"`
	Address1         string     `json:"address1"`
	Address2         string     `json:"address2"`
	CountryID        string     `json:"country_id"`
	State            string     `json:"state"`
	City             string     `json:"city"`
	Pincode          string     `json:"pincode"`
	Status           string     `json:"status"`

	PatientLookup bool `json:"patient_lookup"`
	LabReports    bool `json:"lab_reports"`
}

// OrganisationDetails is the public organisation view returned for a user lookup.
// License, tax, address, and data-sharing fields are omitted.
type OrganisationDetails struct {
	ID               string    `json:"id"`
	TenantID         string    `json:"tenant_id"`
	IsPrimary        bool      `json:"is_primary"`
	HospitalName     string    `json:"hospital_name"`
	OrganisationType string    `json:"organisation_type"`
	FacilityTypeID   string    `json:"facility_type_id"`
	RegistrationNo   string    `json:"registration_no"`
	Status           string    `json:"status"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}
