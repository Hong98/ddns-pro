package web

import (
	"bytes"
	"encoding/json"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/Hong98/ddns-pro/config"
	"github.com/Hong98/ddns-pro/dns"
	"github.com/Hong98/ddns-pro/util"
)

func TestCheckAndSaveSelectiveDnsUpdateTrigger(t *testing.T) {
	t.Setenv(util.ConfigFilePathENV, filepath.Join(t.TempDir(), "ddns_pro_test.yaml"))

	initial := config.Config{
		User: config.User{
			Username: "admin",
			Password: "$2a$10$abcdefghijklmnopqrstuvABCDEFGHIJKLMNOPQRSTUVWXYZ01234",
		},
		NotAllowWanAccess: true,
		Lang:              "vi",
		Webhook: config.Webhook{
			WebhookURL: "https://hook.example.com/old",
		},
		DnsConf: []config.DnsConfig{
			{
				Name: "1 - Cloudflare",
				DNS: config.DNS{
					Name:   "cloudflare",
					Secret: "token-secret-123456",
				},
				TTL: "60",
				Ipv4: struct {
					Enable       bool
					GetType      string
					URL          string
					NetInterface string
					Cmd          string
					Domains      []string
				}{
					Enable:  true,
					GetType: "url",
					URL:     "https://1.1.1.1/cdn-cgi/trace",
					Domains: []string{"home.example.com"},
				},
				Ipv6: struct {
					Enable       bool
					GetType      string
					URL          string
					NetInterface string
					Cmd          string
					Ipv6Reg      string
					Domains      []string
				}{
					Enable:  false,
					GetType: "netInterface",
				},
			},
		},
	}
	if err := initial.SaveConfig(); err != nil {
		t.Fatalf("failed to seed config: %v", err)
	}

	origTrigger := triggerDnsUpdateAfterSave
	defer func() { triggerDnsUpdateAfterSave = origTrigger }()

	runTriggered := false
	triggerDnsUpdateAfterSave = func(oldDnsConf, newDnsConf []config.DnsConfig) {
		if dns.NeedsRunForSavedChanges(oldDnsConf, newDnsConf) {
			runTriggered = true
		}
	}

	buildPayload := func(mutate func(map[string]interface{})) []byte {
		c, _ := config.GetConfigCached()
		idHide, secretHide := getHideIDSecret(&c.DnsConf[0])
		payload := map[string]interface{}{
			"Username":           c.Username,
			"Password":           "",
			"Lang":               "vi",
			"NotAllowWanAccess":  c.NotAllowWanAccess,
			"WebhookURL":         c.WebhookURL,
			"WebhookRequestBody": c.WebhookRequestBody,
			"WebhookHeaders":     c.WebhookHeaders,
			"DnsConf": []dnsConf4JS{
				{
					Name:        c.DnsConf[0].Name,
					DnsName:     c.DnsConf[0].DNS.Name,
					DnsID:       idHide,
					DnsSecret:   secretHide,
					TTL:         c.DnsConf[0].TTL,
					Ipv4Enable:  c.DnsConf[0].Ipv4.Enable,
					Ipv4GetType: c.DnsConf[0].Ipv4.GetType,
					Ipv4Url:     c.DnsConf[0].Ipv4.URL,
					Ipv4Domains: "home.example.com",
					Ipv6Enable:  c.DnsConf[0].Ipv6.Enable,
					Ipv6GetType: c.DnsConf[0].Ipv6.GetType,
					Ipv6Domains: "",
				},
			},
		}
		if mutate != nil {
			mutate(payload)
		}
		b, _ := json.Marshal(payload)
		return b
	}

	t.Run("saving security and webhook settings does not trigger IP update", func(t *testing.T) {
		runTriggered = false
		body := buildPayload(func(p map[string]interface{}) {
			p["NotAllowWanAccess"] = false
			p["Username"] = "admin2"
			p["Password"] = "Str0ng!Pass#2026"
			p["WebhookURL"] = "https://hook.example.com/new"
			p["WebhookRequestBody"] = `{"ip":"#{ipv4Addr}"}`
			p["WebhookHeaders"] = "Authorization: Bearer xyz"
		})
		req := httptest.NewRequest("POST", "/save", bytes.NewReader(body))
		if res := checkAndSave(req); res != "ok" {
			t.Fatalf("checkAndSave failed: %s", res)
		}
		if runTriggered {
			t.Fatal("expected IP update NOT to be triggered when only security/webhook settings changed")
		}
	})

	t.Run("renaming config only does not trigger IP update", func(t *testing.T) {
		runTriggered = false
		body := buildPayload(func(p map[string]interface{}) {
			confs := p["DnsConf"].([]dnsConf4JS)
			confs[0].Name = "Office Router"
		})
		req := httptest.NewRequest("POST", "/save", bytes.NewReader(body))
		if res := checkAndSave(req); res != "ok" {
			t.Fatalf("checkAndSave failed: %s", res)
		}
		if runTriggered {
			t.Fatal("expected IP update NOT to be triggered when only config name changed")
		}
	})

	t.Run("changing domain triggers IP update", func(t *testing.T) {
		runTriggered = false
		body := buildPayload(func(p map[string]interface{}) {
			confs := p["DnsConf"].([]dnsConf4JS)
			confs[0].Ipv4Domains = "home.example.com\r\nnas.example.com"
		})
		req := httptest.NewRequest("POST", "/save", bytes.NewReader(body))
		if res := checkAndSave(req); res != "ok" {
			t.Fatalf("checkAndSave failed: %s", res)
		}
		if !runTriggered {
			t.Fatal("expected IP update to be triggered when domains changed")
		}
	})

	t.Run("adding a new provider config triggers IP update", func(t *testing.T) {
		runTriggered = false
		body := buildPayload(func(p map[string]interface{}) {
			confs := p["DnsConf"].([]dnsConf4JS)
			confs[0].Ipv4Domains = "home.example.com\r\nnas.example.com"
			confs = append(confs, dnsConf4JS{
				Name:        "",
				DnsName:     "alidns",
				DnsID:       "ak-id",
				DnsSecret:   "ak-secret",
				Ipv4Enable:  true,
				Ipv4GetType: "url",
				Ipv4Url:     "https://1.1.1.1/cdn-cgi/trace",
				Ipv4Domains: "sub.example.com",
				Ipv6GetType: "netInterface",
			})
			p["DnsConf"] = confs
		})
		req := httptest.NewRequest("POST", "/save", bytes.NewReader(body))
		if res := checkAndSave(req); res != "ok" {
			t.Fatalf("checkAndSave failed: %s", res)
		}
		if !runTriggered {
			t.Fatal("expected IP update to be triggered when adding a new provider config")
		}
	})
}
