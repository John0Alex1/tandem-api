package handlers

import (
	result "tandem-api/src/common/response"
	response "tandem-api/src/modules/habits/application/dto/response"
	mapper "tandem-api/src/modules/habits/application/mapper"
	usecase "tandem-api/src/modules/habits/application/usecase"

	"github.com/gofiber/fiber/v2"
)

// ListHandler expone GET /api/v1/habits.
type ListHandler struct {
	uc  *usecase.ListHabitsUseCase
	res *result.Result
}

func NewListHandler(uc *usecase.ListHabitsUseCase, res *result.Result) *ListHandler {
	return &ListHandler{uc: uc, res: res}
}

func (h *ListHandler) Handle(c *fiber.Ctx) error {
	token, err := tokenDeContexto(c)
	if err != nil {
		return err
	}

	habitos, err := h.uc.Execute(c.UserContext(), token.UID)
	if err != nil {
		return traducirError(err)
	}

	// Slice inicializado para que una lista vacia salga como [] y no como null.
	resp := make([]response.HabitStateResponse, 0, len(habitos))
	for i := range habitos {
		resp = append(resp, mapper.ToHabitStateResponse(&habitos[i].Habit, habitos[i].Estado))
	}

	return h.res.Ok(c, resp)
}
