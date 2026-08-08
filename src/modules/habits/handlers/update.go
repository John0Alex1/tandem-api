package handlers

import (
	result "tandem-api/src/common/response"
	validation "tandem-api/src/common/validation"
	request "tandem-api/src/modules/habits/application/dto/request"
	mapper "tandem-api/src/modules/habits/application/mapper"
	usecase "tandem-api/src/modules/habits/application/usecase"

	"github.com/gofiber/fiber/v2"
)

// UpdateHandler expone PUT /api/v1/habits/:id.
type UpdateHandler struct {
	uc  *usecase.UpdateHabitUseCase
	res *result.Result
}

func NewUpdateHandler(uc *usecase.UpdateHabitUseCase, res *result.Result) *UpdateHandler {
	return &UpdateHandler{uc: uc, res: res}
}

func (h *UpdateHandler) Handle(c *fiber.Ctx) error {
	token, err := tokenDeContexto(c)
	if err != nil {
		return err
	}

	habitID, err := idDeRuta(c)
	if err != nil {
		return err
	}

	var req request.UpdateHabitRequest
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "el cuerpo de la peticion no es un json valido")
	}
	if err := validation.Struct(req); err != nil {
		return err
	}

	habito, err := h.uc.Execute(c.UserContext(), token.UID, habitID, usecase.UpdateHabitInput{
		Name:          req.Name,
		Icon:          req.Icon,
		FrequencyType: req.FrequencyType,
		TimesPerWeek:  req.TimesPerWeek,
		DaysOfWeek:    req.DaysOfWeek,
		Archived:      req.Archived,
	})
	if err != nil {
		return traducirError(err)
	}

	return h.res.Ok(c, mapper.ToHabitResponse(habito))
}
