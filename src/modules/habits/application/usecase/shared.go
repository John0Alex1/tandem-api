package usecase

import (
	"context"
	"errors"
	"strings"
	"time"

	clock "tandem-api/src/common/clock"
	entities "tandem-api/src/modules/habits/domain/entities"
	repositories "tandem-api/src/modules/habits/domain/repositories"
	usersEntities "tandem-api/src/modules/users/domain/entities"
	usersRepo "tandem-api/src/modules/users/domain/repositories"
)

// Formato de fecha de la API; coincide con el tag datetime de los DTO.
const formatoFecha = "2006-01-02"

// El token solo trae el uid de Firebase; la FK de habits necesita el users.id.
func resolverUsuarioID(ctx context.Context, users usersRepo.UserRepository, firebaseUID string) (int64, error) {
	uid := strings.TrimSpace(firebaseUID)
	if uid == "" {
		return 0, entities.ErrUsuarioNoSincronizado
	}

	u, err := users.FindByFirebaseUID(ctx, uid)
	if err != nil {
		// El centinela de users se traduce para que el handler solo conozca los de habits.
		if errors.Is(err, usersEntities.ErrUserNotFound) {
			return 0, entities.ErrUsuarioNoSincronizado
		}
		return 0, err
	}
	return u.ID, nil
}

// Sin fecha se asume hoy en la zona de la app; el futuro no se puede marcar.
func resolverFecha(valor string) (time.Time, error) {
	hoy := clock.Hoy()
	if strings.TrimSpace(valor) == "" {
		return hoy, nil
	}

	t, err := time.Parse(formatoFecha, valor)
	if err != nil {
		return time.Time{}, entities.ErrFechaInvalida
	}

	fecha := clock.Civil(t)
	if fecha.After(hoy) {
		return time.Time{}, entities.ErrFechaFutura
	}
	return fecha, nil
}

// Recalcula el estado de un solo habito tras marcar o deshacer.
func estadoDeHabito(ctx context.Context, repo repositories.HabitRepository, h *entities.Habit) (entities.EstadoHabito, error) {
	hoy := clock.Hoy()
	desde := hoy.AddDate(0, 0, -(entities.VentanaDias - 1))

	logs, err := repo.ListLogsDeHabitoDesde(ctx, h.ID, desde)
	if err != nil {
		return entities.EstadoHabito{}, err
	}

	fechas := make(map[time.Time]bool, len(logs))
	for _, l := range logs {
		fechas[l.Date] = true
	}
	return entities.CalcularEstado(h, fechas, hoy), nil
}
