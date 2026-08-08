package usecase

import (
	"context"
	"time"

	clock "tandem-api/src/common/clock"
	entities "tandem-api/src/modules/habits/domain/entities"
	repositories "tandem-api/src/modules/habits/domain/repositories"
	usersRepo "tandem-api/src/modules/users/domain/repositories"
)

// HabitConEstado empareja cada habito con lo que se calculo de sus logs.
type HabitConEstado struct {
	Habit  entities.Habit
	Estado entities.EstadoHabito
}

type ListHabitsUseCase struct {
	habits repositories.HabitRepository
	users  usersRepo.UserRepository
}

func NewListHabitsUseCase(habits repositories.HabitRepository, users usersRepo.UserRepository) *ListHabitsUseCase {
	return &ListHabitsUseCase{habits: habits, users: users}
}

func (uc *ListHabitsUseCase) Execute(ctx context.Context, firebaseUID string) ([]HabitConEstado, error) {
	userID, err := resolverUsuarioID(ctx, uc.users, firebaseUID)
	if err != nil {
		return nil, err
	}

	habitos, err := uc.habits.ListActivosPorUsuario(ctx, userID)
	if err != nil {
		return nil, err
	}

	hoy := clock.Hoy()
	desde := hoy.AddDate(0, 0, -(entities.VentanaDias - 1))

	// Una sola consulta de logs para todos los habitos: aqui se evita el N+1.
	logs, err := uc.habits.ListLogsDesde(ctx, userID, desde)
	if err != nil {
		return nil, err
	}

	porHabito := make(map[int64]map[time.Time]bool, len(habitos))
	for _, l := range logs {
		if porHabito[l.HabitID] == nil {
			porHabito[l.HabitID] = make(map[time.Time]bool)
		}
		porHabito[l.HabitID][l.Date] = true
	}

	resultado := make([]HabitConEstado, 0, len(habitos))
	for i := range habitos {
		h := habitos[i]
		resultado = append(resultado, HabitConEstado{
			Habit:  h,
			Estado: entities.CalcularEstado(&h, porHabito[h.ID], hoy),
		})
	}
	return resultado, nil
}
