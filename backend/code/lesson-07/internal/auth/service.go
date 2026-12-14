package auth

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"
)

var (
	ErrEmailTaken = errors.New("email already registered")
	ErrBadLogin   = errors.New("wrong email or password")
	ErrNoUser     = errors.New("user not found")
)

// Config is what auth needs from the app's settings.
type Config struct {
	JWTSecret  []byte        // signs access tokens; at least 32 bytes
	AccessTTL  time.Duration // how long an access token works (15m)
	RefreshTTL time.Duration // how long a refresh token works (168h = 7 days)
}

// Service holds the rules of auth and talks to the database. The handler
// only turns HTTP into calls to it and its errors into status codes.
type Service struct {
	db  *gorm.DB
	cfg Config
}

func NewService(db *gorm.DB, cfg Config) *Service {
	return &Service{db: db, cfg: cfg}
}

// Tokens is what a login gives back.
type Tokens struct {
	Access         string
	AccessExpires  time.Time
	Refresh        string
	RefreshExpires time.Time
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

// Login checks the password and starts a new login: an access token and a
// refresh token of a new family. Wrong email and wrong password get the same
// error, so the answer doesn't tell which emails have accounts.
func (s *Service) Login(ctx context.Context, email, password, userAgent, ip string) (User, Tokens, error) {
	var u User
	err := s.db.WithContext(ctx).Where("lower(email) = ?", email).First(&u).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		checkPassword(dummyHash, password) // take as long as a real check
		return User{}, Tokens{}, ErrBadLogin
	}
	if err != nil {
		return User{}, Tokens{}, err
	}
	if !checkPassword(u.PasswordHash, password) {
		return User{}, Tokens{}, ErrBadLogin
	}
	t, err := s.newSession(s.db.WithContext(ctx), u, newFamily(), userAgent, ip)
	return u, t, err
}

// User loads one user by id.
func (s *Service) User(ctx context.Context, id int64) (User, error) {
	var u User
	err := s.db.WithContext(ctx).First(&u, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return User{}, ErrNoUser
	}
	return u, err
}

// newSession signs an access token and stores a new refresh token in the
// family. The client gets the token; the database keeps only its hash.
func (s *Service) newSession(tx *gorm.DB, u User, family, userAgent, ip string) (Tokens, error) {
	now := time.Now()
	access, accessExp, err := s.signAccess(u, family, now)
	if err != nil {
		return Tokens{}, err
	}
	refresh := newToken()
	sess := Session{
		UserID:    u.ID,
		Family:    family,
		TokenHash: hashToken(refresh),
		ExpiresAt: now.Add(s.cfg.RefreshTTL),
		UserAgent: userAgent,
		IP:        ip,
	}
	if err := tx.Create(&sess).Error; err != nil {
		return Tokens{}, err
	}
	return Tokens{Access: access, AccessExpires: accessExp, Refresh: refresh, RefreshExpires: sess.ExpiresAt}, nil
}
