package auth

import (
	"context"
	"errors"

	"gorm.io/gorm"
)

var ErrEmailTaken = errors.New("email already registered")

// Service holds the rules of auth and talks to the database. The handler
// only turns HTTP into calls to it and its errors into status codes.
type Service struct {
	db *gorm.DB
}

func NewService(db *gorm.DB) *Service {
	return &Service{db: db}
}

// Register makes a new customer account. Everyone who signs up is a
// customer; other roles are given by the owner (Lesson 14).
func (s *Service) Register(ctx context.Context, name, email, password string) (User, error) {
	hash, err := hashPassword(password)
	if err != nil {
		return User{}, err
	}
	u := User{Name: name, Email: email, PasswordHash: hash, RoleID: RoleCustomer}

	// No "is this email free?" SELECT first: two sign-ups at the same moment
	// would both see "free". The UNIQUE index decides, and GORM turns its
	// error into ErrDuplicatedKey (TranslateError, Lesson 3).
	err = s.db.WithContext(ctx).Create(&u).Error
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return User{}, ErrEmailTaken
	}
	return u, err
}
