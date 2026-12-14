package auth

import (
	"log/slog"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// DemoSeeder adds one account for each of the other three roles, all with
// the same password, so every lesson from here on can try each role:
//
//	manager@shop.test  staff@shop.test  customer@shop.test
//
// Only for development: main runs it only with -seed-demo and APP_ENV=dev.
func DemoSeeder(password string) func(tx *gorm.DB) error {
	return func(tx *gorm.DB) error {
		hash, err := hashPassword(password)
		if err != nil {
			return err
		}
		now := time.Now()
		demo := []User{
			{Name: "Demo Manager", Email: "manager@shop.test", RoleID: RoleManager},
			{Name: "Demo Staff", Email: "staff@shop.test", RoleID: RoleStaff},
			{Name: "Demo Customer", Email: "customer@shop.test", RoleID: RoleCustomer},
		}
		for _, u := range demo {
			u.PasswordHash = hash
			u.EmailVerifiedAt = &now
			// The email is already there (second run): do nothing.
			res := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&u)
			if res.Error != nil {
				return res.Error
			}
			if res.RowsAffected == 1 {
				slog.Info("demo account created", "id", u.ID, "email", u.Email, "role", roleNames[u.RoleID])
			}
		}
		return nil
	}
}
