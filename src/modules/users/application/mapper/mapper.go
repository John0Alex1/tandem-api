package mapper

import (
	response "tandem-api/src/modules/users/application/dto/response"
	entities "tandem-api/src/modules/users/domain/entities"
)

// ToUserResponse traduce la entidad de dominio a su DTO de salida.
func ToUserResponse(u *entities.User) response.UserResponse {
	return response.UserResponse{
		ID:          u.ID,
		FirebaseUID: u.FirebaseUID,
		Email:       u.Email,
		Name:        u.Name,
		PhotoURL:    u.PhotoURL,
		Currency:    u.Currency,
		CreatedAt:   u.CreatedAt,
		UpdatedAt:   u.UpdatedAt,
	}
}
