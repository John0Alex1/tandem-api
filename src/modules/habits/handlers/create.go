package handlers

import (
	result "tandem-api/src/common/response"
	validation "tandem-api/src/common/validation"
	request "tandem-api/src/modules/habits/application/dto/request"
	mapper "tandem-api/src/modules/habits/application/mapper"
	usecase "tandem-api/src/modules/habits/application/usecase"

	"github.com/gofiber/fiber/v2"
)

// CreateHandler expone POST /api/v1/habits.
type CreateHandler struct {
	uc  *usecase.CreateHabitUseCase
	res *result.Result
}

func NewCreateHandler(uc *usecase.CreateHabitUseCase, res *result.Result) *CreateHandler {
	return &CreateHandler{uc: uc, res: res}
}

func (h *CreateHandler) Handle(c *fiber.Ctx) error {
	token, err := tokenDeContexto(c)
	if err != nil {
		return err
	}

	var req request.CreateHabitRequest
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "el cuerpo de la peticion no es un json valido")
	}
	if err := validation.Struct(req); err != nil {
		return err
	}

	habito, err := h.uc.Execute(c.UserContext(), token.UID, usecase.CreateHabitInput{
		Name:          req.Name,
		Icon:          req.Icon,
		FrequencyType: req.FrequencyType,
		TimesPerWeek:  req.TimesPerWeek,
		DaysOfWeek:    req.DaysOfWeek,
	})
	if err != nil {
		return traducirError(err)
	}

	// result.Custom fija isError=true, asi que no sirve para un 201 de exito.
	return h.res.CustomMessage(c, fiber.StatusCreated, fiber.Map{
		"isError": false,
		"data":    mapper.ToHabitResponse(habito),
	})
}
