// Package address is each user's saved delivery addresses. Everyone may
// keep their own, and only their own: no role can read someone else's.
package address

import "time"

// Address is one row of the addresses table (00004_addresses.sql).
type Address struct {
	ID        int64
	UserID    int64 // whose address it is
	Name      string
	Phone     string
	Line      string
	City      string
	CreatedAt time.Time
}

// Fields is what a user may set. UserID is not here: it always comes from
// the login, never from the request.
type Fields struct {
	Name  string
	Phone string
	Line  string
	City  string
}
