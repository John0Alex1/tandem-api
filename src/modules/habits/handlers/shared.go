package handlers

import (
	"errors"
	"strconv"

	middleware "tandem-api/src/infrastructure/http"
	entities "tandem-api/src/modules/habits/domain/entities"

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

// idDeRuta lee el :id de la ruta como el bigint que espera la base.
func idDeRuta(c *fiber.Ctx) (int64, error) {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil || id <= 0 {
		return 0, fiber.NewError(fiber.StatusBadRequest, "el id del habito no es valido")
	}
	return id, nil
}

// traducirError convierte los centinelas del dominio en errores de fiber.
func traducirError(err error) error {
	switch {
	case errors.Is(err, entities.ErrUsuarioNoSincronizado),
		errors.Is(err, entities.ErrHabitoNoEncontrado):
		return fiber.NewError(fiber.StatusNotFound, err.Error())
	case errors.Is(err, entities.ErrHabitoArchivado):
		return fiber.NewError(fiber.StatusConflict, err.Error())
	case errors.Is(err, entities.ErrFechaInvalida),
		errors.Is(err, entities.ErrFechaFutura),
		errors.Is(err, entities.ErrFrecuenciaInvalida),
		errors.Is(err, entities.ErrVecesPorSemanaInvalido),
		errors.Is(err, entities.ErrDiasRequeridos),
		errors.Is(err, entities.ErrDiaInvalido),
		errors.Is(err, entities.ErrDiasDuplicados):
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	default:
		// El errorHandler global lo registra y devuelve un 500 generico.
		return err
	}
}
