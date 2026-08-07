package entities

import "time"

// User es la entidad de dominio: sin tags de gorm ni de json a proposito.
type User struct {
	ID          int64
	FirebaseUID string
	Email       string
	Name        string
	PhotoURL    string
	Currency    string

	CreatedAt time.Time
	UpdatedAt time.Time
}

// ProfileChanges es un cambio parcial: un puntero en nil no se toca.
type ProfileChanges struct {
	Name     *string
	Currency *string
}

// IsEmpty indica que no llego ningun campo que actualizar.
func (c ProfileChanges) IsEmpty() bool {
	return c.Name == nil && c.Currency == nil
}
