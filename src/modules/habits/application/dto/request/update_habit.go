package request

// UpdateHabitRequest es un reemplazo completo: PUT manda el habito entero,
// asi que archived viaja siempre y omitirlo equivale a desarchivar.
type UpdateHabitRequest struct {
	Name          string `json:"name" validate:"required,min=1,max=50"`
	Icon          string `json:"icon" validate:"omitempty,max=50"`
	FrequencyType string `json:"frequencyType" validate:"required,oneof=daily weekly_count specific_days"`
	TimesPerWeek  *int   `json:"timesPerWeek"`
	DaysOfWeek    []int  `json:"daysOfWeek"`
	Archived      bool   `json:"archived"`
}
