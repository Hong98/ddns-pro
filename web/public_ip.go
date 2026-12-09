package web

import (
	"encoding/json"
	"net/http"

	"github.com/Hong98/ddns-pro/dns"
	"github.com/Hong98/ddns-pro/util"
)

// PublicIP returns the latest observed public IPv4/IPv6 addresses for each DNS config.
func PublicIP(w http.ResponseWriter, r *http.Request) {
	statuses := dns.GetPublicIPStatuses()
	returnOK(w, "ok", map[string]interface{}{
		"configs": statuses,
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
		"refreshed": refreshed,
		"configs":   dns.GetPublicIPStatuses(),
	})
}
