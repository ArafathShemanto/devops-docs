package auth

import (
	"strings"

	"gorm.io/gorm"
)

// SeedAdmin creates the first admin when the admins table is empty. Later
// changes to ADMIN_PASSWORD don't touch an admin that already exists.
func SeedAdmin(email, password string) func(tx *gorm.DB) error {
	return func(tx *gorm.DB) error {
		var count int64
		if err := tx.Model(&Admin{}).Count(&count).Error; err != nil {
			return err
		}
		if count > 0 {
			return nil
		}
		hash, err := HashPassword(password)
		if err != nil {
			return err
		}
		return tx.Create(&Admin{Email: strings.ToLower(email), PasswordHash: hash}).Error
	}
}
