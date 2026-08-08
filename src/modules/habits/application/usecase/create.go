package usecase

import (
	"context"

	entities "tandem-api/src/modules/habits/domain/entities"
	repositories "tandem-api/src/modules/habits/domain/repositories"
	usersRepo "tandem-api/src/modules/users/domain/repositories"
)

// CreateHabitInput es la entrada plana que arma el handler desde el body ya validado.
type CreateHabitInput struct {
	Name          string
	Icon          string
	FrequencyType string
	TimesPerWeek  *int
	DaysOfWeek    []int
}

type CreateHabitUseCase struct {
	habits repositories.HabitRepository
	users  usersRepo.UserRepository
}

func NewCreateHabitUseCase(habits repositories.HabitRepository, users usersRepo.UserRepository) *CreateHabitUseCase {
	return &CreateHabitUseCase{habits: habits, users: users}
}

func (uc *CreateHabitUseCase) Execute(ctx context.Context, firebaseUID string, in CreateHabitInput) (*entities.Habit, error) {
	userID, err := resolverUsuarioID(ctx, uc.users, firebaseUID)
	if err != nil {
		return nil, err
	}

	// El dueno sale del token, nunca del body.
	h := &entities.Habit{
		UserID:        userID,
		Name:          in.Name,
		Icon:          in.Icon,
		FrequencyType: entities.Frecuencia(in.FrequencyType),
		TimesPerWeek:  in.TimesPerWeek,
		DaysOfWeek:    in.DaysOfWeek,
	}

	// Normalizar limpia los campos del modo no usado: no se confia en el cliente.
	if err := h.Normalizar(); err != nil {
		return nil, err
	}

	return uc.habits.Create(ctx, h)
}
