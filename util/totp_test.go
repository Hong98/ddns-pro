package util

import (
	"encoding/base32"
	"strings"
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
	qrURI, err := GenerateTOTPQRCodeDataURI(uri)
	if err != nil || !strings.HasPrefix(qrURI, "data:image/png;base64,") {
		t.Fatalf("GenerateTOTPQRCodeDataURI failed: err=%v prefix=%q", err, qrURI)
	}
	recCode, err := GenerateRecoveryCode()
	if err != nil || len(recCode) != 8 {
		t.Fatalf("GenerateRecoveryCode failed: code=%q err=%v", recCode, err)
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

	// Backup codes generation + one-time consumption
	plainCodes, hashes, err := GenerateBackupCodes(8)
	if err != nil || len(plainCodes) != 8 || len(hashes) != 8 {
		t.Fatalf("GenerateBackupCodes failed: err=%v len=%d/%d", err, len(plainCodes), len(hashes))
	}
	rem, used := MatchAndConsumeBackupCode(hashes, strings.ToLower(plainCodes[2]))
	if !used || len(rem) != 7 {
		t.Fatalf("expected backup code match and consumption, used=%v rem=%d", used, len(rem))
	}
	if _, again := MatchAndConsumeBackupCode(rem, plainCodes[2]); again {
		t.Fatal("expected consumed backup code to be rejected on reuse")
	}
}

func TestEmailValidationMaskingAndSMTPSecurity(t *testing.T) {
	addr, ok := ValidateEmail("  Hong98@cui.vn ")
	if !ok || addr != "Hong98@cui.vn" {
		t.Fatalf("ValidateEmail valid failed: %q %v", addr, ok)
	}
	for _, bad := range []string{"", "not-an-email", "a@b", "user@domain.com\r\nBcc: evil@x.com", "Name <a@b.com>"} {
		if _, ok := ValidateEmail(bad); ok {
			t.Fatalf("expected invalid email %q to be rejected", bad)
		}
	}
	if got := MaskEmail("hong98@cui.vn"); got != "h***8@cui.vn" {
		t.Fatalf("MaskEmail = %q, want h***8@cui.vn", got)
	}
	if err := SendSMTPMail(SMTPSettings{Host: "169.254.169.254", Port: 587, From: "a@b.com"}, "c@d.com", "sub", "body"); err == nil {
		t.Fatal("expected blocked metadata SMTP host to fail")
	}
}
