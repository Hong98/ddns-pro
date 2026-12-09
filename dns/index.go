package dns

import (
	"errors"
	"reflect"
	"strings"
	"sync"
	"time"

	"github.com/Hong98/ddns-pro/config"
	"github.com/Hong98/ddns-pro/util"
)

// DNS interface
type DNS interface {
	Init(dnsConf *config.DnsConfig, ipv4cache *util.IpCache, ipv6cache *util.IpCache)
	// 添加或更新IPv4/IPv6记录
	AddUpdateDomainRecords() (domains config.Domains)
}

var (
	Addresses = []string{
		alidnsEndpoint,
		aliesaEndpoint,
		baiduEndpoint,
		zonesAPI,
		recordListAPI,
		huaweicloudEndpoint,
		nameCheapEndpoint,
		nameSiloListRecordEndpoint,
		porkbunEndpoint,
		tencentCloudEndPoint,
		dynadotEndpoint,
		dynv6Endpoint,
		gcoreAPIEndpoint,
		edgeoneEndPoint,
		rainyunEndpoint,
		CloudnsEndpoint,
		desecEndpoint,
	}

	Ipcache          = [][2]util.IpCache{}
	runMu            sync.Mutex
	ipStatusMu       sync.RWMutex
	publicIPStatuses = []PublicIPStatus{}
)

// PublicIPStatus stores the latest observed public IPv4/IPv6 addresses for a DNS config slot.
type PublicIPStatus struct {
	Index      int    `json:"index"`
	Name       string `json:"name"`
	IPv4       string `json:"ipv4"`
	IPv6       string `json:"ipv6"`
	IPv4Enable bool   `json:"ipv4Enable"`
	IPv6Enable bool   `json:"ipv6Enable"`
	UpdatedAt  int64  `json:"updatedAt"`
}

func recordPublicIPStatus(idx int, dc config.DnsConfig, v4, v6 string) PublicIPStatus {
	ipStatusMu.Lock()
	defer ipStatusMu.Unlock()
	for len(publicIPStatuses) <= idx {
		publicIPStatuses = append(publicIPStatuses, PublicIPStatus{Index: len(publicIPStatuses)})
	}
	cur := publicIPStatuses[idx]
	cur.Index = idx
	cur.Name = dc.Name
	cur.IPv4Enable = dc.Ipv4.Enable
	cur.IPv6Enable = dc.Ipv6.Enable
	if !dc.Ipv4.Enable {
		cur.IPv4 = ""
	} else if v4 != "" {
		cur.IPv4 = v4
	}
	if !dc.Ipv6.Enable {
		cur.IPv6 = ""
	} else if v6 != "" {
		cur.IPv6 = v6
	}
	if v4 != "" || v6 != "" {
		cur.UpdatedAt = time.Now().Unix()
	}
	publicIPStatuses[idx] = cur
	return cur
}

// GetPublicIPStatuses returns a thread-safe snapshot of latest public IPv4/IPv6 addresses per config.
func GetPublicIPStatuses() []PublicIPStatus {
	conf, err := config.GetConfigCached()
	ipStatusMu.RLock()
	defer ipStatusMu.RUnlock()

	if err != nil {
		out := make([]PublicIPStatus, len(publicIPStatuses))
		copy(out, publicIPStatuses)
		return out
	}

	out := make([]PublicIPStatus, len(conf.DnsConf))
	for i, dc := range conf.DnsConf {
		item := PublicIPStatus{
			Index:      i,
			Name:       dc.Name,
			IPv4Enable: dc.Ipv4.Enable,
			IPv6Enable: dc.Ipv6.Enable,
		}
		if i < len(publicIPStatuses) {
			if dc.Ipv4.Enable {
				item.IPv4 = publicIPStatuses[i].IPv4
			}
			if dc.Ipv6.Enable {
				item.IPv6 = publicIPStatuses[i].IPv6
			}
			item.UpdatedAt = publicIPStatuses[i].UpdatedAt
		}
		out[i] = item
	}
	return out
}

// RefreshPublicIPStatus immediately fetches fresh public IPv4/IPv6 addresses for config idx.
func RefreshPublicIPStatus(idx int) (PublicIPStatus, error) {
	conf, err := config.GetConfigCached()
	if err != nil {
		return PublicIPStatus{}, err
	}
	if len(conf.DnsConf) == 0 {
		return PublicIPStatus{}, errors.New("no DNS configuration found")
	}
	if idx < 0 || idx >= len(conf.DnsConf) {
		idx = 0
	}
	dc := conf.DnsConf[idx]
	var v4, v6 string
	if dc.Ipv4.Enable {
		v4 = dc.GetIpv4Addr()
	}
	if dc.Ipv6.Enable {
		v6 = dc.GetIpv6Addr()
	}
	return recordPublicIPStatus(idx, dc, v4, v6), nil
}

// RunTimer 定时运行
func RunTimer(delay time.Duration) {
	for {
		RunOnce()
		time.Sleep(delay)
	}
}

// RunOnce RunOnce
func RunOnce() {
	runMu.Lock()
	defer runMu.Unlock()

	conf, err := config.GetConfigCached()
	if err != nil {
		return
	}
	if util.ForceCompareGlobal || len(Ipcache) != len(conf.DnsConf) {
		Ipcache = make([][2]util.IpCache, len(conf.DnsConf))
	}

	for i, dc := range conf.DnsConf {
		runSingleConfig(i, dc, &conf)
	}

	util.ForceCompareGlobal = false
}

// DnsConfigUpdateEqual reports whether two DNS configurations are identical with respect
// to IP lookup and DNS record updates (ignoring UI display Name and empty domain whitespace).
func DnsConfigUpdateEqual(a, b config.DnsConfig) bool {
	a.Name = ""
	b.Name = ""

	if !a.Ipv4.Enable && !b.Ipv4.Enable {
		a.Ipv4 = struct {
			Enable       bool
			GetType      string
			URL          string
			NetInterface string
			Cmd          string
			Domains      []string
		}{}
		b.Ipv4 = a.Ipv4
	} else {
		a.Ipv4.Domains = normalizeDomainsForCompare(a.Ipv4.Domains)
		b.Ipv4.Domains = normalizeDomainsForCompare(b.Ipv4.Domains)
	}

	if !a.Ipv6.Enable && !b.Ipv6.Enable {
		a.Ipv6 = struct {
			Enable       bool
			GetType      string
			URL          string
			NetInterface string
			Cmd          string
			Ipv6Reg      string
			Domains      []string
		}{}
		b.Ipv6 = a.Ipv6
	} else {
		a.Ipv6.Domains = normalizeDomainsForCompare(a.Ipv6.Domains)
		b.Ipv6.Domains = normalizeDomainsForCompare(b.Ipv6.Domains)
	}

	return reflect.DeepEqual(a, b)
}

func normalizeDomainsForCompare(domains []string) []string {
	var normalized []string
	for _, d := range domains {
		trimmed := strings.TrimSpace(d)
		if trimmed != "" {
			normalized = append(normalized, trimmed)
		}
	}
	return normalized
}

func hasActiveDomains(dc config.DnsConfig) bool {
	return (dc.Ipv4.Enable && len(normalizeDomainsForCompare(dc.Ipv4.Domains)) > 0) ||
		(dc.Ipv6.Enable && len(normalizeDomainsForCompare(dc.Ipv6.Domains)) > 0)
}

// DiffDnsConfigs matches unchanged configurations from oldConfs to newConfs and returns
// the matched old index per new config (-1 if new or changed) plus the list of changed/added indices.
func DiffDnsConfigs(oldConfs, newConfs []config.DnsConfig) (matchedOld []int, changedIndices []int) {
	matchedOld = make([]int, len(newConfs))
	usedOld := make([]bool, len(oldConfs))
	for i := range matchedOld {
		matchedOld[i] = -1
	}

	// Pass 1: preserve same-index matches first
	minLen := len(oldConfs)
	if len(newConfs) < minLen {
		minLen = len(newConfs)
	}
	for i := 0; i < minLen; i++ {
		if DnsConfigUpdateEqual(oldConfs[i], newConfs[i]) {
			matchedOld[i] = i
			usedOld[i] = true
		}
	}

	// Pass 2: match shifted configs (e.g. after deleting an earlier config)
	for i := range newConfs {
		if matchedOld[i] != -1 {
			continue
		}
		for j := range oldConfs {
			if !usedOld[j] && DnsConfigUpdateEqual(oldConfs[j], newConfs[i]) {
				matchedOld[i] = j
				usedOld[j] = true
				break
			}
		}
	}

	for i, oldIdx := range matchedOld {
		if oldIdx == -1 {
			changedIndices = append(changedIndices, i)
		}
	}
	return matchedOld, changedIndices
}

// NeedsRunForSavedChanges reports whether saving newConfs over oldConfs requires
// updating Ipcache alignment or executing DNS updates for changed/added configs.
func NeedsRunForSavedChanges(oldConfs, newConfs []config.DnsConfig) bool {
	matchedOld, changedIndices := DiffDnsConfigs(oldConfs, newConfs)
	if len(changedIndices) > 0 || len(oldConfs) != len(newConfs) {
		return true
	}
	for i, oldIdx := range matchedOld {
		if oldIdx != i {
			return true
		}
	}
	return false
}

type cloudflareDeleteTarget struct {
	Config     config.DnsConfig
	Domain     *config.Domain
	RecordType string
}

type cloudflareRecordKey struct {
	Secret     string
	RecordType string
	DomainName string
}

func findRemovedCloudflareRecords(oldConfs, newConfs []config.DnsConfig) []cloudflareDeleteTarget {
	present := make(map[cloudflareRecordKey]bool)
	for _, dc := range newConfs {
		if dc.DNS.Name != "cloudflare" || dc.DNS.Secret == "" {
			continue
		}
		for _, dom := range config.ParseDomains(dc.Ipv4.Domains) {
			present[cloudflareRecordKey{Secret: dc.DNS.Secret, RecordType: "A", DomainName: dom.ToASCII()}] = true
		}
		for _, dom := range config.ParseDomains(dc.Ipv6.Domains) {
			present[cloudflareRecordKey{Secret: dc.DNS.Secret, RecordType: "AAAA", DomainName: dom.ToASCII()}] = true
		}
	}

	seen := make(map[cloudflareRecordKey]bool)
	var removed []cloudflareDeleteTarget
	for _, dc := range oldConfs {
		if dc.DNS.Name != "cloudflare" || dc.DNS.Secret == "" {
			continue
		}
		if dc.Ipv4.Enable {
			for _, dom := range config.ParseDomains(dc.Ipv4.Domains) {
				key := cloudflareRecordKey{Secret: dc.DNS.Secret, RecordType: "A", DomainName: dom.ToASCII()}
				if !present[key] && !seen[key] {
					seen[key] = true
					removed = append(removed, cloudflareDeleteTarget{Config: dc, Domain: dom, RecordType: "A"})
				}
			}
		}
		if dc.Ipv6.Enable {
			for _, dom := range config.ParseDomains(dc.Ipv6.Domains) {
				key := cloudflareRecordKey{Secret: dc.DNS.Secret, RecordType: "AAAA", DomainName: dom.ToASCII()}
				if !present[key] && !seen[key] {
					seen[key] = true
					removed = append(removed, cloudflareDeleteTarget{Config: dc, Domain: dom, RecordType: "AAAA"})
				}
			}
		}
	}
	return removed
}

var deleteCloudflareRecord = func(target cloudflareDeleteTarget) {
	cf := &Cloudflare{
		DNS:        target.Config.DNS,
		httpClient: target.Config.GetHTTPClient(),
	}
	cf.deleteDomainRecord(target.Domain, target.RecordType)
}

// ApplySavedConfig realigns Ipcache for unchanged configs, deletes removed Cloudflare DNS records,
// and runs DNS updates only for newly added or IP/provider-modified configs that have active domains.
func ApplySavedConfig(oldConfs, newConfs []config.DnsConfig) {
	runMu.Lock()
	defer runMu.Unlock()

	removedTargets := findRemovedCloudflareRecords(oldConfs, newConfs)
	for _, target := range removedTargets {
		deleteCloudflareRecord(target)
	}

	matchedOld, changedIndices := DiffDnsConfigs(oldConfs, newConfs)
	nextCache := make([][2]util.IpCache, len(newConfs))
	for i, oldIdx := range matchedOld {
		if oldIdx >= 0 && oldIdx < len(Ipcache) {
			nextCache[i] = Ipcache[oldIdx]
		}
	}
	Ipcache = nextCache

	ipStatusMu.Lock()
	nextStatuses := make([]PublicIPStatus, len(newConfs))
	for i, oldIdx := range matchedOld {
		if oldIdx >= 0 && oldIdx < len(publicIPStatuses) {
			nextStatuses[i] = publicIPStatuses[oldIdx]
		}
		nextStatuses[i].Index = i
		nextStatuses[i].Name = newConfs[i].Name
		nextStatuses[i].IPv4Enable = newConfs[i].Ipv4.Enable
		nextStatuses[i].IPv6Enable = newConfs[i].Ipv6.Enable
		if !newConfs[i].Ipv4.Enable {
			nextStatuses[i].IPv4 = ""
		}
		if !newConfs[i].Ipv6.Enable {
			nextStatuses[i].IPv6 = ""
		}
	}
	publicIPStatuses = nextStatuses
	ipStatusMu.Unlock()

	if len(changedIndices) == 0 {
		return
	}

	conf, err := config.GetConfigCached()
	if err != nil {
		return
	}

	for _, idx := range changedIndices {
		if idx < 0 || idx >= len(conf.DnsConf) {
			continue
		}
		dc := conf.DnsConf[idx]
		if !hasActiveDomains(dc) {
			continue
		}
		runSingleConfig(idx, dc, &conf)
	}
}

func runSingleConfig(i int, dc config.DnsConfig, conf *config.Config) {
	var dnsSelected DNS
	switch dc.DNS.Name {
	case "alidns":
		dnsSelected = &Alidns{}
	case "aliesa":
		dnsSelected = &Aliesa{}
	case "tencentcloud":
		dnsSelected = &TencentCloud{}
	case "trafficroute":
		dnsSelected = &TrafficRoute{}
	case "dnspod":
		dnsSelected = &Dnspod{}
	case "dnsla":
		dnsSelected = &Dnsla{}
	case "cloudflare":
		dnsSelected = &Cloudflare{}
	case "huaweicloud":
		dnsSelected = &Huaweicloud{}
	case "callback":
		dnsSelected = &Callback{}
	case "baiducloud":
		dnsSelected = &BaiduCloud{}
	case "porkbun":
		dnsSelected = &Porkbun{}
	case "godaddy":
		dnsSelected = &GoDaddyDNS{}
	case "namecheap":
		dnsSelected = &NameCheap{}
	case "namesilo":
		dnsSelected = &NameSilo{}
	case "vercel":
		dnsSelected = &Vercel{}
	case "dynadot":
		dnsSelected = &Dynadot{}
	case "dynv6":
		dnsSelected = &Dynv6{}
	case "spaceship":
		dnsSelected = &Spaceship{}
	case "nowcn":
		dnsSelected = &Nowcn{}
	case "eranet":
		dnsSelected = &Eranet{}
	case "tnethk":
		dnsSelected = &Tnethk{}
	case "gcore":
		dnsSelected = &Gcore{}
	case "edgeone":
		dnsSelected = &EdgeOne{}
	case "nsone":
		dnsSelected = &NSOne{}
	case "name_com":
		dnsSelected = &NameCom{}
	case "rainyun":
		dnsSelected = &Rainyun{}
	case "hipmdnsmgr":
		dnsSelected = &HiPMDnsMgr{}
	case "cloudns":
		dnsSelected = &ClouDNS{}
	case "desec":
		dnsSelected = &DeSEC{}
	default:
		dnsSelected = &Alidns{}
	}
	dnsSelected.Init(&dc, &Ipcache[i][0], &Ipcache[i][1])
	domains := dnsSelected.AddUpdateDomainRecords()
	recordPublicIPStatus(i, dc, domains.Ipv4Addr, domains.Ipv6Addr)
	// webhook
	v4Status, v6Status := config.ExecWebhook(&domains, conf)
	// 重置单个cache
	if v4Status == config.UpdatedFailed {
		Ipcache[i][0] = util.IpCache{}
	}
	if v6Status == config.UpdatedFailed {
		Ipcache[i][1] = util.IpCache{}
	}
}
