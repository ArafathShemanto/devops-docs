package auth

import (
	"context"
	"errors"

	"gorm.io/gorm"
)

var errAdminNotFound = errors.New("admin not found")

// Repository is everything the service needs from the database.
type Repository interface {
	ByEmail(ctx context.Context, email string) (Admin, error)
}

type gormRepository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &gormRepository{db: db}
}

func (r *gormRepository) ByEmail(ctx context.Context, email string) (Admin, error) {
	var a Admin
	err := r.db.WithContext(ctx).Where("email = ?", email).First(&a).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return Admin{}, errAdminNotFound
	}
	return a, err
}
