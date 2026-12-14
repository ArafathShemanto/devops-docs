package auth

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"shopapi/internal/platform/jobs"
)

const (
	purposeVerify = "verify_email"
	purposeReset  = "reset_password"

	verifyTTL = 24 * time.Hour
	resetTTL  = 30 * time.Minute // short: a reset link is a key to the account
)

var (
	ErrAlreadyVerified = errors.New("email already verified")
	ErrBadToken        = errors.New("invalid or expired token")
)

// OneTimeToken is one row of the one_time_tokens table.
type OneTimeToken struct {
	ID        int64
	UserID    int64
	Purpose   string
	TokenHash []byte
	ExpiresAt time.Time
	UsedAt    *time.Time
	CreatedAt time.Time
}

// SendVerifyEmail emails the user a link that proves the address is theirs.
func (s *Service) SendVerifyEmail(ctx context.Context, userID int64) error {
	u, err := s.User(ctx, userID)
	if err != nil {
		return err
	}
	if u.EmailVerifiedAt != nil {
		return ErrAlreadyVerified
	}
	return s.sendOneTimeToken(ctx, u.ID, purposeVerify, verifyTTL, func(token string) jobs.SendEmail {
		return jobs.SendEmail{
			To:      u.Email,
			Subject: "Verify your email",
			Body: fmt.Sprintf("Hi %s,\n\nOpen this link to verify your email (it works for 24 hours):\n%s/verify-email?token=%s\n",
				u.Name, s.cfg.BaseURL, token),
		}
	})
}

// VerifyEmail marks the email verified if the token is good.
func (s *Service) VerifyEmail(ctx context.Context, token string) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		t, err := useOneTimeToken(tx, token, purposeVerify)
		if err != nil {
			return err
		}
		return tx.Model(&User{}).Where("id = ?", t.UserID).Update("email_verified_at", time.Now()).Error
	})
}

// ForgotPassword emails a reset link if the email has an account. It
// returns nil either way, and the handler answers the same either way:
// otherwise anyone could find out here which emails have accounts.
func (s *Service) ForgotPassword(ctx context.Context, email string) error {
	var u User
	err := s.db.WithContext(ctx).Where("lower(email) = ?", email).First(&u).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		slog.Info("password reset asked for an unknown email") // the email itself stays out of the log
		return nil
	}
	if err != nil {
		return err
	}
	return s.sendOneTimeToken(ctx, u.ID, purposeReset, resetTTL, func(token string) jobs.SendEmail {
		return jobs.SendEmail{
			To:      u.Email,
			Subject: "Reset your password",
			Body: fmt.Sprintf("Hi %s,\n\nOpen this link to choose a new password (it works for 30 minutes):\n%s/reset-password?token=%s\n\nDidn't ask for this? Ignore this email; your password stays the same.\n",
				u.Name, s.cfg.BaseURL, token),
		}
	})
}

// ResetPassword sets a new password and ends every login of the user: if
// someone else knew the old password, they are out now too.
func (s *Service) ResetPassword(ctx context.Context, token, password string) error {
	hash, err := hashPassword(password)
	if err != nil {
		return err
	}
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		t, err := useOneTimeToken(tx, token, purposeReset)
		if err != nil {
			return err
		}
		if err := tx.Model(&User{}).Where("id = ?", t.UserID).Update("password_hash", hash).Error; err != nil {
			return err
		}
		return tx.Model(&Session{}).Where("user_id = ? AND revoked_at IS NULL", t.UserID).
			Update("revoked_at", time.Now()).Error
	})
}

// sendOneTimeToken stores a new token and queues the email with its link,
// in one transaction (Lesson 23): no token without its email, no email
// with a token that was never stored. Older unused tokens of the same kind
// are deleted: only the newest link works.
func (s *Service) sendOneTimeToken(ctx context.Context, userID int64, purpose string, ttl time.Duration, email func(token string) jobs.SendEmail) error {
	token := newToken()
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		err := tx.Where("user_id = ? AND purpose = ? AND used_at IS NULL", userID, purpose).
			Delete(&OneTimeToken{}).Error
		if err != nil {
			return err
		}
		err = tx.Create(&OneTimeToken{
			UserID:    userID,
			Purpose:   purpose,
			TokenHash: hashToken(token),
			ExpiresAt: time.Now().Add(ttl),
		}).Error
		if err != nil {
			return err
		}
		return s.jobs.EnqueueTx(ctx, tx, email(token))
	})
}

// useOneTimeToken marks a token used and returns its row, in one UPDATE.
// "used_at IS NULL" in the WHERE is what makes it work once: if the same
// link is opened twice at the same moment, only one UPDATE finds the row.
func useOneTimeToken(tx *gorm.DB, token, purpose string) (OneTimeToken, error) {
	var t OneTimeToken
	res := tx.Model(&t).Clauses(clause.Returning{}).
		Where("token_hash = ? AND purpose = ? AND used_at IS NULL AND expires_at > now()", hashToken(token), purpose).
		Update("used_at", time.Now())
	if res.Error != nil {
		return OneTimeToken{}, res.Error
	}
	if res.RowsAffected == 0 {
		return OneTimeToken{}, ErrBadToken
	}
	return t, nil
}
