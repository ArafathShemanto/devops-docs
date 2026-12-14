package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
)

// newToken returns 32 random bytes as 43 URL-safe characters. That is 256
// bits: nobody guesses it.
func newToken() string {
	b := make([]byte, 32)
	rand.Read(b) // never fails on supported platforms
	return base64.RawURLEncoding.EncodeToString(b)
}

// hashToken is what the database keeps instead of the token, so a leaked
// sessions table gives nobody a working token. SHA-256 is enough here:
// bcrypt is for passwords people choose; this token is already random.
func hashToken(token string) []byte {
	h := sha256.Sum256([]byte(token))
	return h[:]
}

// newFamily names one login: 26 random characters.
func newFamily() string {
	return rand.Text()
}
