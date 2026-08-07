package entities

import "errors"

// Errores centinela del dominio de usuarios. Los handlers los traducen a codigos
// HTTP con errors.Is; el dominio nunca conoce fiber.
var (
	ErrUserNotFound   = errors.New("usuario no encontrado")
	ErrUIDRequerido   = errors.New("el token no contiene un uid valido")
	ErrEmailRequerido = errors.New("el token de firebase no contiene un email")
	ErrSinCambios     = errors.New("no se enviaron campos para actualizar")
)
