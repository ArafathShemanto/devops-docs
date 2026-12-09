package auth

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrInvalidCredentials = errors.New("wrong email or password")
	ErrUnauthorized       = errors.New("login required")
)

// dummyHash is checked when the email is unknown, so a wrong email takes as
// long as a wrong password and the response time doesn't reveal which
// emails exist.
var dummyHash, _ = bcrypt.GenerateFromPassword([]byte("not-a-real-password"), bcrypt.DefaultCost)

// Service logs admins in and checks their tokens.
type Service struct {
	repo   Repository
	secret []byte
	ttl    time.Duration
}

// NewService needs the JWT signing secret and how long a token lives.
func NewService(repo Repository, secret string, ttl time.Duration) *Service {
	return &Service{repo: repo, secret: []byte(secret), ttl: ttl}
}

// Login checks the password and returns a signed token.
func (s *Service) Login(ctx context.Context, req LoginRequest) (LoginResponse, error) {
	admin, err := s.repo.ByEmail(ctx, req.Email)
	if errors.Is(err, errAdminNotFound) {
		_ = bcrypt.CompareHashAndPassword(dummyHash, []byte(req.Password))
		return LoginResponse{}, ErrInvalidCredentials
	}
	if err != nil {
		return LoginResponse{}, err
	}
	if bcrypt.CompareHashAndPassword([]byte(admin.PasswordHash), []byte(req.Password)) != nil {
		return LoginResponse{}, ErrInvalidCredentials
	}

	token, err := s.sign(admin.ID, s.ttl)
	if err != nil {
		return LoginResponse{}, fmt.Errorf("sign token: %w", err)
	}
	expires := time.Now().Add(s.ttl).UTC().Truncate(time.Second)
	return LoginResponse{Token: token, ExpiresAt: expires}, nil
}

// sign makes a token that says "admin id, valid for ttl", signed with the
// secret. Without the secret nobody can make one the server accepts.
func (s *Service) sign(id int64, ttl time.Duration) (string, error) {
	now := time.Now()
	return jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
		Subject:   strconv.FormatInt(id, 10),
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
	}).SignedString(s.secret)
}

// Verify checks a token's signature and expiry and returns the admin id.
func (s *Service) Verify(token string) (int64, error) {
	var claims jwt.RegisteredClaims
	_, err := jwt.ParseWithClaims(token, &claims,
		func(*jwt.Token) (any, error) { return s.secret, nil },
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}), // reject "alg":"none" and friends
		jwt.WithExpirationRequired(),
	)
	if err != nil {
		return 0, fmt.Errorf("%w: %w", ErrUnauthorized, err)
	}
	id, err := strconv.ParseInt(claims.Subject, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("%w: bad subject", ErrUnauthorized)
	}
	return id, nil
}

// HashPassword is what gets stored instead of the password itself.
func HashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(hash), err
}
