package user

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"shopapi/internal/audit"
	"shopapi/internal/auth"
)

var (
	ErrNotFound  = errors.New("user not found")
	ErrSelf      = errors.New("you cannot change your own role")
	ErrLastOwner = errors.New("the shop needs at least one owner")
)

type Service struct {
	db *gorm.DB
}

func NewService(db *gorm.DB) *Service {
	return &Service{db: db}
}

// List returns users by id; roleID 0 means every role.
func (s *Service) List(ctx context.Context, roleID int16) ([]User, error) {
	q := s.db.WithContext(ctx).Order("id").Limit(100)
	if roleID != 0 {
		q = q.Where("role_id = ?", roleID)
	}
	var us []User
	err := q.Find(&us).Error
	return us, err
}

// ChangeRole gives user targetID a new role. In one transaction it also
// ends all their logins (the new role comes with their next login) and
// writes the audit record.
func (s *Service) ChangeRole(ctx context.Context, actorID, targetID int64, role int16) (User, error) {
	if actorID == targetID {
		return User{}, ErrSelf
	}
	var u User
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Lock the owners' rows first. If two owners demote each other at
		// the same moment, the second one waits here, then sees only one
		// owner left.
		var owners []int64
		err := tx.Model(&User{}).Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("role_id = ?", auth.RoleOwner).Pluck("id", &owners).Error
		if err != nil {
			return err
		}

		err = tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&u, targetID).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		if u.RoleID == role {
			return nil // already that role: nothing changes, nothing to record
		}
		if u.RoleID == auth.RoleOwner && len(owners) == 1 {
			return ErrLastOwner
		}

		from := u.RoleID
		if err := tx.Model(&u).Update("role_id", role).Error; err != nil {
			return err
		}
		if err := auth.EndSessions(tx, u.ID, time.Now()); err != nil {
			return err
		}
		return audit.Log(tx, audit.Entry{
			ActorID:    actorID,
			Action:     "user.role_changed",
			TargetType: "user",
			TargetID:   u.ID,
			Details:    map[string]any{"from": auth.RoleName(from), "to": auth.RoleName(role)},
		})
	})
	if err != nil {
		return User{}, err
	}
	return u, nil
}
