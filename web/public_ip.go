package web

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"

	"github.com/Hong98/ddns-pro/config"
	"github.com/Hong98/ddns-pro/dns"
	"github.com/Hong98/ddns-pro/util"
)

// PublicIP returns the latest observed public IPv4/IPv6 addresses for each DNS config.
func PublicIP(w http.ResponseWriter, r *http.Request) {
	statuses := dns.GetPublicIPStatuses()
	returnOK(w, "ok", map[string]interface{}{
		"configs":    statuses,
		"apiHealth":  config.GetAPIHealthSnapshot(),
		"syncStatus": dns.GetSyncStatus(),
	})
}

// RefreshPublicIP refreshes public IPv4/IPv6 addresses for the requested config index.
func RefreshPublicIP(w http.ResponseWriter, r *http.Request) {
	var data struct {
		Index int `json:"Index"`
	}
	if err := json.NewDecoder(r.Body).Decode(&data); err != nil {
		returnError(w, util.LogStr("数据解析失败, 请刷新页面重试"))
		return
	}

	refreshed, err := dns.RefreshPublicIPStatus(data.Index)
	if err != nil {
		returnError(w, util.LogStr("未能获取IPv4地址, 将不会更新"))
		return
	}
	returnOK(w, "ok", map[string]interface{}{
		"refreshed":  refreshed,
		"configs":    dns.GetPublicIPStatuses(),
		"apiHealth":  config.GetAPIHealthSnapshot(),
		"syncStatus": dns.GetSyncStatus(),
	})
}

// CheckIPApis probes a bounded list of IP-check API URLs concurrently and returns live status per URL.
func CheckIPApis(w http.ResponseWriter, r *http.Request) {
	var data struct {
		IPVersion     string   `json:"ipVersion"`
		HttpInterface string   `json:"httpInterface"`
		URLs          []string `json:"urls"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<16)).Decode(&data); err != nil {
		returnError(w, util.LogStr("数据解析失败, 请刷新页面重试"))
		return
	}

	ver := strings.ToLower(strings.TrimSpace(data.IPVersion))
	if ver != "ipv4" && ver != "ipv6" {
		ver = "ipv4"
	}

	urls := data.URLs
	if len(urls) > 40 {
		urls = urls[:40]
	}

	results := config.ProbePublicIPURLs(ver, strings.TrimSpace(data.HttpInterface), urls)
	returnOK(w, "ok", map[string]interface{}{
		"ipVersion": ver,
		"results":   results,
		"apiHealth": config.GetAPIHealthSnapshot(),
	})
}
