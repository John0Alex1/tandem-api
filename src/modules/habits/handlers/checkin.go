package handlers

import (
	result "tandem-api/src/common/response"
	validation "tandem-api/src/common/validation"
	request "tandem-api/src/modules/habits/application/dto/request"
	mapper "tandem-api/src/modules/habits/application/mapper"
	usecase "tandem-api/src/modules/habits/application/usecase"

	"github.com/gofiber/fiber/v2"
)

// CheckinHandler expone POST y DELETE /api/v1/habits/:id/checkin.
type CheckinHandler struct {
	uc  *usecase.CheckinUseCase
	res *result.Result
}

func NewCheckinHandler(uc *usecase.CheckinUseCase, res *result.Result) *CheckinHandler {
	return &CheckinHandler{uc: uc, res: res}
}

func (h *CheckinHandler) Handle(c *fiber.Ctx) error {
	habitID, uid, err := h.contexto(c)
	if err != nil {
		return err
	}

	// El body es opcional: marcar hoy no necesita cuerpo.
	var req request.CheckinRequest
	if len(c.Body()) > 0 {
		if err := c.BodyParser(&req); err != nil {
			return fiber.NewError(fiber.StatusBadRequest, "el cuerpo de la peticion no es un json valido")
		}
		if err := validation.Struct(req); err != nil {
			return err
		}
	}

	habito, err := h.uc.Execute(c.UserContext(), uid, habitID, req.Date)
	if err != nil {
		return traducirError(err)
	}

	// Se devuelve 200 tambien en el doble tap: la operacion es idempotente.
	return h.res.Ok(c, mapper.ToHabitStateResponse(&habito.Habit, habito.Estado))
}

func (h *CheckinHandler) HandleUndo(c *fiber.Ctx) error {
	habitID, uid, err := h.contexto(c)
	if err != nil {
		return err
	}

	var req request.UndoCheckinRequest
	if err := c.QueryParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "los parametros de la peticion no son validos")
	}
	if err := validation.Struct(req); err != nil {
		return err
	}

	habito, err := h.uc.Deshacer(c.UserContext(), uid, habitID, req.Date)
	if err != nil {
		return traducirError(err)
	}

	return h.res.Ok(c, mapper.ToHabitStateResponse(&habito.Habit, habito.Estado))
}

// contexto resuelve lo que marcar y deshacer necesitan por igual.
func (h *CheckinHandler) contexto(c *fiber.Ctx) (int64, string, error) {
	token, err := tokenDeContexto(c)
	if err != nil {
		return 0, "", err
	}

	habitID, err := idDeRuta(c)
	if err != nil {
		return 0, "", err
	}
	return habitID, token.UID, nil
}
