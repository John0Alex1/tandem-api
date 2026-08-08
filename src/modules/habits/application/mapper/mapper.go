package mapper

import (
	response "tandem-api/src/modules/habits/application/dto/response"
	entities "tandem-api/src/modules/habits/domain/entities"
)

// ToHabitResponse traduce la entidad de dominio a su DTO de salida.
func ToHabitResponse(h *entities.Habit) response.HabitResponse {
	return response.HabitResponse{
		ID: h.ID, Name: h.Name, Icon: h.Icon,
		FrequencyType: string(h.FrequencyType),
		TimesPerWeek:  h.TimesPerWeek, DaysOfWeek: h.DaysOfWeek, Archived: h.Archived,
		CreatedAt: h.CreatedAt, UpdatedAt: h.UpdatedAt,
	}
}

// ToHabitStateResponse une el habito con el estado derivado de sus logs.
func ToHabitStateResponse(h *entities.Habit, e entities.EstadoHabito) response.HabitStateResponse {
	var progreso *response.WeekProgressResponse
	if e.WeekProgress != nil {
		progreso = &response.WeekProgressResponse{Done: e.WeekProgress.Done, Target: e.WeekProgress.Target}
	}

	return response.HabitStateResponse{
		HabitResponse: ToHabitResponse(h),
		DoneToday:     e.DoneToday,
		Streak:        e.Streak,
		Record:        e.Record,
		WeekDaysDone:  e.WeekDaysDone,
		WeekProgress:  progreso,
		DueToday:      e.DueToday,
	}
}
