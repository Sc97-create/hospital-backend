package facilitytypes

import (
	"errors"

	"hospital-backend/central/facilitytypes/dto"
	"hospital-backend/central/middleware"
	wrapError "hospital-backend/shared/error"

	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
)

type FacilityTypeServicer interface {
	List(log *zap.Logger) ([]dto.FacilityType, error)
}

type FacilityTypeController struct {
	Service FacilityTypeServicer
}

type IFacilityTypeController interface {
	List(c *fiber.Ctx) error
}

func NewIFacilityTypeController(service FacilityTypeServicer) IFacilityTypeController {
	return &FacilityTypeController{Service: service}
}

func (c *FacilityTypeController) List(ctx *fiber.Ctx) error {
	logger := middleware.GetLogger(ctx)
	logger.Info("facility type list attempt")
	rows, err := c.Service.List(logger)
	if err != nil {
		return wrapListError(ctx, err)
	}
	return ctx.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "facility types fetched successfully",
		"data":    rows,
	})
}

func wrapListError(c *fiber.Ctx, err error) error {
	if errors.Is(err, wrapError.ErrFacilityTypeFetchFailed) {
		return wrapError.Wrap(err, c, fiber.StatusInternalServerError)
	}
	return wrapError.Wrap(wrapError.ErrFacilityTypeFetchFailed, c, fiber.StatusInternalServerError)
}
