package handlers

import (
	result "tandem-api/src/common/response"
	validation "tandem-api/src/common/validation"
	request "tandem-api/src/modules/users/application/dto/request"
	mapper "tandem-api/src/modules/users/application/mapper"
	usecase "tandem-api/src/modules/users/application/usecase"
	entities "tandem-api/src/modules/users/domain/entities"

	"github.com/gofiber/fiber/v2"
)

// UpdateMeHandler expone PATCH /api/v1/auth/me.
type UpdateMeHandler struct {
	uc  *usecase.UpdateMeUseCase
	res *result.Result
}

func NewUpdateMeHandler(uc *usecase.UpdateMeUseCase, res *result.Result) *UpdateMeHandler {
	return &UpdateMeHandler{uc: uc, res: res}
}

func (h *UpdateMeHandler) Handle(c *fiber.Ctx) error {
	token, err := tokenDeContexto(c)
	if err != nil {
		return err
	}

	var req request.UpdateMeRequest
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "el cuerpo de la peticion no es un json valido")
	}
	if err := validation.Struct(req); err != nil {
		return err
	}

	// Solo name y currency son editables; email, photo_url y uid los fija Firebase.
	user, err := h.uc.Execute(c.UserContext(), token.UID, entities.ProfileChanges{
		Name:     req.Name,
		Currency: req.Currency,
	})
	if err != nil {
		return traducirError(err)
	}

	return h.res.Ok(c, mapper.ToUserResponse(user))
}
