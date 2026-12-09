package util

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1"
	"crypto/subtle"
	"encoding/base32"
	"encoding/binary"
	"fmt"
	"net/url"
	"strings"
	"time"
)

const totpPeriodSeconds int64 = 30

// GenerateTOTPSecret generates a 160-bit Base32-encoded TOTP secret (RFC 6238).
func GenerateTOTPSecret() (string, error) {
	var buf [20]byte
	if _, err := rand.Read(buf[:]); err != nil {
		return "", err
	}
	return base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(buf[:]), nil
}

// BuildTOTPAuthURI builds an otpauth:// URI compatible with authenticator apps.
func BuildTOTPAuthURI(issuer, account, secret string) string {
	label := url.PathEscape(issuer) + ":" + url.PathEscape(account)
	q := url.Values{}
	q.Set("secret", secret)
	q.Set("issuer", issuer)
	q.Set("algorithm", "SHA1")
	q.Set("digits", "6")
	q.Set("period", "30")
	return "otpauth://totp/" + label + "?" + q.Encode()
}

func computeTOTPCode(key []byte, step int64) string {
	var counter [8]byte
	binary.BigEndian.PutUint64(counter[:], uint64(step))

	mac := hmac.New(sha1.New, key)
	mac.Write(counter[:])
	sum := mac.Sum(nil)

	offset := sum[len(sum)-1] & 0x0f
	binCode := (uint32(sum[offset]&0x7f) << 24) |
		(uint32(sum[offset+1]) << 16) |
		(uint32(sum[offset+2]) << 8) |
		uint32(sum[offset+3])
	return fmt.Sprintf("%06d", binCode%1000000)
}

// VerifyTOTP validates a 6-digit TOTP code within a +/- 1 time-step window and returns the matched step.
func VerifyTOTP(secret, code string, now time.Time) (int64, bool) {
	cleanCode := strings.TrimSpace(code)
	if len(cleanCode) != 6 {
		return 0, false
	}
	for i := 0; i < len(cleanCode); i++ {
		if cleanCode[i] < '0' || cleanCode[i] > '9' {
			return 0, false
		}
	}

	normalizedSecret := strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(secret), " ", ""))
	if normalizedSecret == "" {
		return 0, false
	}
	key, err := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(normalizedSecret)
	if err != nil || len(key) == 0 {
		return 0, false
	}

	curStep := now.Unix() / totpPeriodSeconds
	for offset := int64(-1); offset <= 1; offset++ {
		step := curStep + offset
		expected := computeTOTPCode(key, step)
		if subtle.ConstantTimeCompare([]byte(expected), []byte(cleanCode)) == 1 {
			return step, true
		}
	}
	return 0, false
}
