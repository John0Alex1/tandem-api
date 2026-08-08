package entities

import (
	"sort"
	"strings"
	"time"
)

// Frecuencia es el modo del habito; su valor es el literal de la columna frequency_type.
type Frecuencia string

const (
	FrecuenciaDiaria        Frecuencia = "daily"
	FrecuenciaVecesPorSem   Frecuencia = "weekly_count"
	FrecuenciaDiasEspecific Frecuencia = "specific_days"
)

// Habit es la entidad de dominio: sin tags de gorm ni de json a proposito.
type Habit struct {
	ID            int64
	UserID        int64
	Name          string
	Icon          string
	FrequencyType Frecuencia
	TimesPerWeek  *int
	DaysOfWeek    []int
	Archived      bool

	CreatedAt time.Time
	UpdatedAt time.Time
}

// Normalizar valida el modo y limpia los campos que ese modo no usa.
func (h *Habit) Normalizar() error {
	h.Name = strings.TrimSpace(h.Name)
	h.Icon = strings.TrimSpace(h.Icon)

	switch h.FrequencyType {
	case FrecuenciaDiaria:
		h.TimesPerWeek = nil
		h.DaysOfWeek = nil
		return nil

	case FrecuenciaVecesPorSem:
		h.DaysOfWeek = nil
		if h.TimesPerWeek == nil || *h.TimesPerWeek < 1 || *h.TimesPerWeek > 7 {
			return ErrVecesPorSemanaInvalido
		}
		return nil

	case FrecuenciaDiasEspecific:
		h.TimesPerWeek = nil
		return h.normalizarDias()

	default:
		return ErrFrecuenciaInvalida
	}
}

// Ordena los dias y rechaza valores fuera de 1..7 o repetidos.
func (h *Habit) normalizarDias() error {
	if len(h.DaysOfWeek) == 0 {
		return ErrDiasRequeridos
	}

	vistos := make(map[int]bool, len(h.DaysOfWeek))
	for _, d := range h.DaysOfWeek {
		if d < 1 || d > 7 {
			return ErrDiaInvalido
		}
		if vistos[d] {
			return ErrDiasDuplicados
		}
		vistos[d] = true
	}

	sort.Ints(h.DaysOfWeek)
	return nil
}

// EsExigible indica si el habito toca en un dia de la semana dado (1=lunes..7=domingo).
func (h *Habit) EsExigible(diaISO int) bool {
	if h.FrequencyType != FrecuenciaDiasEspecific {
		return true
	}
	for _, d := range h.DaysOfWeek {
		if d == diaISO {
			return true
		}
	}
	return false
}
