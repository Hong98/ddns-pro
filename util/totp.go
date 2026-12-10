package util

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base32"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	qrcode "github.com/skip2/go-qrcode"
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

// GenerateTOTPQRCodeDataURI encodes an otpauth:// URI into a base64 PNG data URI.
func GenerateTOTPQRCodeDataURI(otpauthURI string) (string, error) {
	if strings.TrimSpace(otpauthURI) == "" {
		return "", errors.New("empty otpauth URI")
	}
	pngBytes, err := qrcode.Encode(otpauthURI, qrcode.Medium, 200)
	if err != nil {
		return "", err
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(pngBytes), nil
}

// GenerateRecoveryCode returns an unbiased 8-digit CSPRNG verification code for 2FA email recovery.
func GenerateRecoveryCode() (string, error) {
	const codeLen = 8
	out := make([]byte, 0, codeLen)
	var buf [32]byte
	for len(out) < codeLen {
		if _, err := rand.Read(buf[:]); err != nil {
			return "", err
		}
		for _, b := range buf {
			if b >= 250 {
				continue
			}
			out = append(out, '0'+(b%10))
			if len(out) == codeLen {
				break
			}
		}
	}
	return string(out), nil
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

const backupCodeAlphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789" // 32 chars -> zero modulo bias with b & 31

func normalizeBackupCode(raw string) string {
	cleaned := strings.ToUpper(strings.TrimSpace(raw))
	cleaned = strings.ReplaceAll(cleaned, "-", "")
	cleaned = strings.ReplaceAll(cleaned, " ", "")
	return cleaned
}

// HashBackupCode returns the canonical SHA-256 digest stored for a 2FA backup code.
func HashBackupCode(raw string) string {
	norm := normalizeBackupCode(raw)
	sum := sha256.Sum256([]byte(norm))
	return "sha256:" + hex.EncodeToString(sum[:])
}

// GenerateBackupCodes generates n one-time recovery codes (XXXX-XXXX) and their SHA-256 digests.
func GenerateBackupCodes(n int) (plain []string, hashed []string, err error) {
	if n <= 0 {
		n = 8
	}
	plain = make([]string, 0, n)
	hashed = make([]string, 0, n)
	seen := make(map[string]struct{}, n)
	var buf [8]byte
	for len(plain) < n {
		if _, err := rand.Read(buf[:]); err != nil {
			return nil, nil, err
		}
		var code [8]byte
		for i := 0; i < 8; i++ {
			code[i] = backupCodeAlphabet[buf[i]&31]
		}
		formatted := string(code[:4]) + "-" + string(code[4:])
		if _, dup := seen[formatted]; dup {
			continue
		}
		seen[formatted] = struct{}{}
		plain = append(plain, formatted)
		hashed = append(hashed, HashBackupCode(formatted))
	}
	return plain, hashed, nil
}

// MatchAndConsumeBackupCode verifies candidate against hashed backup codes in constant time
// and returns the remaining unused digests if matched.
func MatchAndConsumeBackupCode(hashes []string, candidate string) ([]string, bool) {
	norm := normalizeBackupCode(candidate)
	if len(norm) != 8 {
		return hashes, false
	}
	for i := 0; i < len(norm); i++ {
		c := norm[i]
		if !((c >= 'A' && c <= 'Z') || (c >= '2' && c <= '9')) {
			return hashes, false
		}
	}

	target := HashBackupCode(norm)
	matchedIdx := -1
	for i, h := range hashes {
		if subtle.ConstantTimeCompare([]byte(h), []byte(target)) == 1 {
			matchedIdx = i
		}
	}
	if matchedIdx < 0 {
		return hashes, false
	}
	remaining := make([]string, 0, len(hashes)-1)
	for i, h := range hashes {
		if i != matchedIdx {
			remaining = append(remaining, h)
		}
	}
	return remaining, true
}
