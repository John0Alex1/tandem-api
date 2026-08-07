package usecase

import (
	"context"
	"strings"

	entities "tandem-api/src/modules/users/domain/entities"
	repositories "tandem-api/src/modules/users/domain/repositories"
)

// UpdateMeUseCase edita los campos de perfil que gobierna la app.
type UpdateMeUseCase struct {
	repo repositories.UserRepository
}

func NewUpdateMeUseCase(repo repositories.UserRepository) *UpdateMeUseCase {
	return &UpdateMeUseCase{repo: repo}
}

func (uc *UpdateMeUseCase) Execute(ctx context.Context, firebaseUID string, ch entities.ProfileChanges) (*entities.User, error) {
	uid := strings.TrimSpace(firebaseUID)
	if uid == "" {
		return nil, entities.ErrUIDRequerido
	}
	if ch.IsEmpty() {
		return nil, entities.ErrSinCambios
	}

	// Se normaliza aqui para que el repositorio reciba el valor definitivo.
	if ch.Name != nil {
		limpio := strings.TrimSpace(*ch.Name)
		ch.Name = &limpio
	}
	if ch.Currency != nil {
		limpio := strings.ToUpper(strings.TrimSpace(*ch.Currency))
		ch.Currency = &limpio
	}

	return uc.repo.UpdateProfile(ctx, uid, ch)
}
