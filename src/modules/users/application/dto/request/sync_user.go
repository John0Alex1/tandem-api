package request

// SyncUserRequest son los campos OPCIONALES de la app; la identidad sale del token.
type SyncUserRequest struct {
	Currency string `json:"currency" validate:"omitempty,oneof=COP USD EUR MXN"`
}
