package auth

import (
	"fmt"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// Claims says who sent a request. RequireLogin puts it in the request's
// context; a handler gets it with ClaimsFrom.
type Claims struct {
	UserID int64
	Role   string
	Family string // the login this token belongs to
}

// accessClaims is the inside of an access token:
//
//	{"role":"customer","fam":"QJ3V…","sub":"2","exp":1797312000,"iat":1797311100}
//
// Anyone holding the token can read this: it is base64, not encrypted. What
// nobody can do without JWT_SECRET is change it: the signature would break.
type accessClaims struct {
	Role   string `json:"role"`
	Family string `json:"fam"`
	jwt.RegisteredClaims
}

// signAccess makes an access token for u that ends AccessTTL from now.
func (s *Service) signAccess(u User, family string, now time.Time) (string, time.Time, error) {
	exp := now.Add(s.cfg.AccessTTL)
	c := accessClaims{
		Role:   roleNames[u.RoleID],
		Family: family,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   strconv.FormatInt(u.ID, 10),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(exp),
		},
	}
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, c).SignedString(s.cfg.JWTSecret)
	return token, exp, err
}

// parseAccess checks the signature and the expiry, then says who the token
// is for.
func (s *Service) parseAccess(raw string) (Claims, error) {
	var c accessClaims
	_, err := jwt.ParseWithClaims(raw, &c,
		func(*jwt.Token) (any, error) { return s.cfg.JWTSecret, nil },
		jwt.WithValidMethods([]string{"HS256"}), // refuse "alg":"none" and every other algorithm
		jwt.WithExpirationRequired(),
	)
	if err != nil {
		return Claims{}, err
	}
	id, err := strconv.ParseInt(c.Subject, 10, 64)
	if err != nil {
		return Claims{}, fmt.Errorf("bad subject %q", c.Subject)
	}
	return Claims{UserID: id, Role: c.Role, Family: c.Family}, nil
}
