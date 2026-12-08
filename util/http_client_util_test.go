package util

import (
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestNewHTTPDialerInheritsCustomDNSResolver(t *testing.T) {
	originalResolver := dialer.Resolver
	t.Cleanup(func() {
		dialer.Resolver = originalResolver
	})

	customResolver := &net.Resolver{PreferGo: true}
	dialer.Resolver = customResolver

	boundDialer := newHTTPDialer(&net.TCPAddr{IP: net.ParseIP("192.0.2.1")})
	if boundDialer.Resolver != customResolver {
		t.Fatal("bound HTTP dialer did not inherit the custom DNS resolver")
	}
}

func TestSafeDialControlAndMetadataBlocking(t *testing.T) {
	blockedAddrs := []string{
		"169.254.169.254:80",
		"100.100.100.200:80",
		"[::ffff:169.254.169.254]:80",
		"[fd00:ec2::254]:80",
		"[fe80::1%eth0]:80",
	}
	for _, addr := range blockedAddrs {
		if err := SafeDialControl("tcp", addr, nil); err == nil {
			t.Fatalf("expected SafeDialControl to block %q", addr)
		}
	}

	allowedAddrs := []string{
		"127.0.0.1:9876",
		"1.1.1.1:443",
		"[2606:4700:4700::1111]:443",
	}
	for _, addr := range allowedAddrs {
		if err := SafeDialControl("tcp", addr, nil); err != nil {
			t.Fatalf("expected SafeDialControl to allow %q, got %v", addr, err)
		}
	}

	if _, ok := ValidateOutboundURL("dns://1.1.1.1/whoami.cloudflare", false); ok {
		t.Fatal("expected dns:// to be rejected when allowDNS=false")
	}
	if _, ok := ValidateOutboundURL("http://100.100.100.200/latest/meta-data", false); ok {
		t.Fatal("expected Alibaba metadata IP to be rejected")
	}

	bypassAttempts := []string{
		"http://metadata.google.internal./computeMetadata/v1/",
		"http://2852039166/latest/meta-data",
		"http://0xa9fea9fe/latest/meta-data",
		"http://0251.0376.0251.0376/latest/meta-data",
	}
	for _, attempt := range bypassAttempts {
		if _, ok := ValidateOutboundURL(attempt, false); ok {
			t.Fatalf("expected metadata bypass attempt %q to be rejected", attempt)
		}
	}

	httpsReq := httptest.NewRequest(http.MethodGet, "https://example.com/start", nil)
	httpTarget := httptest.NewRequest(http.MethodGet, "http://example.com/downgrade", nil)
	if err := SafeCheckRedirect(httpTarget, []*http.Request{httpsReq}); err == nil {
		t.Fatal("expected HTTPS -> HTTP downgrade redirect to be rejected")
	}
}

func TestSanitizeURLAndErrorRedactsSecrets(t *testing.T) {
	raw := "https://dynamicdns.park-your-domain.com/update?host=@&domain=example.com&password=SuperSecret123&Signature=abc%2Bxyz"
	sanitized := SanitizeURLForLog(raw)
	if strings.Contains(sanitized, "SuperSecret123") || strings.Contains(sanitized, "abc%2Bxyz") {
		t.Fatalf("expected secrets to be redacted, got %q", sanitized)
	}
	if !strings.Contains(sanitized, "domain=example.com") {
		t.Fatalf("expected non-sensitive params to remain, got %q", sanitized)
	}

	tg := "https://api.telegram.org/bot123456:AAFakeSecretToken/sendMessage"
	if got := SanitizeURLForLog(tg); strings.Contains(got, "AAFakeSecretToken") {
		t.Fatalf("expected telegram bot token to be redacted, got %q", got)
	}

	uErr := &url.Error{Op: "Get", URL: raw, Err: errors.New("dial tcp: timeout")}
	sErr := SanitizeError(uErr)
	if strings.Contains(sErr.Error(), "SuperSecret123") {
		t.Fatalf("expected SanitizeError to redact password, got %q", sErr.Error())
	}
}
