package usecase

import (
	"context"
	"time"

	entities "tandem-api/src/modules/habits/domain/entities"
	repositories "tandem-api/src/modules/habits/domain/repositories"
	usersRepo "tandem-api/src/modules/users/domain/repositories"
)

type CheckinUseCase struct {
	habits repositories.HabitRepository
	users  usersRepo.UserRepository
}

func NewCheckinUseCase(habits repositories.HabitRepository, users usersRepo.UserRepository) *CheckinUseCase {
	return &CheckinUseCase{habits: habits, users: users}
}

// Marcar dos veces la misma fecha no falla: la unique lo absorbe y se devuelve el mismo estado.
func (uc *CheckinUseCase) Execute(ctx context.Context, firebaseUID string, habitID int64, fechaTexto string) (*HabitConEstado, error) {
	h, fecha, err := uc.preparar(ctx, firebaseUID, habitID, fechaTexto)
	if err != nil {
		return nil, err
	}
	if h.Archived {
		return nil, entities.ErrHabitoArchivado
	}

	if err := uc.habits.CrearLog(ctx, h.ID, h.UserID, fecha); err != nil {
		return nil, err
	}
	return uc.conEstado(ctx, h)
}

// Deshacer si funciona sobre un habito archivado: es una correccion, no un check-in.
func (uc *CheckinUseCase) Deshacer(ctx context.Context, firebaseUID string, habitID int64, fechaTexto string) (*HabitConEstado, error) {
	h, fecha, err := uc.preparar(ctx, firebaseUID, habitID, fechaTexto)
	if err != nil {
		return nil, err
	}

	if err := uc.habits.EliminarLog(ctx, h.ID, h.UserID, fecha); err != nil {
		return nil, err
	}
	return uc.conEstado(ctx, h)
}

// Resuelve dueno, habito y fecha; es lo comun a marcar y deshacer.
func (uc *CheckinUseCase) preparar(ctx context.Context, firebaseUID string, habitID int64, fechaTexto string) (*entities.Habit, time.Time, error) {
	userID, err := resolverUsuarioID(ctx, uc.users, firebaseUID)
	if err != nil {
		return nil, time.Time{}, err
	}

	fecha, err := resolverFecha(fechaTexto)
	if err != nil {
		return nil, time.Time{}, err
	}

	h, err := uc.habits.FindByIDYUsuario(ctx, habitID, userID)
	if err != nil {
		return nil, time.Time{}, err
	}
	return h, fecha, nil
}

// La respuesta trae la racha ya recalculada para que la UI no tenga que pedir el GET.
func (uc *CheckinUseCase) conEstado(ctx context.Context, h *entities.Habit) (*HabitConEstado, error) {
	estado, err := estadoDeHabito(ctx, uc.habits, h)
	if err != nil {
		return nil, err
	}
	return &HabitConEstado{Habit: *h, Estado: estado}, nil
}
