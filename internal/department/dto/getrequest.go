package dto

type FindManyRequest struct {
	Limit          int    `query:"limit"`
	Page           int    `query:"page"`
	OrganisationID string `query:"organisation_id"`
}

type FacilityDepartment struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	Description    string `json:"description"`
	FacilityTypeID string `json:"facility_type_id"`
}

type OrganisationDepartment struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	Description    string `json:"description"`
	FacilityTypeID string `json:"facility_type_id"`
	Status         string `json:"status"`
}
