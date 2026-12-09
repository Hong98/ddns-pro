package dns

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/Hong98/ddns-pro/config"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

// RoundTrip implements http.RoundTripper for Cloudflare request tests.
func (f roundTripFunc) RoundTrip(request *http.Request) (*http.Response, error) {
	return f(request)
}

func TestCloudflareModifyProxied(t *testing.T) {
	tests := []struct {
		name          string
		dnsProxied    string
		customParams  string
		recordIP      string
		ipAddr        string
		recordProxied bool
		wantRequest   bool
		wantProxied   bool
	}{
		{
			name:          "preserve proxy status without custom parameter",
			recordIP:      "192.0.2.1",
			ipAddr:        "192.0.2.1",
			recordProxied: true,
			wantRequest:   false,
		},
		{
			name:          "preserve proxy status when IP changes",
			recordIP:      "192.0.2.1",
			ipAddr:        "192.0.2.2",
			recordProxied: true,
			wantRequest:   true,
			wantProxied:   true,
		},
		{
			name:          "sync explicitly disabled proxy status without IP changes",
			customParams:  "proxied=false",
			recordIP:      "192.0.2.1",
			ipAddr:        "192.0.2.1",
			recordProxied: true,
			wantRequest:   true,
			wantProxied:   false,
		},
		{
			name:          "enable proxy globally from DNS config without IP changes",
			dnsProxied:    "true",
			recordIP:      "192.0.2.1",
			ipAddr:        "192.0.2.1",
			recordProxied: false,
			wantRequest:   true,
			wantProxied:   true,
		},
		{
			name:          "disable proxy globally from DNS config without IP changes",
			dnsProxied:    "false",
			recordIP:      "192.0.2.1",
			ipAddr:        "192.0.2.1",
			recordProxied: true,
			wantRequest:   true,
			wantProxied:   false,
		},
		{
			name:          "per-domain param overrides global proxied=true",
			dnsProxied:    "true",
			customParams:  "proxied=false",
			recordIP:      "192.0.2.1",
			ipAddr:        "192.0.2.1",
			recordProxied: true,
			wantRequest:   true,
			wantProxied:   false,
		},
		{
			name:          "per-domain param overrides global proxied=false",
			dnsProxied:    "false",
			customParams:  "proxied=true",
			recordIP:      "192.0.2.1",
			ipAddr:        "192.0.2.1",
			recordProxied: false,
			wantRequest:   true,
			wantProxied:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			requestCount := 0
			var updatedRecord CloudflareRecord
			client := &http.Client{
				Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
					requestCount++
					if err := json.NewDecoder(request.Body).Decode(&updatedRecord); err != nil {
						t.Fatalf("decode request body: %v", err)
					}
					return &http.Response{
						StatusCode: http.StatusOK,
						Body:       io.NopCloser(strings.NewReader(`{"success":true}`)),
						Header:     make(http.Header),
					}, nil
				}),
			}

			cf := Cloudflare{
				TTL:        1,
				DNS:        config.DNS{Proxied: tt.dnsProxied},
				httpClient: client,
			}
			domain := &config.Domain{
				DomainName:   "example.com",
				SubDomain:    "test",
				CustomParams: tt.customParams,
			}
			cf.modify(CloudflareRecordsResp{
				Result: []CloudflareRecord{{
					ID:      "record-id",
					Content: tt.recordIP,
					Proxied: tt.recordProxied,
				}},
			}, "zone-id", domain, tt.ipAddr)

			if got := requestCount > 0; got != tt.wantRequest {
				t.Fatalf("request sent = %v, want %v", got, tt.wantRequest)
			}
			if tt.wantRequest && updatedRecord.Proxied != tt.wantProxied {
				t.Errorf("updated proxied = %v, want %v", updatedRecord.Proxied, tt.wantProxied)
			}
		})
	}
}

func TestCloudflareCreateProxied(t *testing.T) {
	tests := []struct {
		name         string
		dnsProxied   string
		customParams string
		wantProxied  bool
	}{
		{
			name:        "default creates DNS-only record",
			wantProxied: false,
		},
		{
			name:        "global proxied=true creates proxied record",
			dnsProxied:  "true",
			wantProxied: true,
		},
		{
			name:         "per-domain param overrides global setting",
			dnsProxied:   "true",
			customParams: "proxied=false",
			wantProxied:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var createdRecord CloudflareRecord
			client := &http.Client{
				Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
					if err := json.NewDecoder(request.Body).Decode(&createdRecord); err != nil {
						t.Fatalf("decode request body: %v", err)
					}
					return &http.Response{
						StatusCode: http.StatusOK,
						Body:       io.NopCloser(strings.NewReader(`{"success":true}`)),
						Header:     make(http.Header),
					}, nil
				}),
			}

			cf := Cloudflare{
				TTL:        1,
				DNS:        config.DNS{Proxied: tt.dnsProxied},
				httpClient: client,
			}
			domain := &config.Domain{
				DomainName:   "example.com",
				SubDomain:    "test",
				CustomParams: tt.customParams,
			}
			cf.create("zone-id", domain, "A", "192.0.2.1")

			if createdRecord.Proxied != tt.wantProxied {
				t.Errorf("created proxied = %v, want %v", createdRecord.Proxied, tt.wantProxied)
			}
		})
	}
}

func TestCloudflareProxiedTTL(t *testing.T) {
	tests := []struct {
		name         string
		customParams string
		wantProxied  bool
		wantTTL      int
	}{
		{
			name:         "proxied subdomain forces Auto TTL (1)",
			customParams: "proxied=true",
			wantProxied:  true,
			wantTTL:      1,
		},
		{
			name:         "dns-only subdomain keeps configured TTL",
			customParams: "proxied=false",
			wantProxied:  false,
			wantTTL:      600,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var sentRecord CloudflareRecord
			client := &http.Client{
				Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
					if err := json.NewDecoder(request.Body).Decode(&sentRecord); err != nil {
						t.Fatalf("decode request body: %v", err)
					}
					return &http.Response{
						StatusCode: http.StatusOK,
						Body:       io.NopCloser(strings.NewReader(`{"success":true}`)),
						Header:     make(http.Header),
					}, nil
				}),
			}

			cf := Cloudflare{TTL: 600, httpClient: client}
			domain := &config.Domain{
				DomainName:   "example.com",
				SubDomain:    "sub",
				CustomParams: tt.customParams,
			}
			cf.modify(CloudflareRecordsResp{
				Result: []CloudflareRecord{{
					ID:      "record-id",
					Content: "192.0.2.1",
					Proxied: !tt.wantProxied,
				}},
			}, "zone-id", domain, "192.0.2.2")

			if sentRecord.Proxied != tt.wantProxied {
				t.Errorf("proxied = %v, want %v", sentRecord.Proxied, tt.wantProxied)
			}
			if sentRecord.TTL != tt.wantTTL {
				t.Errorf("ttl = %d, want %d", sentRecord.TTL, tt.wantTTL)
			}
		})
	}
}

func TestCloudflareDeleteDomainRecord(t *testing.T) {
	var deletedPaths []string
	client := &http.Client{
		Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
			switch {
			case request.Method == http.MethodGet && strings.HasPrefix(request.URL.Path, "/client/v4/zones") && !strings.Contains(request.URL.Path, "dns_records"):
				return &http.Response{
					StatusCode: http.StatusOK,
					Body:       io.NopCloser(strings.NewReader(`{"success":true,"result":[{"id":"zone-123","name":"example.com"}]}`)),
					Header:     make(http.Header),
				}, nil
			case request.Method == http.MethodGet && strings.Contains(request.URL.Path, "/dns_records"):
				return &http.Response{
					StatusCode: http.StatusOK,
					Body:       io.NopCloser(strings.NewReader(`{"success":true,"result":[{"id":"rec-456","name":"sub.example.com","type":"A","content":"192.0.2.1"}]}`)),
					Header:     make(http.Header),
				}, nil
			case request.Method == http.MethodDelete && strings.Contains(request.URL.Path, "/dns_records/rec-456"):
				deletedPaths = append(deletedPaths, request.URL.Path)
				return &http.Response{
					StatusCode: http.StatusOK,
					Body:       io.NopCloser(strings.NewReader(`{"success":true}`)),
					Header:     make(http.Header),
				}, nil
			default:
				t.Fatalf("unexpected request: %s %s", request.Method, request.URL.String())
				return nil, nil
			}
		}),
	}

	cf := Cloudflare{
		DNS:        config.DNS{Name: "cloudflare", Secret: "cf-token"},
		httpClient: client,
	}
	cf.deleteDomainRecord(&config.Domain{DomainName: "example.com", SubDomain: "sub"}, "A")

	if len(deletedPaths) != 1 || deletedPaths[0] != "/client/v4/zones/zone-123/dns_records/rec-456" {
		t.Fatalf("expected DELETE for rec-456, got %v", deletedPaths)
	}
}
