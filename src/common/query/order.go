package query

// SafeOrderClause construye una cláusula ORDER BY validando la columna contra una
// allowlist y la dirección contra {asc,desc}. Es la defensa de fondo frente a la
// inyección SQL en order_by: aunque el DTO valide con `oneof`, la concatenación de
// strings en GORM `.Order(...)` no debe depender solo de esa validación de entrada.
func SafeOrderClause(orderBy, ordered string, allowed map[string]bool, fallback string) string {
	if !allowed[orderBy] {
		orderBy = fallback
	}
	if ordered != "asc" && ordered != "desc" {
		ordered = "desc"
	}
	return orderBy + " " + ordered
}
