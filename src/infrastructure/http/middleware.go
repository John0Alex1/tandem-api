package infrastructure

import (
	"strings"

	"github.com/gofiber/fiber/v2"
)

// AuthMiddleware extrae el token Bearer de la petición. La verificación del
// token está pendiente de implementarse con Firebase Auth; hasta entonces el
// middleware rechaza toda ruta protegida en lugar de dejarla pasar.
type AuthMiddleware struct{}

func NewAuthMiddleware() *AuthMiddleware {
	return &AuthMiddleware{}
}

func unauthorized(c *fiber.Ctx, msg string) error {
	return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": msg})
}

func (m *AuthMiddleware) Handle(c *fiber.Ctx) error {
	header := c.Get("Authorization")
	if header == "" {
		return unauthorized(c, "Missing token")
	}

	parts := strings.SplitN(header, " ", 2) // Dividir solo en el primer espacio
	if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
		return unauthorized(c, "Token should be in 'Bearer <token>' format")
	}

	// TODO: verificar parts[1] con Firebase Auth y guardar el usuario en
	// c.Locals antes de llamar a c.Next().
	return unauthorized(c, "Autenticación no disponible")
}
