package repositories

import (
	"context"
	"time"

	entities "tandem-api/src/modules/habits/domain/entities"
)

// HabitRepository es el PUERTO de persistencia; el adaptador vive en db/dao.
type HabitRepository interface {
	// Da de alta el habito ya normalizado y devuelve la fila con su id.
	Create(ctx context.Context, h *entities.Habit) (*entities.Habit, error)

	// Reemplaza la fila del habito; devuelve ErrHabitoNoEncontrado si no es del usuario.
	Update(ctx context.Context, h *entities.Habit) (*entities.Habit, error)

	// Devuelve ErrHabitoNoEncontrado si el habito no existe o es de otro usuario.
	FindByIDYUsuario(ctx context.Context, id, userID int64) (*entities.Habit, error)

	// Devuelve los habitos no archivados del usuario.
	ListActivosPorUsuario(ctx context.Context, userID int64) ([]entities.Habit, error)

	// Trae de una sola vez los logs de todos los habitos del usuario desde una fecha.
	ListLogsDesde(ctx context.Context, userID int64, desde time.Time) ([]entities.HabitLog, error)

	// Trae los logs de un unico habito desde una fecha.
	ListLogsDeHabitoDesde(ctx context.Context, habitID int64, desde time.Time) ([]entities.HabitLog, error)

	// Marca el habito en una fecha; repetir la misma fecha no es un error.
	CrearLog(ctx context.Context, habitID, userID int64, fecha time.Time) error

	// Deshace la marca; borrar lo que no existe no es un error.
	EliminarLog(ctx context.Context, habitID, userID int64, fecha time.Time) error
}
