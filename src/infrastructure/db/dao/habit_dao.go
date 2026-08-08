package infrastructure

import (
	"context"
	"errors"
	"time"

	clock "tandem-api/src/common/clock"
	db "tandem-api/src/infrastructure/db/adapter"
	models "tandem-api/src/infrastructure/db/models"
	entities "tandem-api/src/modules/habits/domain/entities"
	repositories "tandem-api/src/modules/habits/domain/repositories"

	"github.com/lib/pq"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type HabitDAO struct {
	conn *db.DBConnection
}

var _ repositories.HabitRepository = (*HabitDAO)(nil)

func NewHabitRepository(conn *db.DBConnection) repositories.HabitRepository {
	return &HabitDAO{conn: conn}
}

// El dominio no conoce pq ni int16: la traduccion de tipos vive aqui.
func toHabitEntity(m *models.Habit) entities.Habit {
	var vecesPorSemana *int
	if m.TimesPerWeek != nil {
		v := int(*m.TimesPerWeek)
		vecesPorSemana = &v
	}

	var dias []int
	if m.DaysOfWeek != nil {
		dias = make([]int, 0, len(m.DaysOfWeek))
		for _, d := range m.DaysOfWeek {
			dias = append(dias, int(d))
		}
	}

	return entities.Habit{
		ID: m.ID, UserID: m.UserID, Name: m.Name, Icon: m.Icon,
		FrequencyType: entities.Frecuencia(m.FrequencyType),
		TimesPerWeek:  vecesPorSemana, DaysOfWeek: dias, Archived: m.Archived,
		CreatedAt: m.CreatedAt, UpdatedAt: m.UpdatedAt,
	}
}

func toHabitModel(e *entities.Habit) models.Habit {
	// El ID se omite a proposito: lo genera Postgres (GENERATED ALWAYS).
	var vecesPorSemana *int16
	if e.TimesPerWeek != nil {
		v := int16(*e.TimesPerWeek)
		vecesPorSemana = &v
	}

	var dias pq.Int64Array
	if e.DaysOfWeek != nil {
		dias = make(pq.Int64Array, 0, len(e.DaysOfWeek))
		for _, d := range e.DaysOfWeek {
			dias = append(dias, int64(d))
		}
	}

	return models.Habit{
		UserID: e.UserID, Name: e.Name, Icon: e.Icon,
		FrequencyType: string(e.FrequencyType),
		TimesPerWeek:  vecesPorSemana, DaysOfWeek: dias, Archived: e.Archived,
	}
}

func (d *HabitDAO) Create(ctx context.Context, h *entities.Habit) (*entities.Habit, error) {
	m := toHabitModel(h)

	if err := d.conn.WithContext(ctx).Create(&m).Error; err != nil {
		return nil, err
	}

	creado := toHabitEntity(&m)
	return &creado, nil
}

func (d *HabitDAO) Update(ctx context.Context, h *entities.Habit) (*entities.Habit, error) {
	nuevo := toHabitModel(h)

	// Se actualiza con un mapa y no con el struct porque GORM ignora los ceros:
	// con un struct no habria forma de volver a NULL los campos del modo anterior.
	campos := map[string]interface{}{
		"name":           nuevo.Name,
		"icon":           nuevo.Icon,
		"frequency_type": nuevo.FrequencyType,
		"times_per_week": nuevo.TimesPerWeek,
		"days_of_week":   nuevo.DaysOfWeek,
		"archived":       nuevo.Archived,
		"updated_at":     time.Now().UTC(),
	}

	var m models.Habit
	res := d.conn.WithContext(ctx).
		Model(&m).
		Clauses(clause.Returning{}). // recupera la fila actualizada en el mismo viaje
		Where("id = ? AND user_id = ?", h.ID, h.UserID).
		Updates(campos)
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return nil, entities.ErrHabitoNoEncontrado
	}

	actualizado := toHabitEntity(&m)
	return &actualizado, nil
}

func (d *HabitDAO) FindByIDYUsuario(ctx context.Context, id, userID int64) (*entities.Habit, error) {
	var m models.Habit
	err := d.conn.WithContext(ctx).
		Where("id = ? AND user_id = ?", id, userID).
		First(&m).Error
	if err != nil {
		// Un habito de otro usuario es indistinguible de uno inexistente a proposito.
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, entities.ErrHabitoNoEncontrado
		}
		return nil, err
	}

	habito := toHabitEntity(&m)
	return &habito, nil
}

func (d *HabitDAO) CrearLog(ctx context.Context, habitID, userID int64, fecha time.Time) error {
	log := models.HabitLog{HabitID: habitID, UserID: userID, Date: fecha}

	// El doble tap no es un error: la unique (habit_id, date) absorbe el repetido.
	return d.conn.WithContext(ctx).
		Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "habit_id"}, {Name: "date"}},
			DoNothing: true,
		}).
		Create(&log).Error
}

func (d *HabitDAO) EliminarLog(ctx context.Context, habitID, userID int64, fecha time.Time) error {
	// Borrar lo que no existe tampoco es un error: la operacion es idempotente.
	return d.conn.WithContext(ctx).
		Where("habit_id = ? AND user_id = ? AND date = ?", habitID, userID, fecha).
		Delete(&models.HabitLog{}).Error
}

func (d *HabitDAO) ListActivosPorUsuario(ctx context.Context, userID int64) ([]entities.Habit, error) {
	var ms []models.Habit
	err := d.conn.WithContext(ctx).
		Where("user_id = ? AND archived = false", userID).
		Order("created_at").
		Find(&ms).Error
	if err != nil {
		return nil, err
	}

	habitos := make([]entities.Habit, 0, len(ms))
	for i := range ms {
		habitos = append(habitos, toHabitEntity(&ms[i]))
	}
	return habitos, nil
}

func (d *HabitDAO) ListLogsDesde(ctx context.Context, userID int64, desde time.Time) ([]entities.HabitLog, error) {
	return d.listLogs(ctx, "user_id = ? AND date >= ?", userID, desde)
}

func (d *HabitDAO) ListLogsDeHabitoDesde(ctx context.Context, habitID int64, desde time.Time) ([]entities.HabitLog, error) {
	return d.listLogs(ctx, "habit_id = ? AND date >= ?", habitID, desde)
}

// Solo se piden las dos columnas que necesita el calculo de rachas.
func (d *HabitDAO) listLogs(ctx context.Context, where string, args ...interface{}) ([]entities.HabitLog, error) {
	var ms []models.HabitLog
	err := d.conn.WithContext(ctx).
		Model(&models.HabitLog{}).
		Select("habit_id", "date").
		Where(where, args...).
		Find(&ms).Error
	if err != nil {
		return nil, err
	}

	logs := make([]entities.HabitLog, 0, len(ms))
	for _, m := range ms {
		// Se normaliza a fecha civil para que el calculo de rachas no dependa de la zona.
		logs = append(logs, entities.HabitLog{HabitID: m.HabitID, Date: clock.Civil(m.Date)})
	}
	return logs, nil
}
