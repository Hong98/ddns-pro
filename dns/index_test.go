package dns

import (
	"reflect"
	"testing"

	"github.com/Hong98/ddns-pro/config"
	"github.com/Hong98/ddns-pro/util"
)

func sampleDnsConfig(name, provider string, v4Domains []string) config.DnsConfig {
	var dc config.DnsConfig
	dc.Name = name
	dc.DNS.Name = provider
	dc.DNS.ID = "id-123"
	dc.DNS.Secret = "secret-123"
	dc.TTL = "60"
	dc.Ipv4.Enable = true
	dc.Ipv4.GetType = "url"
	dc.Ipv4.URL = "https://1.1.1.1/cdn-cgi/trace"
	dc.Ipv4.Domains = v4Domains
	dc.Ipv6.Enable = false
	dc.Ipv6.GetType = "netInterface"
	return dc
}

func TestDnsConfigUpdateEqual(t *testing.T) {
	base := sampleDnsConfig("1 - Cloudflare", "cloudflare", []string{"a.example.com"})

	t.Run("ignores UI display name and whitespace-only domains", func(t *testing.T) {
		renamed := sampleDnsConfig("Home Server", "cloudflare", []string{" a.example.com ", ""})
		if !DnsConfigUpdateEqual(base, renamed) {
			t.Fatal("expected configs differing only in display Name or whitespace to be equal")
		}
	})

	t.Run("ignores disabled IPv6 subfields", func(t *testing.T) {
		withDiffDisabledV6 := base
		withDiffDisabledV6.Ipv6.NetInterface = "eth0"
		withDiffDisabledV6.Ipv6.URL = "https://api64.ipify.org"
		if !DnsConfigUpdateEqual(base, withDiffDisabledV6) {
			t.Fatal("expected disabled IPv6 metadata differences to be ignored")
		}
	})

	t.Run("detects provider, domain, and IP setting changes", func(t *testing.T) {
		diffProvider := base
		diffProvider.DNS.Name = "alidns"
		if DnsConfigUpdateEqual(base, diffProvider) {
			t.Fatal("expected provider change to be detected")
		}

		diffDomain := base
		diffDomain.Ipv4.Domains = []string{"a.example.com", "b.example.com"}
		if DnsConfigUpdateEqual(base, diffDomain) {
			t.Fatal("expected domain addition to be detected")
		}

		diffURL := base
		diffURL.Ipv4.URL = "https://api.ipify.org"
		if DnsConfigUpdateEqual(base, diffURL) {
			t.Fatal("expected IP lookup URL change to be detected")
		}
	})
}

func TestDiffDnsConfigsAndApplyCacheAlignment(t *testing.T) {
	cfgA := sampleDnsConfig("A", "cloudflare", []string{"a.example.com"})
	cfgB := sampleDnsConfig("B", "alidns", []string{"b.example.com"})
	cfgC := sampleDnsConfig("C", "porkbun", []string{"c.example.com"})

	t.Run("no DNS change requires no run", func(t *testing.T) {
		cfgARenamed := cfgA
		cfgARenamed.Name = "Renamed A"
		if NeedsRunForSavedChanges([]config.DnsConfig{cfgA, cfgB}, []config.DnsConfig{cfgARenamed, cfgB}) {
			t.Fatal("expected NeedsRunForSavedChanges to be false when only display Name changed")
		}
	})

	t.Run("adding provider only marks new config index", func(t *testing.T) {
		matchedOld, changed := DiffDnsConfigs([]config.DnsConfig{cfgA, cfgB}, []config.DnsConfig{cfgA, cfgB, cfgC})
		if !reflect.DeepEqual(matchedOld, []int{0, 1, -1}) {
			t.Fatalf("matchedOld = %v, want [0 1 -1]", matchedOld)
		}
		if !reflect.DeepEqual(changed, []int{2}) {
			t.Fatalf("changed = %v, want [2]", changed)
		}
	})

	t.Run("deleting earlier config shifts Ipcache without marking remaining config changed", func(t *testing.T) {
		origCache := Ipcache
		defer func() { Ipcache = origCache }()

		Ipcache = [][2]util.IpCache{
			{{Addr: "1.1.1.1", Times: 3}, {}},
			{{Addr: "2.2.2.2", Times: 4}, {}},
		}

		oldConfs := []config.DnsConfig{cfgA, cfgB}
		newConfs := []config.DnsConfig{cfgB}
		if !NeedsRunForSavedChanges(oldConfs, newConfs) {
			t.Fatal("expected length change to trigger cache alignment")
		}

		ApplySavedConfig(oldConfs, newConfs)
		if len(Ipcache) != 1 || Ipcache[0][0].Addr != "2.2.2.2" || Ipcache[0][0].Times != 4 {
			t.Fatalf("expected shifted cache for cfgB to be preserved, got %+v", Ipcache)
		}
	})
}
