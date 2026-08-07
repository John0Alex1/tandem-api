package infrastructure

import (
	"strings"

	"firebase.google.com/go/v4/auth"
	"github.com/gofiber/fiber/v2"
)

// Claves con las que el middleware deja el usuario autenticado en el contexto
// de la petición, para que los handlers no tengan que volver a parsear el token.
const (
	LocalsUserID = "userID"
	LocalsToken  = "firebaseToken"
)

// AuthMiddleware extrae el token Bearer de la petición y lo verifica contra
// Firebase Auth.
type AuthMiddleware struct {
	client *auth.Client
}

func NewAuthMiddleware(client *auth.Client) *AuthMiddleware {
	return &AuthMiddleware{client: client}
}

// Devuelve un *fiber.Error para que el errorHandler use el envelope comun.
func unauthorized(msg string) error {
	return fiber.NewError(fiber.StatusUnauthorized, msg)
}

func (m *AuthMiddleware) Handle(c *fiber.Ctx) error {
	header := c.Get("Authorization")
	if header == "" {
		return unauthorized("falta el token de autenticacion")
	}

	parts := strings.SplitN(header, " ", 2) // Dividir solo en el primer espacio
	if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
		return unauthorized("el token debe tener el formato 'Bearer <token>'")
	}

	token, err := m.client.VerifyIDToken(c.UserContext(), parts[1])
	if err != nil {
		return unauthorized("token no valido o expirado")
	}

	c.Locals(LocalsUserID, token.UID)
	c.Locals(LocalsToken, token)

	return c.Next()
}
