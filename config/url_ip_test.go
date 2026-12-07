package config

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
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
