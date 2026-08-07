package handlers

import (
	result "tandem-api/src/common/response"
	validation "tandem-api/src/common/validation"
	request "tandem-api/src/modules/users/application/dto/request"
	mapper "tandem-api/src/modules/users/application/mapper"
	usecase "tandem-api/src/modules/users/application/usecase"

	"github.com/gofiber/fiber/v2"
)

// SyncHandler expone POST /api/v1/auth/sync.
type SyncHandler struct {
	uc  *usecase.SyncUserUseCase
	res *result.Result
}

func NewSyncHandler(uc *usecase.SyncUserUseCase, res *result.Result) *SyncHandler {
	return &SyncHandler{uc: uc, res: res}
}

func (h *SyncHandler) Handle(c *fiber.Ctx) error {
	token, err := tokenDeContexto(c)
	if err != nil {
		return err
	}

	// El body es opcional: un sync sin cuerpo es perfectamente valido.
	var req request.SyncUserRequest
	if len(c.Body()) > 0 {
		if err := c.BodyParser(&req); err != nil {
			return fiber.NewError(fiber.StatusBadRequest, "el cuerpo de la peticion no es un json valido")
		}
		if err := validation.Struct(req); err != nil {
			return err
		}
	}

	// El token es la fuente de verdad de la identidad, nunca el body.
	user, creado, err := h.uc.Execute(c.UserContext(), usecase.SyncUserInput{
		FirebaseUID: token.UID,
		Email:       claimString(token.Claims, "email"),
		Name:        claimString(token.Claims, "name"),
		PhotoURL:    claimString(token.Claims, "picture"),
		Currency:    req.Currency,
	})
	if err != nil {
		return traducirError(err)
	}

	resp := mapper.ToUserResponse(user)
	if creado {
		// result.Custom fija isError=true, asi que no sirve para un 201 de exito.
		return h.res.CustomMessage(c, fiber.StatusCreated, fiber.Map{
			"isError": false,
			"data":    resp,
		})
	}
	return h.res.Ok(c, resp)
}
