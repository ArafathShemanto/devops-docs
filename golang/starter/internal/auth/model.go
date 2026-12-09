// Package auth is the admin login module: the admins table, password
// hashing, JWT tokens and the middleware that guards admin routes.
package auth

import "time"

// Admin is one row of the admins table.
type Admin struct {
	ID           int64     `json:"id"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"` // never sent to a client
	CreatedAt    time.Time `json:"created_at"`
}
