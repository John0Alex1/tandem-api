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

	// VerifyIDToken valida firma, emisor, audiencia y expiración con las claves
	// públicas de Google, que el SDK cachea; no hay llamada de red por petición.
	token, err := m.client.VerifyIDToken(c.UserContext(), parts[1])
	if err != nil {
		// El detalle del error puede indicar por qué falló la firma, así que no
		// se expone al cliente.
		return unauthorized(c, "Invalid token")
	}

	c.Locals(LocalsUserID, token.UID)
	c.Locals(LocalsToken, token)

	return c.Next()
}
