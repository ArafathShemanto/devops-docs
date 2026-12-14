package auth

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"shopapi/internal/platform/jobs"
	"shopapi/internal/rbac"
)

var (
	ErrEmailTaken = errors.New("email already registered")
	ErrBadLogin   = errors.New("wrong email or password")
	ErrNoUser     = errors.New("user not found")

	ErrBadRefresh     = errors.New("invalid refresh token")
	ErrRefreshExpired = errors.New("refresh token expired")
	ErrSessionEnded   = errors.New("this login has ended; log in again")
	ErrRefreshReused  = errors.New("refresh token reused; this login was ended everywhere")
)

// Config is what auth needs from the app's settings.
type Config struct {
	JWTSecret  []byte        // signs access tokens; at least 32 bytes
	AccessTTL  time.Duration // how long an access token works (15m)
	RefreshTTL time.Duration // how long a refresh token works (168h = 7 days)
	BaseURL    string        // the website, for links in emails

	Origins      []string // websites whose pages may use the refresh cookie
	CookieSecure bool     // the cookie goes over HTTPS only
}

// Service holds the rules of auth and talks to the database. The handler
// only turns HTTP into calls to it and its errors into status codes.
type Service struct {
	db    *gorm.DB
	cfg   Config
	jobs  *jobs.Queue // emails go out through the job queue (Lesson 23)
	perms *rbac.Store // what each role may do (Lesson 11)
}

func NewService(db *gorm.DB, cfg Config, queue *jobs.Queue, perms *rbac.Store) *Service {
	return &Service{db: db, cfg: cfg, jobs: queue, perms: perms}
}

// Tokens is what a login or a refresh gives back.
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

// Refresh swaps a refresh token for a new pair (rotation): every refresh
// token works once. If a used one comes back, two people hold tokens of
// this login, the user and a thief, and we can't tell which is which. So
// the whole family ends, and the real user logs in again.
func (s *Service) Refresh(ctx context.Context, raw, userAgent, ip string) (User, Tokens, error) {
	var (
		u      User
		t      Tokens
		reused Session // set when a used token came back
	)
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// FOR UPDATE locks the row: two refreshes with the same token wait
		// for each other here, and only the first can swap it.
		var old Session
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("token_hash = ?", hashToken(raw)).First(&old).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrBadRefresh
		}
		if err != nil {
			return err
		}

		now := time.Now()
		switch {
		case old.UsedAt != nil:
			reused = old
			// Return nil, not an error: an error rolls back the whole
			// transaction, this UPDATE too, and the thief's token would
			// keep working. We report the reuse after the commit.
			return s.revokeFamily(tx, old.Family, now)
		case old.RevokedAt != nil:
			return ErrSessionEnded
		case now.After(old.ExpiresAt):
			return ErrRefreshExpired
		}

		if err := tx.Model(&old).Update("used_at", now).Error; err != nil {
			return err
		}
		// Load the user again: if their role changed a minute ago, the new
		// access token carries the new role.
		if err := tx.First(&u, old.UserID).Error; err != nil {
			return err
		}
		t, err = s.newSession(tx, u, old.Family, userAgent, ip)
		return err
	})
	if err != nil {
		return User{}, Tokens{}, err
	}
	if reused.ID != 0 {
		slog.Warn("refresh token reused: login ended", "user_id", reused.UserID, "family", reused.Family)
		return User{}, Tokens{}, ErrRefreshReused
	}
	return u, t, nil
}

// Logout ends the login a refresh token belongs to: its whole family.
// Logging out twice, or with an unknown token, is no error: the result is
// the same.
func (s *Service) Logout(ctx context.Context, raw string) error {
	return s.db.WithContext(ctx).Exec(`
		UPDATE sessions SET revoked_at = now()
		WHERE family = (SELECT family FROM sessions WHERE token_hash = ?)
		  AND revoked_at IS NULL`, hashToken(raw)).Error
}

// LogoutAll ends every login of a user: "log out on all devices".
func (s *Service) LogoutAll(ctx context.Context, userID int64) error {
	return EndSessions(s.db.WithContext(ctx), userID, time.Now())
}

// EndSessions ends every login of a user: their refresh tokens stop
// working. Other modules call it inside their own transaction (tx), so it
// happens together with the rest of their change, or not at all.
func EndSessions(tx *gorm.DB, userID int64, now time.Time) error {
	return tx.Model(&Session{}).
		Where("user_id = ? AND revoked_at IS NULL", userID).
		Update("revoked_at", now).Error
}

func (s *Service) revokeFamily(tx *gorm.DB, family string, now time.Time) error {
	return tx.Model(&Session{}).
		Where("family = ? AND revoked_at IS NULL", family).
		Update("revoked_at", now).Error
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
