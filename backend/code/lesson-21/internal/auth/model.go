// Package auth is everything about who you are: register, login, tokens,
// email check and password reset.
package auth

import "time"

// The four roles, numbered as in the roles table (00001_roles.sql).
const (
	RoleOwner    int16 = 1
	RoleManager  int16 = 2
	RoleStaff    int16 = 3
	RoleCustomer int16 = 4
)

var roleNames = map[int16]string{
	RoleOwner:    "owner",
	RoleManager:  "manager",
	RoleStaff:    "staff",
	RoleCustomer: "customer",
}

// RoleName is the name of a role id: 3 -> "staff". "" if there is none.
func RoleName(id int16) string {
	return roleNames[id]
}

// RoleID is the id of a role name: "staff" -> 3.
func RoleID(name string) (int16, bool) {
	for id, n := range roleNames {
		if n == name {
			return id, true
		}
	}
	return 0, false
}

// User is one row of the users table. It has no JSON tags on purpose: a
// request body is never read into it, and it is never sent back as it is.
// dto.go has the shapes that go in and out.
type User struct {
	ID              int64
	Name            string
	Email           string
	PasswordHash    string
	RoleID          int16
	EmailVerifiedAt *time.Time
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

// Session is one row of the sessions table: one refresh token.
type Session struct {
	ID        int64
	UserID    int64
	Family    string
	TokenHash []byte
	ExpiresAt time.Time
	UsedAt    *time.Time
	RevokedAt *time.Time
	UserAgent string
	IP        string
	CreatedAt time.Time
}
