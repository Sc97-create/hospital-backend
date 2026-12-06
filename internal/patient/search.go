package patient

import (
	"fmt"
	"strings"
	"time"

	"hospital-backend/internal/patient/dto"
	wrapError "hospital-backend/shared/error"

	"go.uber.org/zap"
)

const patientSearchLimit = 20

func (p *PatientService) Search(log *zap.Logger, query dto.PatientSearchQuery) ([]dto.PatientSearchHit, error) {
	log = ensureLog(log)
	query = trimSearchQuery(query)
	if query.OrganisationID == "" || !searchHasFilter(query) {
		log.Warn("patient search failed", zap.String("reason", "validation"))
		return nil, wrapError.ErrInvalidRequest
	}
	sql, args := buildPatientSearchQuery(query)
	rows, err := p.PRepo.ReadMany(log, sql, args...)
	if err != nil {
		log.Error("patient search failed", zap.String("reason", "db_read"), zap.Error(err))
		return nil, wrapError.ErrPatientsFetchFailed
	}
	hits := mapSearchHits(rows)
	log.Info("patient search success", zap.Int("count", len(hits)))
	return hits, nil
}

func trimSearchQuery(query dto.PatientSearchQuery) dto.PatientSearchQuery {
	query.OrganisationID = strings.TrimSpace(query.OrganisationID)
	query.FullName = strings.TrimSpace(query.FullName)
	query.MobileNo = strings.TrimSpace(query.MobileNo)
	query.EmailID = strings.TrimSpace(query.EmailID)
	return query
}

func searchHasFilter(query dto.PatientSearchQuery) bool {
	return query.FullName != "" || query.MobileNo != "" || query.EmailID != ""
}

func buildPatientSearchQuery(query dto.PatientSearchQuery) (string, []any) {
	sql := `
		SELECT id, uh_id, name, mobile_number, email_id, city, gender, date_of_birth,
			policy_number, address, photo_link, organisation_id
		FROM patients
		WHERE organisation_id = $1
	`
	args := []any{query.OrganisationID}
	pos := 2
	sql, args, pos = appendLikeFilter(sql, args, pos, "name", query.FullName)
	sql, args, pos = appendLikeFilter(sql, args, pos, "mobile_number", query.MobileNo)
	sql, args, pos = appendLikeFilter(sql, args, pos, "email_id", query.EmailID)
	sql += fmt.Sprintf(" ORDER BY name ASC LIMIT $%d", pos)
	args = append(args, patientSearchLimit)
	return sql, args
}

func appendLikeFilter(sql string, args []any, pos int, column, value string) (string, []any, int) {
	if value == "" {
		return sql, args, pos
	}
	sql += fmt.Sprintf(" AND %s ILIKE $%d ESCAPE '\\'", column, pos)
	args = append(args, "%"+escapeLike(value)+"%")
	return sql, args, pos + 1
}

func escapeLike(value string) string {
	value = strings.ReplaceAll(value, `\`, `\\`)
	value = strings.ReplaceAll(value, `%`, `\%`)
	value = strings.ReplaceAll(value, `_`, `\_`)
	return value
}

func mapSearchHits(rows []Patient) []dto.PatientSearchHit {
	hits := make([]dto.PatientSearchHit, 0, len(rows))
	for _, row := range rows {
		hits = append(hits, dto.PatientSearchHit{
			PatientID:      row.ID,
			PatientCode:    row.UHID,
			FullName:       row.Name,
			MobileNo:       row.MobileNumber,
			EmailID:        row.EmailID,
			City:           row.City,
			Gender:         row.Gender,
			DateOfBirth:    formatDate(row.DateOfBirth),
			PolicyNumber:   row.PolicyNumber,
			Address:        row.Address,
			PhotoLink:      row.PhotoLink,
			OrganisationID: row.OrganisationID,
		})
	}
	return hits
}

func formatDate(value *time.Time) string {
	if value == nil || value.IsZero() {
		return ""
	}
	return value.Format(time.DateOnly)
}
