package common

import (
	"fmt"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var secretKey []byte

// InitJWT carga JWT_SECRET_KEY del entorno. Debe llamarse después de godotenv.Load.
func InitJWT() {
	key := os.Getenv("JWT_SECRET_KEY")
	if key == "" {
		panic("JWT_SECRET_KEY no está definida en el entorno")
	}
	secretKey = []byte(key)
}

func secret() []byte {
	if len(secretKey) == 0 {
		InitJWT()
	}
	return secretKey
}

// keyFunc valida que el algoritmo de firma sea HMAC antes de devolver la clave,
// evitando ataques de confusión de algoritmo (alg=none / RS256).
func keyFunc(token *jwt.Token) (interface{}, error) {
	if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
		return nil, fmt.Errorf("método de firma inesperado: %v", token.Header["alg"])
	}
	return secret(), nil
}

type Claims struct {
	ID int `json:"id"`
	jwt.RegisteredClaims
}

const (
	// tokenLifetime es la vigencia de un token de acceso.
	tokenLifetime = 24 * time.Hour
	// refreshThreshold: solo se emite un token nuevo en /refresh cuando al token
	// actual le queda menos de este margen de vida.
	refreshThreshold = 12 * time.Hour
)

func GenerateToken(userID int) (string, error) {
	claims := Claims{
		ID: userID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(tokenLifetime)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(secret())
}

func ValidateToken(tokenString string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, keyFunc)
	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(*Claims); ok && token.Valid {
		return claims, nil
	}
	return nil, fmt.Errorf("token inválido")
}

func RefreshToken(tokenString string) (string, int, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, keyFunc)
	if err != nil {
		return "", 0, fmt.Errorf("token inválido: %v", err)
	}
	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return "", 0, fmt.Errorf("token inválido o claims inválidos")
	}

	userID := claims.ID

	if claims.ExpiresAt != nil && time.Until(claims.ExpiresAt.Time) < refreshThreshold {
		newToken, err := GenerateToken(userID)
		return newToken, userID, err
	}
	return tokenString, userID, nil
}
