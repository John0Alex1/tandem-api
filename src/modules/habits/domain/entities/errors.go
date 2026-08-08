package entities

import "errors"

// Errores centinela del dominio de habitos; el handler los traduce a codigos HTTP.
var (
	ErrUsuarioNoSincronizado  = errors.New("el usuario no esta sincronizado, llama primero a /auth/sync")
	ErrHabitoNoEncontrado     = errors.New("habito no encontrado")
	ErrHabitoArchivado        = errors.New("no se puede marcar un habito archivado")
	ErrFrecuenciaInvalida     = errors.New("frequencyType debe ser daily, weekly_count o specific_days")
	ErrVecesPorSemanaInvalido = errors.New("timesPerWeek es obligatorio y debe estar entre 1 y 7 para weekly_count")
	ErrDiasRequeridos         = errors.New("daysOfWeek es obligatorio y no puede ir vacio para specific_days")
	ErrDiaInvalido            = errors.New("los valores de daysOfWeek deben estar entre 1 (lunes) y 7 (domingo)")
	ErrDiasDuplicados         = errors.New("daysOfWeek no puede tener dias repetidos")
	ErrFechaInvalida          = errors.New("la fecha debe tener el formato YYYY-MM-DD")
	ErrFechaFutura            = errors.New("la fecha no puede ser futura")
)
