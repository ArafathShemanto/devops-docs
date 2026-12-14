// Package user is the shop's people as the shop's managers see them: the
// list of accounts, and changing someone's role.
package user

import "time"

// User is the part of a users row this module needs. (auth has the full
// row; this module never touches passwords.)
type User struct {
	ID        int64
	Name      string
	Email     string
	RoleID    int16
	CreatedAt time.Time
	UpdatedAt time.Time
}
