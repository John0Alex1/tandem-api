package entities

import (
	"reflect"
	"testing"
	"time"
)

// hoy fijo: viernes 2026-08-07 (DiaISO 5); la semana va del lunes 08-03 al domingo 08-09.
var hoy = time.Date(2026, 8, 7, 0, 0, 0, 0, time.UTC)

func set(dias ...string) map[time.Time]bool {
	m := make(map[time.Time]bool, len(dias))
	for _, d := range dias {
		t, err := time.Parse("2006-01-02", d)
		if err != nil {
			panic(err)
		}
		m[t] = true
	}
	return m
}

func ptr(n int) *int { return &n }

func TestDaily(t *testing.T) {
	h := &Habit{FrequencyType: FrecuenciaDiaria}

	e := CalcularEstado(h, set("2026-08-06", "2026-08-05", "2026-08-04"), hoy)
	if e.DoneToday || !e.DueToday || e.Streak != 3 || e.Record != 3 {
		t.Fatalf("hoy pendiente: %+v", e)
	}
	if !reflect.DeepEqual(e.WeekDaysDone, []int{2, 3, 4}) {
		t.Fatalf("weekDaysDone: %v", e.WeekDaysDone)
	}

	e = CalcularEstado(h, set("2026-08-07", "2026-08-06", "2026-08-05", "2026-08-04"), hoy)
	if !e.DoneToday || e.Streak != 4 || e.Record != 4 {
		t.Fatalf("hoy hecho: %+v", e)
	}

	// Un hueco corta la racha pero el record recuerda el tramo mas largo.
	e = CalcularEstado(h, set("2026-08-06", "2026-08-04", "2026-08-03", "2026-08-02"), hoy)
	if e.Streak != 1 || e.Record != 3 {
		t.Fatalf("con hueco: %+v", e)
	}
}

func TestSpecificDays(t *testing.T) {
	h := &Habit{FrequencyType: FrecuenciaDiasEspecific, DaysOfWeek: []int{1, 3, 5}}

	// Lun/mie de esta semana y lun/mie/vie de la pasada; hoy (viernes) sin hacer.
	logs := set("2026-08-05", "2026-08-03", "2026-07-31", "2026-07-29", "2026-07-27")
	e := CalcularEstado(h, logs, hoy)
	if e.DoneToday || !e.DueToday {
		t.Fatalf("flags: %+v", e)
	}
	// Martes y jueves sin log no rompen nada porque no son exigibles.
	if e.Streak != 5 || e.Record != 5 {
		t.Fatalf("racha: %+v", e)
	}
	if !reflect.DeepEqual(e.WeekDaysDone, []int{1, 3}) {
		t.Fatalf("weekDaysDone: %v", e.WeekDaysDone)
	}
	if e.WeekProgress != nil {
		t.Fatalf("weekProgress debe ser nil fuera de weekly_count")
	}

	// Un miercoles sin log si corta la racha.
	e = CalcularEstado(h, set("2026-08-03", "2026-07-31"), hoy)
	if e.Streak != 0 {
		t.Fatalf("miercoles perdido: %+v", e)
	}

	// Sabado: no es exigible, asi que dueToday es false.
	sabado := time.Date(2026, 8, 8, 0, 0, 0, 0, time.UTC)
	if e := CalcularEstado(h, logs, sabado); e.DueToday {
		t.Fatalf("sabado no deberia ser exigible: %+v", e)
	}
}

func TestWeeklyCount(t *testing.T) {
	h := &Habit{FrequencyType: FrecuenciaVecesPorSem, TimesPerWeek: ptr(3)}

	// 2 de 3 esta semana, 3 de 3 la pasada: la semana en curso no rompe la racha.
	logs := set("2026-08-03", "2026-08-05", "2026-07-27", "2026-07-29", "2026-07-31")
	e := CalcularEstado(h, logs, hoy)
	if e.WeekProgress.Done != 2 || e.WeekProgress.Target != 3 {
		t.Fatalf("progreso: %+v", e.WeekProgress)
	}
	if !e.DueToday || e.Streak != 1 || e.Record != 1 {
		t.Fatalf("semana en curso pendiente: %+v", e)
	}

	// Al completar la tercera, la semana en curso ya cuenta y dueToday se apaga.
	logs[time.Date(2026, 8, 6, 0, 0, 0, 0, time.UTC)] = true
	e = CalcularEstado(h, logs, hoy)
	if e.DueToday || e.Streak != 2 || e.Record != 2 {
		t.Fatalf("semana en curso completa: %+v", e)
	}
	if !reflect.DeepEqual(e.WeekDaysDone, []int{1, 3, 4}) {
		t.Fatalf("weekDaysDone: %v", e.WeekDaysDone)
	}
}

func TestNormalizar(t *testing.T) {
	// daily debe limpiar los campos de los otros dos modos.
	h := &Habit{Name: "  Meditar  ", FrequencyType: FrecuenciaDiaria, TimesPerWeek: ptr(3), DaysOfWeek: []int{1, 2}}
	if err := h.Normalizar(); err != nil {
		t.Fatal(err)
	}
	if h.Name != "Meditar" || h.TimesPerWeek != nil || h.DaysOfWeek != nil {
		t.Fatalf("daily sin limpiar: %+v", h)
	}

	// specific_days debe limpiar timesPerWeek y ordenar los dias.
	h = &Habit{Name: "Gym", FrequencyType: FrecuenciaDiasEspecific, TimesPerWeek: ptr(3), DaysOfWeek: []int{5, 1, 3}}
	if err := h.Normalizar(); err != nil {
		t.Fatal(err)
	}
	if h.TimesPerWeek != nil || !reflect.DeepEqual(h.DaysOfWeek, []int{1, 3, 5}) {
		t.Fatalf("specific_days sin normalizar: %+v", h)
	}

	casos := []struct {
		nombre string
		h      Habit
		err    error
	}{
		{"frecuencia rara", Habit{FrequencyType: "mensual"}, ErrFrecuenciaInvalida},
		{"weekly sin veces", Habit{FrequencyType: FrecuenciaVecesPorSem}, ErrVecesPorSemanaInvalido},
		{"weekly fuera de rango", Habit{FrequencyType: FrecuenciaVecesPorSem, TimesPerWeek: ptr(9)}, ErrVecesPorSemanaInvalido},
		{"dias vacios", Habit{FrequencyType: FrecuenciaDiasEspecific, DaysOfWeek: []int{}}, ErrDiasRequeridos},
		{"dia cero", Habit{FrequencyType: FrecuenciaDiasEspecific, DaysOfWeek: []int{0}}, ErrDiaInvalido},
		{"dia ocho", Habit{FrequencyType: FrecuenciaDiasEspecific, DaysOfWeek: []int{8}}, ErrDiaInvalido},
		{"dias repetidos", Habit{FrequencyType: FrecuenciaDiasEspecific, DaysOfWeek: []int{1, 1, 3}}, ErrDiasDuplicados},
	}
	for _, c := range casos {
		if err := c.h.Normalizar(); err != c.err {
			t.Fatalf("%s: esperaba %v, obtuve %v", c.nombre, c.err, err)
		}
	}
}
