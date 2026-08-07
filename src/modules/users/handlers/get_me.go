package handlers

import (
	result "tandem-api/src/common/response"
	mapper "tandem-api/src/modules/users/application/mapper"
	usecase "tandem-api/src/modules/users/application/usecase"

	"github.com/gofiber/fiber/v2"
)

// GetMeHandler expone GET /api/v1/auth/me.
type GetMeHandler struct {
	uc  *usecase.GetMeUseCase
	res *result.Result
}

func NewGetMeHandler(uc *usecase.GetMeUseCase, res *result.Result) *GetMeHandler {
	return &GetMeHandler{uc: uc, res: res}
}

func (h *GetMeHandler) Handle(c *fiber.Ctx) error {
	token, err := tokenDeContexto(c)
	if err != nil {
		return err
	}

	// Un 404 aqui significa que la app no ha llamado antes a /auth/sync.
	user, err := h.uc.Execute(c.UserContext(), token.UID)
	if err != nil {
		return traducirError(err)
	}

	return h.res.Ok(c, mapper.ToUserResponse(user))
}
