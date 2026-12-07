package util

import (
	"net"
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
}
