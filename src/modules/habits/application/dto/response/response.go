package response

import "time"

// HabitResponse es la representacion publica del habito.
type HabitResponse struct {
	ID            int64  `json:"id"`
	Name          string `json:"name"`
	Icon          string `json:"icon"`
	FrequencyType string `json:"frequencyType"`
	TimesPerWeek  *int   `json:"timesPerWeek"`
	DaysOfWeek    []int  `json:"daysOfWeek"`
	Archived      bool   `json:"archived"`

	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// WeekProgressResponse solo aparece en los habitos de tipo weekly_count.
type WeekProgressResponse struct {
	Done   int `json:"done"`
	Target int `json:"target"`
}

// HabitStateResponse anade el estado calculado desde los logs.
type HabitStateResponse struct {
	HabitResponse
	DoneToday    bool                  `json:"doneToday"`
	Streak       int                   `json:"streak"`
	Record       int                   `json:"record"`
	WeekDaysDone []int                 `json:"weekDaysDone"`
	WeekProgress *WeekProgressResponse `json:"weekProgress"`
	DueToday     bool                  `json:"dueToday"`
}
