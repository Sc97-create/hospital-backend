package organisations

import (
	"strings"

	"hospital-backend/pkg/constants"
	wrapError "hospital-backend/shared/error"

	"github.com/google/uuid"
)

var allowedOrganisationTypes = map[string]struct{}{
	"hospital": {},
	"clinic":   {},
}

var allowedOrganisationStatuses = map[string]struct{}{
	constants.StatusActive:   {},
	constants.StatusInactive: {},
	"suspended":              {},
}

func isAllowedOrganisationType(v string) bool {
	_, ok := allowedOrganisationTypes[strings.ToLower(strings.TrimSpace(v))]
	return ok
}

func isAllowedOrganisationStatus(v string) bool {
	_, ok := allowedOrganisationStatuses[strings.ToLower(strings.TrimSpace(v))]
	return ok
}

func validFacilityTypeID(raw string, required bool) (string, error) {
	id := strings.TrimSpace(raw)
	if id == "" {
		if required {
			return "", wrapError.ErrInvalidRequest
		}
		return "", nil
	}
	parsed, err := uuid.Parse(id)
	if err != nil {
		return "", wrapError.ErrInvalidRequest
	}
	return parsed.String(), nil
}
