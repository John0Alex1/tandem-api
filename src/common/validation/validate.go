package validation

import (
	"fmt"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
)

func validationError(err error) error {
	ve := err.(validator.ValidationErrors)[0]
	field := ve.Field()
	tag := ve.Tag()
	param := ve.Param()

	var msg string
	switch tag {
	case "required":
		msg = fmt.Sprintf("el campo '%s' es requerido", field)
	case "email":
		msg = "correo electrónico no válido"
	case "min":
		msg = fmt.Sprintf("el campo '%s' debe tener al menos %s", field, param)
	case "max":
		msg = fmt.Sprintf("el campo '%s' no puede ser mayor a %s", field, param)
	case "oneof":
		msg = fmt.Sprintf("valor no válido para '%s'. Valores permitidos: %s", field, param)
	case "datetime":
		msg = fmt.Sprintf("el campo '%s' debe tener el formato %s", field, param)
	default:
		msg = fmt.Sprintf("campo inválido: %s", field)
	}
	return fiber.NewError(fiber.StatusBadRequest, msg)
}

// Struct valida req contra sus tags `validate` y traduce el primer error a un
// fiber.Error 400 con mensaje en español.
func Struct(req interface{}) error {
	if err := validator.New().Struct(req); err != nil {
		return validationError(err)
	}
	return nil
}
