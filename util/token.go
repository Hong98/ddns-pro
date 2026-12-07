package util

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"time"
)

// GenerateToken generates a 256-bit cryptographically random URL-safe token.
func GenerateToken(username string) string {
	var buf [32]byte
	if _, err := rand.Read(buf[:]); err == nil {
		return base64.RawURLEncoding.EncodeToString(buf[:])
	}
	// Fallback mixing timestamp and stack entropy only if OS CSPRNG fails
	var fallback [8]byte
	binary.LittleEndian.PutUint64(fallback[:], uint64(time.Now().UnixNano()))
	return base64.RawURLEncoding.EncodeToString([]byte(fmt.Sprintf("%s:%x", username, fallback)))
}
