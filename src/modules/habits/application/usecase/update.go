package usecase

import (
	"context"

	entities "tandem-api/src/modules/habits/domain/entities"
	repositories "tandem-api/src/modules/habits/domain/repositories"
	usersRepo "tandem-api/src/modules/users/domain/repositories"
)

// UpdateHabitInput reemplaza el habito entero, incluido el estado de archivado.
type UpdateHabitInput struct {
	Name          string
	Icon          string
	FrequencyType string
	TimesPerWeek  *int
	DaysOfWeek    []int
	Archived      bool
}

type UpdateHabitUseCase struct {
	habits repositories.HabitRepository
	users  usersRepo.UserRepository
}

func NewUpdateHabitUseCase(habits repositories.HabitRepository, users usersRepo.UserRepository) *UpdateHabitUseCase {
	return &UpdateHabitUseCase{habits: habits, users: users}
}

func (uc *UpdateHabitUseCase) Execute(ctx context.Context, firebaseUID string, habitID int64, in UpdateHabitInput) (*entities.Habit, error) {
	userID, err := resolverUsuarioID(ctx, uc.users, firebaseUID)
	if err != nil {
		return nil, err
	}

	h := &entities.Habit{
		ID:            habitID,
		UserID:        userID,
		Name:          in.Name,
		Icon:          in.Icon,
		FrequencyType: entities.Frecuencia(in.FrequencyType),
		TimesPerWeek:  in.TimesPerWeek,
		DaysOfWeek:    in.DaysOfWeek,
		Archived:      in.Archived,
	}

	if err := h.Normalizar(); err != nil {
		return nil, err
	}

	// Los logs no se tocan al cambiar la frecuencia: la racha se reinterpreta sola
	// con la regla nueva, que es la ventaja de calcularla en vez de guardarla.
	return uc.habits.Update(ctx, h)
}
