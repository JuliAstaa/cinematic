package service

import (
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"strconv"
	"strings"
)

// Passwords are stored as "pbkdf2-sha256$iterations$salt$key". Keeping the
// iteration count in the value lets the default rise without breaking old hashes.
const (
	scheme            = "pbkdf2-sha256"
	defaultIterations = 600_000
	keyLength         = 32
)

var b64 = base64.RawStdEncoding

func hashPassword(password string, iterations int) (string, error) {
	salt := make([]byte, 16)
	rand.Read(salt) // never fails; see crypto/rand
	key, err := pbkdf2.Key(sha256.New, password, salt, iterations, keyLength)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%s$%d$%s$%s", scheme, iterations, b64.EncodeToString(salt), b64.EncodeToString(key)), nil
}

func checkPassword(hash, password string) bool {
	parts := strings.Split(hash, "$")
	if len(parts) != 4 || parts[0] != scheme {
		return false
	}
	iterations, err1 := strconv.Atoi(parts[1])
	salt, err2 := b64.DecodeString(parts[2])
	want, err3 := b64.DecodeString(parts[3])
	if err1 != nil || err2 != nil || err3 != nil || len(want) != keyLength {
		return false
	}
	got, err := pbkdf2.Key(sha256.New, password, salt, iterations, keyLength)
	return err == nil && subtle.ConstantTimeCompare(got, want) == 1
}
