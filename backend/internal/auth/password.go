// Package auth: password hashing, JWT tokens and the authenticated actor.
package auth

import (
	"crypto/rand"
	"math/big"
	"testing"

	"golang.org/x/crypto/bcrypt"
)

const bcryptCost = 12

// cost is the bcrypt cost; tests use the minimum cost to stay fast.
func cost() int {
	if testing.Testing() {
		return bcrypt.MinCost
	}
	return bcryptCost
}

// HashPassword returns a bcrypt hash of the password.
func HashPassword(password string) (string, error) {
	b, err := bcrypt.GenerateFromPassword([]byte(password), cost())
	return string(b), err
}

// bulkCost is the bcrypt cost of the one-time passwords of an import, which hashes hundreds at once and must
// answer within the request timeout. The password is random (about 80 bits), so the cost only slows a login.
const bulkCost = 10

// HashPasswordBulk is HashPassword with the lower cost used when many accounts are created in one request.
func HashPasswordBulk(password string) (string, error) {
	c := bulkCost
	if testing.Testing() {
		c = bcrypt.MinCost
	}
	b, err := bcrypt.GenerateFromPassword([]byte(password), c)
	return string(b), err
}

// CheckPassword reports whether the password matches the hash.
func CheckPassword(hash, password string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}

// passwordAlphabet leaves out look-alike characters (0/O, 1/l/I) so a one-time password can be read aloud.
const passwordAlphabet = "abcdefghijkmnpqrstuvwxyzABCDEFGHJKLMNPQRSTUVWXYZ23456789"

// GeneratePassword returns a random one-time password of 14 characters (about 80 bits of entropy).
func GeneratePassword() (string, error) {
	const n = 14
	max := big.NewInt(int64(len(passwordAlphabet)))
	out := make([]byte, n)
	for i := range out {
		v, err := rand.Int(rand.Reader, max)
		if err != nil {
			return "", err
		}
		out[i] = passwordAlphabet[v.Int64()]
	}
	return string(out), nil
}
