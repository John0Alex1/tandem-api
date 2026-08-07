package infrastructure

import (
	"context"
	"errors"
	"time"

	db "tandem-api/src/infrastructure/db/adapter"
	models "tandem-api/src/infrastructure/db/models"
	entities "tandem-api/src/modules/users/domain/entities"
	repositories "tandem-api/src/modules/users/domain/repositories"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type UserDAO struct {
	conn *db.DBConnection
}

var _ repositories.UserRepository = (*UserDAO)(nil)

func NewUserRepository(conn *db.DBConnection) repositories.UserRepository {
	return &UserDAO{conn: conn}
}

// toEntity y toModel son la unica traduccion modelo <-> entidad del sistema.
func toEntity(m *models.User) *entities.User {
	return &entities.User{
		ID:          m.ID,
		FirebaseUID: m.FirebaseUID,
		Email:       m.Email,
		Name:        m.Name,
		PhotoURL:    m.PhotoURL,
		Currency:    m.Currency,
		CreatedAt:   m.CreatedAt,
		UpdatedAt:   m.UpdatedAt,
	}
}

func toModel(e *entities.User) models.User {
	// El ID se omite a proposito: lo genera Postgres (GENERATED ALWAYS).
	return models.User{
		FirebaseUID: e.FirebaseUID,
		Email:       e.Email,
		Name:        e.Name,
		PhotoURL:    e.PhotoURL,
		Currency:    e.Currency,
	}
}

func (d *UserDAO) CreateIfNotExists(ctx context.Context, u *entities.User) (*entities.User, bool, error) {
	m := toModel(u)

	res := d.conn.WithContext(ctx).
		Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "firebase_uid"}},
			DoNothing: true,
		}).
		Create(&m)
	if res.Error != nil {
		return nil, false, res.Error
	}
	if res.RowsAffected == 1 {
		return toEntity(&m), true, nil
	}

	existing, err := d.FindByFirebaseUID(ctx, u.FirebaseUID)
	if err != nil {
		return nil, false, err
	}
	return existing, false, nil
}

func (d *UserDAO) FindByFirebaseUID(ctx context.Context, firebaseUID string) (*entities.User, error) {
	var m models.User
	err := d.conn.WithContext(ctx).
		Where("firebase_uid = ?", firebaseUID).
		First(&m).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, entities.ErrUserNotFound
		}
		return nil, err
	}
	return toEntity(&m), nil
}

func (d *UserDAO) UpdateProfile(ctx context.Context, firebaseUID string, ch entities.ProfileChanges) (*entities.User, error) {

	fields := map[string]interface{}{"updated_at": time.Now().UTC()}
	if ch.Name != nil {
		fields["name"] = *ch.Name
	}
	if ch.Currency != nil {
		fields["currency"] = *ch.Currency
	}

	var m models.User
	res := d.conn.WithContext(ctx).
		Model(&m).
		Clauses(clause.Returning{}). // recupera la fila actualizada en el mismo viaje
		Where("firebase_uid = ?", firebaseUID).
		Updates(fields)
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return nil, entities.ErrUserNotFound
	}
	return toEntity(&m), nil
}
