package config

import (
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Hong98/ddns-pro/util"
	"golang.org/x/net/dns/dnsmessage"
)

func TestFetchIPFromURLsFallback(t *testing.T) {
	badSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "<html>challenge</html>")
	}))
	defer badSrv.Close()

	goodV4Srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "203.0.113.42\n")
	}))
	defer goodV4Srv.Close()

	ip, usedURL := fetchIPFromURLs("tcp", "", " , "+badSrv.URL+" , "+goodV4Srv.URL, "IPv4", Ipv4Reg.FindString)
	if ip != "203.0.113.42" || usedURL != goodV4Srv.URL {
		t.Fatalf("got (%q, %q), want (%q, %q)", ip, usedURL, "203.0.113.42", goodV4Srv.URL)
	}

	goodV6Srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "2001:db8::10\n")
	}))
	defer goodV6Srv.Close()

	ip6, usedV6URL := fetchIPFromURLs("tcp", "", badSrv.URL+","+goodV6Srv.URL, "IPv6", findIPv6InText)
	if ip6 != "2001:db8::10" || usedV6URL != goodV6Srv.URL {
		t.Fatalf("got (%q, %q), want (%q, %q)", ip6, usedV6URL, "2001:db8::10", goodV6Srv.URL)
	}
}

func TestFetchIPFromCloudflareTrace(t *testing.T) {
	traceV4Srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Simulate 1.1.1.1/cdn-cgi/trace where h=1.1.1.1 precedes the real client ip= line.
		fmt.Fprint(w, "fl=123f45\nh=1.1.1.1\nip=198.51.100.77\nts=1796629260.000\n")
	}))
	defer traceV4Srv.Close()

	ip, usedURL := fetchIPFromURLs("tcp", "", traceV4Srv.URL, "IPv4", Ipv4Reg.FindString)
	if ip != "198.51.100.77" || usedURL != traceV4Srv.URL {
		t.Fatalf("trace v4 got (%q, %q), want (%q, %q)", ip, usedURL, "198.51.100.77", traceV4Srv.URL)
	}

	traceV6Srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "fl=123f45\nh=cloudflare.com\nip=2001:db8:cafe::88\n")
	}))
	defer traceV6Srv.Close()

	ip6, _ := fetchIPFromURLs("tcp", "", traceV6Srv.URL, "IPv6", findIPv6InText)
	if ip6 != "2001:db8:cafe::88" {
		t.Fatalf("trace v6 got %q, want %q", ip6, "2001:db8:cafe::88")
	}
}

func TestFetchIPFromDNS(t *testing.T) {
	pc, err := net.ListenPacket("udp4", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen udp: %v", err)
	}
	defer pc.Close()

	done := make(chan struct{})
	go func() {
		defer close(done)
		buf := make([]byte, 512)
		n, addr, readErr := pc.ReadFrom(buf)
		if readErr != nil {
			return
		}
		var req dnsmessage.Message
		if unpackErr := req.Unpack(buf[:n]); unpackErr != nil || len(req.Questions) == 0 {
			return
		}
		resp := dnsmessage.Message{
			Header: dnsmessage.Header{
				ID:       req.ID,
				Response: true,
			},
			Questions: req.Questions,
			Answers: []dnsmessage.Resource{
				{
					Header: dnsmessage.ResourceHeader{
						Name:  req.Questions[0].Name,
						Type:  dnsmessage.TypeA,
						Class: dnsmessage.ClassINET,
						TTL:   60,
					},
					Body: &dnsmessage.AResource{A: [4]byte{198, 51, 100, 99}},
				},
			},
		}
		packed, packErr := resp.Pack()
		if packErr != nil {
			return
		}
		_, _ = pc.WriteTo(packed, addr)
	}()

	dnsURL := "dns://" + pc.LocalAddr().String() + "/myip.opendns.com"
	ip, usedURL := fetchIPFromURLs("tcp4", "", dnsURL, "IPv4", Ipv4Reg.FindString)
	<-done

	if ip != "198.51.100.99" || usedURL != dnsURL {
		t.Fatalf("dns lookup got (%q, %q), want (%q, %q)", ip, usedURL, "198.51.100.99", dnsURL)
	}
}

func TestValidatePublicIPFetchURLBlocksUnsafeAndMetadataTargets(t *testing.T) {
	blocked := []string{
		"http://169.254.169.254/latest/meta-data/",
		"http://metadata.google.internal/computeMetadata/v1/",
		"http://[fe80::1]/",
		"file:///etc/passwd",
		"javascript:alert(1)",
	}
	for _, raw := range blocked {
		if _, ok := util.ValidateOutboundURL(raw, true); ok {
			t.Fatalf("expected %q to be blocked", raw)
		}
	}

	allowed := []string{
		"https://1.1.1.1/cdn-cgi/trace",
		"dns://1.1.1.1/whoami.cloudflare",
	}
	for _, raw := range allowed {
		if _, ok := util.ValidateOutboundURL(raw, true); !ok {
			t.Fatalf("expected %q to be allowed", raw)
		}
	}
}

func TestProbePublicIPURLsAndHealthSnapshot(t *testing.T) {
	okSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "198.51.100.55\n")
	}))
	defer okSrv.Close()

	badSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
		fmt.Fprint(w, "upstream error")
	}))
	defer badSrv.Close()

	blockedURL := "http://169.254.169.254/latest/meta-data/"
	results := ProbePublicIPURLs("ipv4", "", []string{okSrv.URL, badSrv.URL, blockedURL, okSrv.URL})

	if len(results) != 3 {
		t.Fatalf("expected 3 deduplicated results, got %d", len(results))
	}
	if !results[okSrv.URL].OK || results[okSrv.URL].IP != "198.51.100.55" {
		t.Fatalf("expected okSrv healthy with 198.51.100.55, got %+v", results[okSrv.URL])
	}
	if results[badSrv.URL].OK || results[badSrv.URL].Error == "" {
		t.Fatalf("expected badSrv unhealthy with error, got %+v", results[badSrv.URL])
	}
	if results[blockedURL].OK || results[blockedURL].Error == "" {
		t.Fatalf("expected blockedURL unhealthy, got %+v", results[blockedURL])
	}

	snapshot := GetAPIHealthSnapshot()
	if !snapshot["ipv4"][okSrv.URL].OK {
		t.Fatalf("expected snapshot to retain okSrv healthy state, got %+v", snapshot["ipv4"][okSrv.URL])
	}
	if snapshot["ipv4"][badSrv.URL].OK {
		t.Fatalf("expected snapshot to retain badSrv unhealthy state, got %+v", snapshot["ipv4"][badSrv.URL])
	}
}
