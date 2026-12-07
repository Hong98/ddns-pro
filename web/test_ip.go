package web

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/Hong98/ddns-pro/config"
	"github.com/Hong98/ddns-pro/util"
)

// TestIP tests public IP lookup APIs submitted from the web UI.
func TestIP(w http.ResponseWriter, r *http.Request) {
	var data struct {
		Type          string `json:"Type"`
		URL           string `json:"URL"`
		HttpInterface string `json:"HttpInterface"`
	}

	if err := json.NewDecoder(r.Body).Decode(&data); err != nil {
		returnError(w, util.LogStr("数据解析失败, 请刷新页面重试"))
		return
	}

	var dnsConf config.DnsConfig
	dnsConf.HttpInterface = strings.TrimSpace(data.HttpInterface)
	if strings.EqualFold(data.Type, "ipv6") {
		dnsConf.Ipv6.URL = strings.TrimSpace(data.URL)
	} else {
		dnsConf.Ipv4.URL = strings.TrimSpace(data.URL)
	}

	ip, usedURL := dnsConf.TestPublicIP(data.Type)
	if ip == "" {
		if strings.EqualFold(data.Type, "ipv6") {
			returnError(w, util.LogStr("未能获取IPv6地址, 将不会更新"))
		} else {
			returnError(w, util.LogStr("未能获取IPv4地址, 将不会更新"))
		}
		return
	}

	returnOK(w, ip, map[string]string{
		"ip":  ip,
		"url": usedURL,
	})
}
