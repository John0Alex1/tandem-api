package infrastructure

import (
	"strings"

	common "tandem-api/src/common/auth"

	"github.com/gofiber/fiber/v2"
)

// AuthMiddleware valida el JWT. La comprobación de que el usuario esté activo
// se hace en el login; un token ya emitido sigue siendo válido hasta que expire.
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

	claims, err := common.ValidateToken(parts[1])
	if err != nil {
		return unauthorized(c, "Token inválido o expirado")
	}

	// Almacenar los claims en el contexto para los manejadores siguientes.
	c.Locals("claims", claims)

	return c.Next()
}
