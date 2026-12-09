package dns

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/Hong98/ddns-pro/config"
	"github.com/Hong98/ddns-pro/util"
)

const zonesAPI = "https://api.cloudflare.com/client/v4/zones"

// Cloudflare Cloudflare实现
type Cloudflare struct {
	DNS        config.DNS
	Domains    config.Domains
	TTL        int
	httpClient *http.Client
}

// CloudflareZonesResp cloudflare zones返回结果
type CloudflareZonesResp struct {
	CloudflareStatus
	Result []struct {
		ID     string
		Name   string
		Status string
		Paused bool
	}
}

// CloudflareRecordsResp records
type CloudflareRecordsResp struct {
	CloudflareStatus
	Result []CloudflareRecord
}

// CloudflareRecord 记录实体
type CloudflareRecord struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Type    string `json:"type"`
	Content string `json:"content"`
	Proxied bool   `json:"proxied"`
	TTL     int    `json:"ttl"`
	Comment string `json:"comment"`
}

// CloudflareStatus 公共状态
type CloudflareStatus struct {
	Success  bool
	Messages []string
}

// Init 初始化
func (cf *Cloudflare) Init(dnsConf *config.DnsConfig, ipv4cache *util.IpCache, ipv6cache *util.IpCache) {
	cf.Domains.Ipv4Cache = ipv4cache
	cf.Domains.Ipv6Cache = ipv6cache
	cf.DNS = dnsConf.DNS
	cf.Domains.GetNewIp(dnsConf)
	if dnsConf.TTL == "" {
		// 默认1 auto ttl
		cf.TTL = 1
	} else {
		ttl, err := strconv.Atoi(dnsConf.TTL)
		if err != nil {
			cf.TTL = 1
		} else {
			cf.TTL = ttl
		}
	}
	cf.httpClient = dnsConf.GetHTTPClient()
}

// AddUpdateDomainRecords 添加或更新IPv4/IPv6记录
func (cf *Cloudflare) AddUpdateDomainRecords() config.Domains {
	cf.addUpdateDomainRecords("A")
	cf.addUpdateDomainRecords("AAAA")
	return cf.Domains
}

func (cf *Cloudflare) findZoneAndRecords(domain *config.Domain, recordType string, includeComment bool) (string, CloudflareRecordsResp, bool) {
	var empty CloudflareRecordsResp
	result, err := cf.getZones(domain)
	if err != nil {
		util.Log("查询域名信息发生异常! %s", err)
		return "", empty, false
	}

	if len(result.Result) == 0 {
		util.Log("在DNS服务商中未找到根域名: %s", domain.DomainName)
		return "", empty, false
	}

	params := url.Values{}
	params.Set("type", recordType)
	// The name of DNS records in Cloudflare API expects Punycode.
	//
	// See: cloudflare/cloudflare-go#690
	params.Set("name", domain.ToASCII())
	params.Set("per_page", "50")
	if includeComment {
		if c := domain.GetCustomParams().Get("comment"); c != "" {
			params.Set("comment", c)
		}
	}

	zoneID := result.Result[0].ID
	var records CloudflareRecordsResp
	err = cf.request(
		"GET",
		fmt.Sprintf(zonesAPI+"/%s/dns_records?%s", url.PathEscape(zoneID), params.Encode()),
		nil,
		&records,
	)
	if err != nil {
		util.Log("查询域名信息发生异常! %s", err)
		return "", empty, false
	}
	if !records.Success {
		util.Log("查询域名信息发生异常! %s", strings.Join(records.Messages, ", "))
		return "", empty, false
	}
	return zoneID, records, true
}

func (cf *Cloudflare) deleteDomainRecord(domain *config.Domain, recordType string) {
	zoneID, records, ok := cf.findZoneAndRecords(domain, recordType, false)
	if !ok || len(records.Result) == 0 {
		return
	}

	for _, record := range records.Result {
		var status CloudflareStatus
		err := cf.request(
			"DELETE",
			fmt.Sprintf(zonesAPI+"/%s/dns_records/%s", url.PathEscape(zoneID), url.PathEscape(record.ID)),
			nil,
			&status,
		)
		if err != nil {
			util.Log("删除域名解析 %s (%s) 失败! 异常信息: %s", domain, recordType, err)
			return
		}
		if status.Success {
			util.Log("删除域名解析 %s (%s) 成功", domain, recordType)
		} else {
			util.Log("删除域名解析 %s (%s) 失败! 异常信息: %s", domain, recordType, strings.Join(status.Messages, ", "))
		}
	}
}

func (cf *Cloudflare) addUpdateDomainRecords(recordType string) {
	ipAddr, domains := cf.Domains.GetNewIpResult(recordType)

	if ipAddr == "" {
		return
	}

	for _, domain := range domains {
		zoneID, records, ok := cf.findZoneAndRecords(domain, recordType, true)
		if !ok {
			domain.UpdateStatus = config.UpdatedFailed
			return
		}

		if len(records.Result) > 0 {
			// 更新
			cf.modify(records, zoneID, domain, ipAddr)
		} else {
			// 新增
			cf.create(zoneID, domain, recordType, ipAddr)
		}
	}
}

// resolveProxied resolves whether Cloudflare proxy state is managed and its target value.
// Per-domain ?proxied=true/false overrides the provider-level DNS.Proxied setting.
func (cf *Cloudflare) resolveProxied(domain *config.Domain) (manage bool, desired bool) {
	customParams := domain.GetCustomParams()
	if customParams.Has("proxied") {
		return true, strings.EqualFold(strings.TrimSpace(customParams.Get("proxied")), "true")
	}
	switch strings.ToLower(strings.TrimSpace(cf.DNS.Proxied)) {
	case "true":
		return true, true
	case "false":
		return true, false
	default:
		return false, false
	}
}

// 创建
func (cf *Cloudflare) create(zoneID string, domain *config.Domain, recordType string, ipAddr string) {
	_, desiredProxied := cf.resolveProxied(domain)
	ttl := cf.TTL
	if desiredProxied {
		ttl = 1
	}
	record := &CloudflareRecord{
		Type:    recordType,
		Name:    domain.ToASCII(),
		Content: ipAddr,
		Proxied: desiredProxied,
		TTL:     ttl,
		Comment: domain.GetCustomParams().Get("comment"),
	}
	var status CloudflareStatus
	err := cf.request(
		"POST",
		fmt.Sprintf(zonesAPI+"/%s/dns_records", url.PathEscape(zoneID)),
		record,
		&status,
	)

	if err != nil {
		util.Log("新增域名解析 %s 失败! 异常信息: %s", domain, err)
		domain.UpdateStatus = config.UpdatedFailed
		return
	}

	if status.Success {
		util.Log("新增域名解析 %s 成功! IP: %s", domain, ipAddr)
		domain.UpdateStatus = config.UpdatedSuccess
	} else {
		util.Log("新增域名解析 %s 失败! 异常信息: %s", domain, strings.Join(status.Messages, ", "))
		domain.UpdateStatus = config.UpdatedFailed
	}
}

// 修改
func (cf *Cloudflare) modify(result CloudflareRecordsResp, zoneID string, domain *config.Domain, ipAddr string) {
	manageProxied, desiredProxied := cf.resolveProxied(domain)

	for _, record := range result.Result {
		ipChanged := record.Content != ipAddr
		proxiedChanged := manageProxied && record.Proxied != desiredProxied

		// 相同不修改
		if !ipChanged && !proxiedChanged {
			util.Log("DNS 记录没有变化, 域名 %s", domain)
			continue
		}

		if proxiedChanged {
			util.Log(
				"Cloudflare 代理状态发生变化: %v -> %v! 域名 %s",
				record.Proxied,
				desiredProxied,
				domain,
			)
		}

		var status CloudflareStatus

		record.Content = ipAddr
		if manageProxied {
			record.Proxied = desiredProxied
		}
		if record.Proxied {
			record.TTL = 1
		} else {
			record.TTL = cf.TTL
		}

		err := cf.request(
			"PUT",
			fmt.Sprintf(zonesAPI+"/%s/dns_records/%s", url.PathEscape(zoneID), url.PathEscape(record.ID)),
			record,
			&status,
		)

		if err != nil {
			util.Log("更新域名解析 %s 失败! 异常信息: %s", domain, err)
			domain.UpdateStatus = config.UpdatedFailed
			return
		}

		if status.Success {
			util.Log("更新域名解析 %s 成功! IP: %s", domain, ipAddr)
			domain.UpdateStatus = config.UpdatedSuccess
		} else {
			util.Log("更新域名解析 %s 失败! 异常信息: %s", domain, strings.Join(status.Messages, ", "))
			domain.UpdateStatus = config.UpdatedFailed
		}
	}
}

// 获得域名记录列表
func (cf *Cloudflare) getZones(domain *config.Domain) (result CloudflareZonesResp, err error) {
	params := url.Values{}
	params.Set("name", domain.DomainName)
	params.Set("status", "active")
	params.Set("per_page", "50")

	err = cf.request(
		"GET",
		fmt.Sprintf(zonesAPI+"?%s", params.Encode()),
		nil,
		&result,
	)

	return
}

// request 统一请求接口
func (cf *Cloudflare) request(method string, url string, data interface{}, result interface{}) (err error) {
	jsonStr := make([]byte, 0)
	if data != nil {
		jsonStr, _ = json.Marshal(data)
	}
	req, err := http.NewRequest(
		method,
		url,
		bytes.NewBuffer(jsonStr),
	)
	if err != nil {
		return
	}
	req.Header.Set("Authorization", "Bearer "+cf.DNS.Secret)
	req.Header.Set("Content-Type", "application/json")

	client := cf.httpClient
	resp, err := client.Do(req)
	err = util.GetHTTPResponse(resp, err, result)

	return
}
