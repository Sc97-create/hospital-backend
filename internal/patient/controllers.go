package patient

import (
	"errors"
	"hospital-backend/internal/patient/dto"
	"hospital-backend/pkg/middleware"
	"hospital-backend/shared/params"
	"strings"

	errwrap "hospital-backend/shared/error"

	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
)

type IPatientController interface {
	AddGeneralInfoHandler(c *fiber.Ctx) (err error)
	Update(c *fiber.Ctx) (err error)
	Delete(c *fiber.Ctx) (err error)
	Find(c *fiber.Ctx) (err error)
	Search(c *fiber.Ctx) (err error)
	GetPatientByID(c *fiber.Ctx) (err error)
}

type PatientServicer interface {
	CreatePatientSrv(log *zap.Logger, payload dto.PatientInfo) (string, error)
	Update(log *zap.Logger, req dto.UpdatePatientReq) error
	Disable(log *zap.Logger, patientID, organisationID, updatedBy string) error
	FindOne(log *zap.Logger, id string) (dto.PatientResponse, error)
	FindMany(log *zap.Logger, req dto.PatientListReq) ([]dto.PatientResponse, int64, error)
	Search(log *zap.Logger, query dto.PatientSearchQuery) ([]dto.PatientSearchHit, error)
}

type PatientController struct {
	PatientService PatientServicer
}

func NewPatientControllerInterface(service PatientServicer) IPatientController {
	return &PatientController{PatientService: service}
}

func (p *PatientController) AddGeneralInfoHandler(c *fiber.Ctx) (err error) {
	logger := middleware.GetLogger(c)

	params, err := params.New(c)
	if err != nil {
		logger.Warn("patient create request invalid", zap.Error(err))
		return errwrap.Wrap(errwrap.ErrInvalidRequest, c, fiber.StatusBadRequest)
	}

	var payloadModel dto.PatientInfo
	var field string
	payloadModel, field, err = p.ToPatientModel(params)
	if err != nil {
		logger.Warn("patient create request invalid", zap.Error(err), zap.String("field", field))
		return errwrap.Wrap(errwrap.ErrInvalidRequest, c, fiber.StatusBadRequest)
	}

	logger.Info("patient create attempt",
		zap.String("created_by", payloadModel.UserID),
	)

	id, err := p.PatientService.CreatePatientSrv(logger, payloadModel)
	if err != nil {
		return p.wrapCreateError(c, err)
	}

	res := make(map[string]interface{})
	res["message"] = "general info added"
	res["patient_id"] = id
	res["code"] = 200
	return c.Status(fiber.StatusOK).JSON(res)
}

func (p *PatientController) wrapCreateError(c *fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, errwrap.ErrOrganisationNotFound):
		return errwrap.Wrap(err, c, fiber.StatusNotFound)
	case errors.Is(err, errwrap.ErrPatientAlreadyExists):
		return errwrap.Wrap(err, c, fiber.StatusConflict)
	case errors.Is(err, errwrap.ErrPatientCreateFailed):
		return errwrap.Wrap(err, c, fiber.StatusInternalServerError)
	default:
		var ve *validationError
		if errors.As(err, &ve) {
			return errwrap.Wrap(err, c, fiber.StatusBadRequest)
		}
		return errwrap.Wrap(errwrap.ErrPatientCreateFailed, c, fiber.StatusInternalServerError)
	}
}

func (p *PatientController) Update(c *fiber.Ctx) error {
	logger := middleware.GetLogger(c)
	payload, err := params.New(c)
	if err != nil {
		logger.Warn("patient update request invalid", zap.Error(err))
		return errwrap.Wrap(errwrap.ErrInvalidRequest, c, fiber.StatusBadRequest)
	}

	req, field, err := toUpdateRequest(payload)
	if err != nil {
		logger.Warn("patient update request invalid", zap.Error(err), zap.String("field", field))
		return errwrap.Wrap(errwrap.ErrInvalidRequest, c, fiber.StatusBadRequest)
	}
	req.UpdatedBy = strings.TrimSpace(middleware.GetUserID(c))
	if req.UpdatedBy == "" {
		logger.Warn("patient update request invalid", zap.String("reason", "missing_user"))
		return errwrap.Wrap(errwrap.ErrInvalidRequest, c, fiber.StatusUnauthorized)
	}

	logger.Info("patient update attempt",
		zap.String("patient_id", req.PatientID),
		zap.String("updated_by", req.UpdatedBy),
	)
	if err = p.PatientService.Update(logger, req); err != nil {
		return p.wrapUpdateError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message":    "patient updated",
		"patient_id": req.PatientID,
		"code":       200,
	})
}

func (p *PatientController) Delete(c *fiber.Ctx) error {
	logger := middleware.GetLogger(c)
	payload, err := params.New(c)
	if err != nil {
		logger.Warn("patient delete request invalid", zap.Error(err))
		return errwrap.Wrap(errwrap.ErrInvalidRequest, c, fiber.StatusBadRequest)
	}
	patientID, err := payload.Getstring("patient_id")
	if err != nil {
		logger.Warn("patient delete request invalid", zap.String("field", "patient_id"))
		return errwrap.Wrap(errwrap.ErrInvalidRequest, c, fiber.StatusBadRequest)
	}
	organisationID, err := payload.Getstring("organisation_id")
	if err != nil {
		logger.Warn("patient delete request invalid", zap.String("field", "organisation_id"))
		return errwrap.Wrap(errwrap.ErrInvalidRequest, c, fiber.StatusBadRequest)
	}
	updatedBy := strings.TrimSpace(middleware.GetUserID(c))
	if updatedBy == "" {
		logger.Warn("patient delete request invalid", zap.String("reason", "missing_user"))
		return errwrap.Wrap(errwrap.ErrInvalidRequest, c, fiber.StatusUnauthorized)
	}

	logger.Info("patient delete attempt",
		zap.String("patient_id", patientID),
		zap.String("updated_by", updatedBy),
	)
	if err = p.PatientService.Disable(logger, patientID, organisationID, updatedBy); err != nil {
		return p.wrapDeleteError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message":    "patient disabled",
		"patient_id": patientID,
		"code":       200,
	})
}

func (p *PatientController) wrapDeleteError(c *fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, errwrap.ErrInvalidRequest):
		return errwrap.Wrap(err, c, fiber.StatusBadRequest)
	case errors.Is(err, errwrap.ErrPatientNotFound):
		return errwrap.Wrap(err, c, fiber.StatusNotFound)
	case errors.Is(err, errwrap.ErrPatientDeleteFailed):
		return errwrap.Wrap(err, c, fiber.StatusInternalServerError)
	default:
		return errwrap.Wrap(errwrap.ErrPatientDeleteFailed, c, fiber.StatusInternalServerError)
	}
}

func toUpdateRequest(payload *params.Payload) (dto.UpdatePatientReq, string, error) {
	var req dto.UpdatePatientReq
	var err error
	if req.PatientID, err = payload.Getstring("patient_id"); err != nil {
		return req, "patient_id", err
	}
	if req.OrganisationID, err = payload.Getstring("organisation_id"); err != nil {
		return req, "organisation_id", err
	}
	req.Name = optionalString(payload, "name")
	req.Age = optionalString(payload, "age")
	req.Weight = optionalString(payload, "weight")
	req.Gender = optionalString(payload, "gender")
	req.EmailID = optionalString(payload, "email_id")
	req.MobileNumber = optionalString(payload, "mobile_number")
	req.BloodGroup = optionalString(payload, "blood_group")
	req.Address = optionalString(payload, "address")
	return req, "", nil
}

func optionalString(payload *params.Payload, key string) string {
	value, err := payload.Getstring(key)
	if err != nil {
		return ""
	}
	return value
}

func (p *PatientController) wrapUpdateError(c *fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, errwrap.ErrInvalidRequest), errors.Is(err, errwrap.ErrPatientNotFound):
		status := fiber.StatusBadRequest
		if errors.Is(err, errwrap.ErrPatientNotFound) {
			status = fiber.StatusNotFound
		}
		return errwrap.Wrap(err, c, status)
	case errors.Is(err, errwrap.ErrPatientAlreadyExists):
		return errwrap.Wrap(err, c, fiber.StatusConflict)
	case errors.Is(err, errwrap.ErrPatientUpdateFailed):
		return errwrap.Wrap(err, c, fiber.StatusInternalServerError)
	default:
		var ve *validationError
		if errors.As(err, &ve) {
			return errwrap.Wrap(err, c, fiber.StatusBadRequest)
		}
		return errwrap.Wrap(errwrap.ErrPatientUpdateFailed, c, fiber.StatusInternalServerError)
	}
}

func (p *PatientController) ToPatientModel(params *params.Payload) (payloadModel dto.PatientInfo, field string, err error) {
	payloadModel.Name = firstString(params, "fullname", "name")
	if strings.TrimSpace(payloadModel.Name) == "" {
		return payloadModel, "fullname", errors.New("required payload is missing")
	}
	payloadModel.MobileNumber = firstString(params, "mobile_no", "mobile_number")
	if strings.TrimSpace(payloadModel.MobileNumber) == "" {
		return payloadModel, "mobile_no", errors.New("required payload is missing")
	}
	payloadModel.City = strings.TrimSpace(optionalString(params, "city"))
	if payloadModel.City == "" {
		return payloadModel, "city", errors.New("required payload is missing")
	}
	payloadModel.DateOfBirth = strings.TrimSpace(optionalString(params, "date_of_birth"))
	if payloadModel.DateOfBirth == "" {
		return payloadModel, "date_of_birth", errors.New("required payload is missing")
	}
	payloadModel.Gender = strings.TrimSpace(optionalString(params, "gender"))
	if payloadModel.Gender == "" {
		return payloadModel, "gender", errors.New("required payload is missing")
	}
	payloadModel.OrganisationID, err = params.Getstring("organisation_id")
	if err != nil {
		return payloadModel, "organisation_id", err
	}
	payloadModel.UserID, err = params.Getstring("user_id")
	if err != nil {
		return payloadModel, "user_id", err
	}
	payloadModel.EmailID = optionalString(params, "email_id")
	payloadModel.PolicyNumber = optionalString(params, "policy_number")
	payloadModel.Address = optionalString(params, "address")
	payloadModel.PhotoLink = optionalString(params, "photo_link")
	payloadModel.Age = optionalString(params, "age")
	payloadModel.Weight = optionalString(params, "weight")
	payloadModel.BloodGroup = optionalString(params, "blood_group")
	return payloadModel, "", nil
}

func firstString(payload *params.Payload, keys ...string) string {
	for _, key := range keys {
		if value := strings.TrimSpace(optionalString(payload, key)); value != "" {
			return value
		}
	}
	return ""
}

func (p *PatientController) Search(c *fiber.Ctx) error {
	logger := middleware.GetLogger(c)
	query := dto.PatientSearchQuery{
		OrganisationID: strings.TrimSpace(c.Query("organisation_id")),
		FullName:       strings.TrimSpace(c.Query("fullname")),
		MobileNo:       strings.TrimSpace(c.Query("mobile_no")),
		EmailID:        strings.TrimSpace(c.Query("email_id")),
	}
	logger.Info("patient search attempt",
		zap.Bool("has_fullname", query.FullName != ""),
		zap.Bool("has_mobile", query.MobileNo != ""),
		zap.Bool("has_email", query.EmailID != ""),
	)
	hits, err := p.PatientService.Search(logger, query)
	if err != nil {
		status := fiber.StatusInternalServerError
		if errors.Is(err, errwrap.ErrInvalidRequest) {
			status = fiber.StatusBadRequest
		}
		return errwrap.Wrap(err, c, status)
	}
	if hits == nil {
		hits = []dto.PatientSearchHit{}
	}
	return c.Status(fiber.StatusOK).JSON(dto.PatientSearchResponse{
		Data:  hits,
		Total: len(hits),
		Code:  200,
	})
}

func (p *PatientController) GetPatientByID(c *fiber.Ctx) (err error) {
	logger := middleware.GetLogger(c)
	patientID := c.Params("patientID")
	if patientID == "" {
		logger.Warn("patient get request invalid", zap.String("reason", "missing_patient_id"))
		return errwrap.Wrap(errwrap.ErrInvalidRequest, c, fiber.StatusBadRequest)
	}

	logger.Info("patient get attempt", zap.String("patient_id", patientID))

	patient, err := p.PatientService.FindOne(logger, patientID)
	if err != nil {
		if errors.Is(err, errwrap.ErrPatientNotFound) {
			return errwrap.Wrap(err, c, fiber.StatusNotFound)
		}
		return errwrap.Wrap(err, c, fiber.StatusInternalServerError)
	}

	res := make(map[string]interface{})
	res["data"] = patient
	res["code"] = 200
	if err = c.Status(fiber.StatusOK).JSON(&res); err != nil {
		logger.Error("patient get response failed", zap.String("patient_id", patientID), zap.Error(err))
		return errwrap.Wrap(err, c, fiber.StatusInternalServerError)
	}
	return
}

func (p *PatientController) Find(c *fiber.Ctx) (err error) {
	logger := middleware.GetLogger(c)
	payload, err := params.New(c)
	if err != nil {
		logger.Warn("patient list request invalid", zap.Error(err))
		return errwrap.Wrap(errwrap.ErrInvalidRequest, c, fiber.StatusBadRequest)
	}

	var req dto.PatientListReq
	req.OrganisationID, err = payload.Getstring("organisation_id")
	if err != nil || req.OrganisationID == "" {
		logger.Warn("patient list request invalid", zap.String("field", "organisation_id"))
		return errwrap.Wrap(errwrap.ErrInvalidRequest, c, fiber.StatusBadRequest)
	}
	req.Limit, err = payload.Getfloat("limit")
	if err != nil {
		logger.Warn("patient list request invalid", zap.String("field", "limit"))
		return errwrap.Wrap(errwrap.ErrInvalidRequest, c, fiber.StatusBadRequest)
	}
	req.PageNo, err = payload.Getfloat("page_no")
	if err != nil {
		logger.Warn("patient list request invalid", zap.String("field", "page_no"))
		return errwrap.Wrap(errwrap.ErrInvalidRequest, c, fiber.StatusBadRequest)
	}
	req.Search, _ = payload.Getstring("search")

	logger.Info("patient list attempt",
		zap.Float64("limit", req.Limit),
		zap.Float64("page_no", req.PageNo),
		zap.Bool("has_search", req.Search != ""),
	)

	patient, total, err := p.PatientService.FindMany(logger, req)
	if err != nil {
		return errwrap.Wrap(err, c, fiber.StatusInternalServerError)
	}

	var response dto.PatientListResponse
	response.Data = patient
	response.Total = total
	response.Code = 200
	if err = c.Status(fiber.StatusOK).JSON(&response); err != nil {
		logger.Error("patient list response failed",
			zap.Error(err),
		)
		return errwrap.Wrap(err, c, fiber.StatusInternalServerError)
	}
	return
}
