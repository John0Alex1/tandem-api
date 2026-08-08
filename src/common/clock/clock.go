package clock

import "time"

// Zona en la que se decide que dia es "hoy"; la conexion a Postgres va en UTC.
const zonaApp = "America/Bogota"

var zona = cargarZona()

// Si el sistema no trae la base de zonas, el offset fijo de Colombia es equivalente.
func cargarZona() *time.Location {
	loc, err := time.LoadLocation(zonaApp)
	if err != nil {
		return time.FixedZone("-05", -5*60*60)
	}
	return loc
}

func Location() *time.Location {
	return zona
}

// Civil descarta la hora y la zona: solo Y/M/D a medianoche UTC.
func Civil(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

// Hoy es la fecha civil del dia en curso en la zona de la app.
func Hoy() time.Time {
	return Civil(time.Now().In(zona))
}

// DiaISO devuelve 1 para lunes y 7 para domingo, como days_of_week.
func DiaISO(t time.Time) int {
	d := int(t.Weekday())
	if d == 0 {
		return 7
	}
	return d
}

// InicioSemana devuelve el lunes de la semana a la que pertenece t.
func InicioSemana(t time.Time) time.Time {
	c := Civil(t)
	return c.AddDate(0, 0, -(DiaISO(c) - 1))
}
