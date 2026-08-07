package repositories

import (
	"context"

	entities "tandem-api/src/modules/users/domain/entities"
)

// UserRepository es el PUERTO de persistencia; el adaptador vive en db/dao.
type UserRepository interface {
	// Da de alta si el firebase_uid no existe; el bool indica si se creo ahora.
	CreateIfNotExists(ctx context.Context, u *entities.User) (*entities.User, bool, error)

	// Devuelve ErrUserNotFound si no existe la fila.
	FindByFirebaseUID(ctx context.Context, firebaseUID string) (*entities.User, error)

	// Aplica un cambio parcial y devuelve la fila ya actualizada.
	UpdateProfile(ctx context.Context, firebaseUID string, ch entities.ProfileChanges) (*entities.User, error)
}
