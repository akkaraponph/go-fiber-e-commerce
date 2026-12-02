package utils

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"errors"
)

// ErrInvalidByteLength indicates a non-positive random byte length was requested.
var ErrInvalidByteLength = errors.New("byte length must be positive")

// RandomToken generates numBytes cryptographically random bytes encoded as unpadded base64url.
func RandomToken(numBytes int) (string, error) {
	if numBytes <= 0 {
		return "", ErrInvalidByteLength
	}
	buf := make([]byte, numBytes)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

// SHA256Hex returns the lowercase hexadecimal SHA-256 digest of value.
func SHA256Hex(value string) string {
	sum := sha256.Sum256([]byte(value))
	return hex.EncodeToString(sum[:])
}

// ConstantTimeEqual compares two strings in constant time when their lengths match.
func ConstantTimeEqual(a, b string) bool {
	return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1
}
