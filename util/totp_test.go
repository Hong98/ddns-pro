package util

import (
	"encoding/base32"
	"testing"
	"time"
)

func TestTOTPGenerateAndVerify(t *testing.T) {
	secret, err := GenerateTOTPSecret()
	if err != nil {
		t.Fatalf("GenerateTOTPSecret: %v", err)
	}
	uri := BuildTOTPAuthURI("DDNS-PRO", "admin", secret)
	if uri == "" {
		t.Fatal("expected non-empty otpauth URI")
	}

	key, err := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(secret)
	if err != nil {
		t.Fatalf("decode secret: %v", err)
	}

	now := time.Unix(1700000000, 0)
	step := now.Unix() / totpPeriodSeconds
	code := computeTOTPCode(key, step)

	matchedStep, ok := VerifyTOTP(secret, code, now)
	if !ok || matchedStep != step {
		t.Fatalf("VerifyTOTP failed: ok=%v matchedStep=%d want=%d", ok, matchedStep, step)
	}

	// +30s clock skew is within +/-1 window
	if _, ok := VerifyTOTP(secret, code, now.Add(30*time.Second)); !ok {
		t.Fatal("expected +30s skew to be accepted")
	}
	// +90s is outside +/-1 window
	if _, ok := VerifyTOTP(secret, code, now.Add(90*time.Second)); ok {
		t.Fatal("expected +90s skew to be rejected")
	}
	// Invalid code rejected
	if _, ok := VerifyTOTP(secret, "abcdef", now); ok {
		t.Fatal("expected non-numeric code to be rejected")
	}
}
