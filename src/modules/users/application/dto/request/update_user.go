package request

// UpdateMeRequest usa punteros para distinguir "no enviado" de "vacio".
type UpdateMeRequest struct {
	Name     *string `json:"name" validate:"omitempty,min=1,max=120"`
	Currency *string `json:"currency" validate:"omitempty,oneof=COP USD EUR MXN"`
}
