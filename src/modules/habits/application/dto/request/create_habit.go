package request

// CreateHabitRequest solo lleva tags de lo que validator traduce a un mensaje claro;
// las reglas condicionales al modo viven en Habit.Normalizar().
type CreateHabitRequest struct {
	Name          string `json:"name" validate:"required,min=1,max=50"`
	Icon          string `json:"icon" validate:"omitempty,max=50"`
	FrequencyType string `json:"frequencyType" validate:"required,oneof=daily weekly_count specific_days"`
	TimesPerWeek  *int   `json:"timesPerWeek"`
	DaysOfWeek    []int  `json:"daysOfWeek"`
}
