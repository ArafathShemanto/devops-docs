package auth

import (
	"errors"

	"golang.org/x/crypto/bcrypt"
)

// passwordCost is how slow bcrypt is: 12 takes about a quarter of a second.
// Slow on purpose. Login waits that once, but someone who stole the
// database waits that long for every password they guess.
const passwordCost = 12

var ErrPasswordTooLong = errors.New("password is too long")

// hashPassword returns a bcrypt hash like "$2a$12$<salt><hash>". The salt is
// random, so the same password gives a different hash every time.
func hashPassword(password string) (string, error) {
	h, err := bcrypt.GenerateFromPassword([]byte(password), passwordCost)
	if errors.Is(err, bcrypt.ErrPasswordTooLong) { // bcrypt reads at most 72 bytes
		return "", ErrPasswordTooLong
	}
	return string(h), err
}

// checkPassword says whether password matches the hash.
func checkPassword(hash, password string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}

// dummyHash is checked when nobody has the email, so a wrong email takes as
// long as a wrong password. Made once, when the program starts.
var dummyHash, _ = hashPassword("no-such-user-password")
