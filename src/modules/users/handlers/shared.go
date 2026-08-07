package handlers

import (
	"errors"
	"strings"

	middleware "tandem-api/src/infrastructure/http"
	entities "tandem-api/src/modules/users/domain/entities"

	"firebase.google.com/go/v4/auth"
	"github.com/gofiber/fiber/v2"
)

// tokenDeContexto recupera el token que ya verifico el middleware.
func tokenDeContexto(c *fiber.Ctx) (*auth.Token, error) {
	token, ok := c.Locals(middleware.LocalsToken).(*auth.Token)
	if !ok || token == nil {
		return nil, fiber.NewError(fiber.StatusUnauthorized, "token no valido o expirado")
	}
	return token, nil
}

// claimString lee un claim de texto; puede faltar segun el proveedor de login.
func claimString(claims map[string]interface{}, key string) string {
	v, ok := claims[key].(string)
	if !ok {
		return ""
	}
	return strings.TrimSpace(v)
}

// traducirError convierte los centinelas del dominio en errores de fiber.
func traducirError(err error) error {
	switch {
	case errors.Is(err, entities.ErrUserNotFound):
		return fiber.NewError(fiber.StatusNotFound, err.Error())
	case errors.Is(err, entities.ErrUIDRequerido):
		return fiber.NewError(fiber.StatusUnauthorized, err.Error())
	case errors.Is(err, entities.ErrEmailRequerido), errors.Is(err, entities.ErrSinCambios):
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	default:
		// El errorHandler global lo registra y devuelve un 500 generico.
		return err
	}
}
