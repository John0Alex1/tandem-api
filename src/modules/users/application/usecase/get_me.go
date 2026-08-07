package usecase

import (
	"context"
	"strings"

	entities "tandem-api/src/modules/users/domain/entities"
	repositories "tandem-api/src/modules/users/domain/repositories"
)

// GetMeUseCase devuelve el usuario ya sincronizado a partir de su uid.
type GetMeUseCase struct {
	repo repositories.UserRepository
}

func NewGetMeUseCase(repo repositories.UserRepository) *GetMeUseCase {
	return &GetMeUseCase{repo: repo}
}

func (uc *GetMeUseCase) Execute(ctx context.Context, firebaseUID string) (*entities.User, error) {
	uid := strings.TrimSpace(firebaseUID)
	if uid == "" {
		return nil, entities.ErrUIDRequerido
	}
	return uc.repo.FindByFirebaseUID(ctx, uid)
}
