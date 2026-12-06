package dto

// FacilityType is one catalog row the frontend uses to choose a facility.
type FacilityType struct {
	ID   string `json:"id"`
	Code string `json:"code"`
	Name string `json:"name"`
}
