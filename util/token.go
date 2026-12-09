package util

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
)

// GenerateToken generates a 256-bit cryptographically random URL-safe token.
func GenerateToken(_ string) string {
	var buf [32]byte
	if _, err := rand.Read(buf[:]); err != nil {
		panic(fmt.Sprintf("crypto/rand failed: %v", err))
	}
	return base64.RawURLEncoding.EncodeToString(buf[:])
}
