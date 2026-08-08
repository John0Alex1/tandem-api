package entities

import (
	"time"

	clock "tandem-api/src/common/clock"
)

// Ventana de logs sobre la que se calculan rachas y records.
const VentanaDias = 120

type ProgresoSemana struct {
	Done   int
	Target int
}

// EstadoHabito es todo lo derivado de los logs; nada de esto se persiste.
type EstadoHabito struct {
	DoneToday    bool
	Streak       int
	Record       int
	WeekDaysDone []int
	WeekProgress *ProgresoSemana
	DueToday     bool
}

// CalcularEstado deriva el estado del habito a partir de sus fechas con log.
func CalcularEstado(h *Habit, logs map[time.Time]bool, hoy time.Time) EstadoHabito {
	estado := EstadoHabito{
		DoneToday:    logs[hoy],
		WeekDaysDone: diasHechosDeLaSemana(logs, hoy),
	}

	if h.FrequencyType == FrecuenciaVecesPorSem {
		estado.Streak, estado.Record, estado.WeekProgress = estadoPorSemanas(h, logs, hoy)
		estado.DueToday = estado.WeekProgress.Done < estado.WeekProgress.Target
		return estado
	}

	estado.Streak, estado.Record = estadoPorDias(h, logs, hoy)
	estado.DueToday = h.EsExigible(clock.DiaISO(hoy))
	return estado
}

// Los dias 1..7 de la semana en curso que ya tienen log, para pintar los chips L-D.
func diasHechosDeLaSemana(logs map[time.Time]bool, hoy time.Time) []int {
	dias := make([]int, 0, 7)
	inicio := clock.InicioSemana(hoy)
	for i := 0; i < 7; i++ {
		d := inicio.AddDate(0, 0, i)
		if logs[d] {
			dias = append(dias, clock.DiaISO(d))
		}
	}
	return dias
}

// Racha y record de daily y specific_days: la unidad es el dia exigible.
func estadoPorDias(h *Habit, logs map[time.Time]bool, hoy time.Time) (int, int) {
	exigibles := make([]time.Time, 0, VentanaDias)
	for i := VentanaDias - 1; i >= 0; i-- {
		d := hoy.AddDate(0, 0, -i)
		if h.EsExigible(clock.DiaISO(d)) {
			exigibles = append(exigibles, d)
		}
	}

	cumplido := func(d time.Time) bool { return logs[d] }
	return racha(exigibles, cumplido), record(exigibles, cumplido)
}

// Racha y record de weekly_count: la unidad es la semana que alcanza el objetivo.
func estadoPorSemanas(h *Habit, logs map[time.Time]bool, hoy time.Time) (int, int, *ProgresoSemana) {
	objetivo := 1
	if h.TimesPerWeek != nil {
		objetivo = *h.TimesPerWeek
	}

	// Se arranca en la primera semana COMPLETA de la ventana: una semana partida por
	// el borde contaria como fallida y cortaria la racha sin motivo.
	limite := hoy.AddDate(0, 0, -(VentanaDias - 1))
	primera := clock.InicioSemana(limite)
	if primera.Before(limite) {
		primera = primera.AddDate(0, 0, 7)
	}

	semanas := make([]time.Time, 0, VentanaDias/7+1)
	for s := primera; !s.After(hoy); s = s.AddDate(0, 0, 7) {
		semanas = append(semanas, s)
	}

	hechosEnSemana := func(inicio time.Time) int {
		n := 0
		for i := 0; i < 7; i++ {
			if logs[inicio.AddDate(0, 0, i)] {
				n++
			}
		}
		return n
	}
	cumplida := func(inicio time.Time) bool { return hechosEnSemana(inicio) >= objetivo }

	progreso := &ProgresoSemana{Done: hechosEnSemana(clock.InicioSemana(hoy)), Target: objetivo}
	return racha(semanas, cumplida), record(semanas, cumplida), progreso
}

// El periodo en curso no rompe la racha mientras siga abierto: si aun no esta
// cumplido se ignora y la cuenta arranca en el anterior, en vez de valer 0.
func racha(periodos []time.Time, cumplido func(time.Time) bool) int {
	i := len(periodos) - 1
	if i >= 0 && !cumplido(periodos[i]) {
		i--
	}

	n := 0
	for i >= 0 && cumplido(periodos[i]) {
		n++
		i--
	}
	return n
}

// Racha mas larga dentro de la ventana; no es el record historico absoluto.
func record(periodos []time.Time, cumplido func(time.Time) bool) int {
	mejor, actual := 0, 0
	for _, p := range periodos {
		if !cumplido(p) {
			actual = 0
			continue
		}
		actual++
		if actual > mejor {
			mejor = actual
		}
	}
	return mejor
}
