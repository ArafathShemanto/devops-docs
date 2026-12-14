package auth

import (
	"errors"
	"fmt"
	"log/slog"
	"time"

	"gorm.io/gorm"
)

// OwnerSeeder makes the shop's first owner from OWNER_EMAIL and
// OWNER_PASSWORD when there is no owner yet. Sign-up only makes customers,
// so without it nobody could ever run the shop. It runs on every start and
// does nothing once an owner exists.
func OwnerSeeder(email, password string) func(tx *gorm.DB) error {
	return func(tx *gorm.DB) error {
		if email == "" {
			return nil
		}
		var owners int64
		if err := tx.Model(&User{}).Where("role_id = ?", RoleOwner).Count(&owners).Error; err != nil {
			return err
		}
		if owners > 0 {
			return nil
		}
		hash, err := hashPassword(password)
		if err != nil {
			return err
		}
		now := time.Now()
		u := User{Name: "Owner", Email: email, PasswordHash: hash, RoleID: RoleOwner, EmailVerifiedAt: &now}
		err = tx.Create(&u).Error
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return fmt.Errorf("OWNER_EMAIL %s already belongs to another account", email)
		}
		if err != nil {
			return err
		}
		slog.Info("owner account created", "id", u.ID, "email", email)
		return nil
	}
}
