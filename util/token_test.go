package util

import "testing"

func TestGenerateTokenCryptographicUniqueness(t *testing.T) {
	seen := make(map[string]struct{}, 100)
	for i := 0; i < 100; i++ {
		tok := GenerateToken("admin")
		if len(tok) < 40 {
			t.Fatalf("expected >=40 char cryptographic token, got len=%d (%q)", len(tok), tok)
		}
		if _, exists := seen[tok]; exists {
			t.Fatalf("duplicate token generated: %q", tok)
		}
		seen[tok] = struct{}{}
	}
}
