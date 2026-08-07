package usecase

import (
	"context"
	"strings"

	entities "tandem-api/src/modules/users/domain/entities"
	repositories "tandem-api/src/modules/users/domain/repositories"
)

// Moneda por defecto cuando la app no envia ninguna.
const monedaPorDefecto = "COP"

// SyncUserInput es la entrada plana que el handler arma desde el token verificado.
type SyncUserInput struct {
	FirebaseUID string
	Email       string
	Name        string
	PhotoURL    string
	Currency    string
}

// SyncUserUseCase da de alta en Postgres al usuario ya autenticado en Firebase.
type SyncUserUseCase struct {
	repo repositories.UserRepository
}

func NewSyncUserUseCase(repo repositories.UserRepository) *SyncUserUseCase {
	return &SyncUserUseCase{repo: repo}
}

// El bool indica si la fila se creo ahora, para responder 201 en vez de 200.
func (uc *SyncUserUseCase) Execute(ctx context.Context, in SyncUserInput) (*entities.User, bool, error) {
	uid := strings.TrimSpace(in.FirebaseUID)
	if uid == "" {
		return nil, false, entities.ErrUIDRequerido
	}

	email := strings.ToLower(strings.TrimSpace(in.Email))
	if email == "" {
		return nil, false, entities.ErrEmailRequerido
	}

	currency := strings.TrimSpace(in.Currency)
	if currency == "" {
		currency = monedaPorDefecto
	}

	return uc.repo.CreateIfNotExists(ctx, &entities.User{
		FirebaseUID: uid,
		Email:       email,
		Name:        strings.TrimSpace(in.Name),
		PhotoURL:    strings.TrimSpace(in.PhotoURL),
		Currency:    currency,
	})
}
