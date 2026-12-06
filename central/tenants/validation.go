package tenants

import (
	"strings"

	dto "hospital-backend/central/tenants/dto"
	wrapError "hospital-backend/shared/error"

	"github.com/google/uuid"
)

var allowedHospitalTypes = map[string]struct{}{
	"hospital": {},
	"clinic":   {},
}

var allowedTenantTypes = map[string]struct{}{
	"govt hospital":    {},
	"private hospital": {},
}

func validateCreatePayload(payload dto.CreateTenantPayload) error {
	required := []string{
		payload.HospitalName,
		payload.HospitalType,
		payload.FacilityTypeID,
		payload.TenantType,
	}
	for _, v := range required {
		if strings.TrimSpace(v) == "" {
			return wrapError.ErrInvalidRequest
		}
	}
	if !isAllowedHospitalType(payload.HospitalType) {
		return wrapError.ErrInvalidRequest
	}
	if !isAllowedTenantType(payload.TenantType) {
		return wrapError.ErrInvalidRequest
	}
	if err := validFacilityTypeID(payload.FacilityTypeID, true); err != nil {
		return err
	}
	return nil
}

func validateUpdatePayload(payload dto.UpdateTenantOrgPayload) error {
	if strings.TrimSpace(payload.OrganisationID) == "" {
		return wrapError.ErrInvalidRequest
	}
	if typ := strings.TrimSpace(payload.HospitalType); typ != "" && !isAllowedHospitalType(typ) {
		return wrapError.ErrInvalidRequest
	}
	if err := validFacilityTypeID(payload.FacilityTypeID, false); err != nil {
		return err
	}
	if !hasTenantChanges(payload) && !hasOrganisationChanges(payload) {
		return wrapError.ErrInvalidRequest
	}
	return nil
}

func hasTenantChanges(payload dto.UpdateTenantOrgPayload) bool {
	return strings.TrimSpace(payload.HospitalName) != "" ||
		strings.TrimSpace(payload.TenantStatus) != ""
}

func hasOrganisationChanges(payload dto.UpdateTenantOrgPayload) bool {
	return strings.TrimSpace(payload.HospitalName) != "" ||
		strings.TrimSpace(payload.HospitalType) != "" ||
		strings.TrimSpace(payload.FacilityTypeID) != "" ||
		strings.TrimSpace(payload.RegistrationNo) != "" ||
		strings.TrimSpace(payload.LicenseNumber) != "" ||
		strings.TrimSpace(payload.GSTIN) != "" ||
		strings.TrimSpace(payload.Status) != "" ||
		strings.TrimSpace(payload.OrganisationAddress.Address1) != "" ||
		strings.TrimSpace(payload.OrganisationAddress.Address2) != "" ||
		strings.TrimSpace(payload.OrganisationAddress.City) != "" ||
		strings.TrimSpace(payload.OrganisationAddress.State) != ""
}

func validFacilityTypeID(raw string, required bool) error {
	id := strings.TrimSpace(raw)
	if id == "" {
		if required {
			return wrapError.ErrInvalidRequest
		}
		return nil
	}
	if _, err := uuid.Parse(id); err != nil {
		return wrapError.ErrInvalidRequest
	}
	return nil
}

func isAllowedTenantType(v string) bool {
	_, ok := allowedTenantTypes[strings.ToLower(strings.TrimSpace(v))]
	return ok
}

func isAllowedHospitalType(v string) bool {
	_, ok := allowedHospitalTypes[strings.ToLower(strings.TrimSpace(v))]
	return ok
}
