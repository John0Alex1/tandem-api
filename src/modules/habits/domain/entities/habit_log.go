package entities

import "time"

// HabitLog es la evidencia de un check-in; solo lleva lo que el calculo necesita.
type HabitLog struct {
	HabitID int64
	Date    time.Time
}
