package web

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/Hong98/ddns-pro/config"
	"github.com/Hong98/ddns-pro/dns"
	"github.com/Hong98/ddns-pro/util"
)

// ConfigBackup is the sanitized JSON schema used to export/import DDNS-PRO settings.
type ConfigBackup struct {
	Version            string       `json:"version"`
	ExportedAt         string       `json:"exportedAt"`
	Lang               string       `json:"lang"`
	NotAllowWanAccess  bool         `json:"notAllowWanAccess"`
	NotifyEmail        bool         `json:"notifyEmail"`
	WebhookURL         string       `json:"webhookUrl"`
	WebhookRequestBody string       `json:"webhookRequestBody"`
	WebhookHeaders     string       `json:"webhookHeaders"`
	Email              string       `json:"email,omitempty"`
	SMTPHost           string       `json:"smtpHost,omitempty"`
	SMTPPort           int          `json:"smtpPort,omitempty"`
	SMTPUsername       string       `json:"smtpUsername,omitempty"`
	SMTPPassword       string       `json:"smtpPassword,omitempty"`
	SMTPFrom           string       `json:"smtpFrom,omitempty"`
	SMTPTLSMode        string       `json:"smtpTlsMode,omitempty"`
	DnsConf            []dnsConf4JS `json:"dnsConf"`
}

// RunNow triggers an immediate background DDNS synchronization run.
func RunNow(w http.ResponseWriter, r *http.Request) {
	started := dns.TriggerRunNow()
	returnOK(w, "ok", map[string]interface{}{
		"started":    started,
		"syncStatus": dns.GetSyncStatus(),
	})
}

// ExportConfig exports configuration to JSON, redacting secrets unless includeSecrets=true.
// Account credentials (Password, TOTPSecret, TOTPBackupCodes) and AES keys are never exported.
func ExportConfig(w http.ResponseWriter, r *http.Request) {
	var data struct {
		IncludeSecrets bool `json:"includeSecrets"`
	}
	if r.Body != nil {
		_ = json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&data)
	}

	conf, err := config.GetConfigCached()
	if err != nil {
		returnError(w, util.LogStr("未找到配置文件"))
		return
	}

	dnsList := make([]dnsConf4JS, 0, len(conf.DnsConf))
	for _, dc := range conf.DnsConf {
		idVal := dc.DNS.ID
		secretVal := dc.DNS.Secret
		if !data.IncludeSecrets {
			idVal, secretVal = getHideIDSecret(&dc)
		}
		dnsList = append(dnsList, dnsConf4JS{
			Name:             dc.Name,
			DnsName:          dc.DNS.Name,
			DnsID:            idVal,
			DnsSecret:        secretVal,
			DnsExtParam:      dc.DNS.ExtParam,
			DnsProxied:       dc.DNS.Proxied,
			TTL:              dc.TTL,
			Ipv4Enable:       dc.Ipv4.Enable,
			Ipv4GetType:      dc.Ipv4.GetType,
			Ipv4Url:          dc.Ipv4.URL,
			Ipv4NetInterface: dc.Ipv4.NetInterface,
			Ipv4Cmd:          dc.Ipv4.Cmd,
			Ipv4Domains:      strings.Join(dc.Ipv4.Domains, "\r\n"),
			Ipv6Enable:       dc.Ipv6.Enable,
			Ipv6GetType:      dc.Ipv6.GetType,
			Ipv6Url:          dc.Ipv6.URL,
			Ipv6NetInterface: dc.Ipv6.NetInterface,
			Ipv6Cmd:          dc.Ipv6.Cmd,
			Ipv6Reg:          dc.Ipv6.Ipv6Reg,
			Ipv6Domains:      strings.Join(dc.Ipv6.Domains, "\r\n"),
			HttpInterface:    dc.HttpInterface,
		})
	}

	webhookURL := conf.WebhookURL
	webhookHeaders := conf.WebhookHeaders
	smtpPass := conf.SMTP.Password
	if !data.IncludeSecrets {
		webhookURL = util.MaskWebhookURLForDisplay(conf.WebhookURL)
		webhookHeaders = util.MaskHeadersForDisplay(conf.WebhookHeaders)
		smtpPass = ""
	}

	backup := ConfigBackup{
		Version:            "1",
		ExportedAt:         time.Now().UTC().Format(time.RFC3339),
		Lang:               util.NormalizeLang(conf.Lang),
		NotAllowWanAccess:  conf.NotAllowWanAccess,
		NotifyEmail:        conf.NotifyEmail,
		WebhookURL:         webhookURL,
		WebhookRequestBody: conf.WebhookRequestBody,
		WebhookHeaders:     webhookHeaders,
		Email:              conf.Email,
		SMTPHost:           conf.SMTP.Host,
		SMTPPort:           conf.SMTP.Port,
		SMTPUsername:       conf.SMTP.Username,
		SMTPPassword:       smtpPass,
		SMTPFrom:           conf.SMTP.From,
		SMTPTLSMode:        conf.SMTP.TLSMode,
		DnsConf:            dnsList,
	}

	returnOK(w, "ok", map[string]interface{}{
		"backup": backup,
	})
}

// ImportConfig validates and applies a ConfigBackup JSON payload without altering login/2FA credentials.
func ImportConfig(w http.ResponseWriter, r *http.Request) {
	var data ConfigBackup
	if err := json.NewDecoder(r.Body).Decode(&data); err != nil {
		returnError(w, util.LogStr("数据解析失败, 请刷新页面重试"))
		return
	}
	if len(data.DnsConf) > 100 {
		returnError(w, util.LogStr("配置数量超出限制"))
		return
	}

	conf, _ := config.GetConfigCached()
	oldDnsConf := conf.DnsConf

	if emailTrim := strings.TrimSpace(data.Email); emailTrim != "" {
		cleanEmail, ok := util.ValidateEmail(emailTrim)
		if !ok {
			returnError(w, util.LogStr("邮箱格式不正确"))
			return
		}
		conf.Email = cleanEmail
	}
	smtpHost := strings.TrimSpace(data.SMTPHost)
	if smtpHost != "" {
		cleanHost, ok := util.IsValidSMTPHost(smtpHost)
		if !ok || data.SMTPPort < 0 || data.SMTPPort > 65535 {
			returnError(w, util.LogStr("SMTP 服务器或端口配置不正确"))
			return
		}
		conf.SMTP.Host = cleanHost
		conf.SMTP.Port = data.SMTPPort
		conf.SMTP.Username = strings.TrimSpace(data.SMTPUsername)
		if data.SMTPPassword != "" {
			conf.SMTP.Password = data.SMTPPassword
		}
		if fromTrim := strings.TrimSpace(data.SMTPFrom); fromTrim != "" {
			cleanFrom, ok := util.ValidateEmail(fromTrim)
			if !ok {
				returnError(w, util.LogStr("邮箱格式不正确"))
				return
			}
			conf.SMTP.From = cleanFrom
		} else {
			conf.SMTP.From = ""
		}
		tlsMode := strings.ToLower(strings.TrimSpace(data.SMTPTLSMode))
		if tlsMode == "starttls" || tlsMode == "ssl" || tlsMode == "none" {
			conf.SMTP.TLSMode = tlsMode
		} else {
			conf.SMTP.TLSMode = ""
		}
	}

	if strings.TrimSpace(data.Lang) != "" {
		conf.Lang = util.InitLogLang(data.Lang)
	}
	conf.NotAllowWanAccess = data.NotAllowWanAccess
	conf.NotifyEmail = data.NotifyEmail

	if whURL := strings.TrimSpace(data.WebhookURL); whURL == "" || whURL != util.MaskWebhookURLForDisplay(conf.WebhookURL) {
		conf.WebhookURL = whURL
	}
	conf.WebhookRequestBody = strings.TrimSpace(data.WebhookRequestBody)
	if whHdr := strings.TrimSpace(data.WebhookHeaders); whHdr == "" || whHdr != strings.TrimSpace(util.MaskHeadersForDisplay(conf.WebhookHeaders)) {
		conf.WebhookHeaders = whHdr
	}

	var dnsConfArray []config.DnsConfig
	empty := dnsConf4JS{}
	for k, v := range data.DnsConf {
		if v == empty {
			continue
		}
		dc := config.DnsConfig{Name: v.Name, TTL: v.TTL}
		dc.DNS.Name = v.DnsName
		dc.DNS.ID = strings.TrimSpace(v.DnsID)
		dc.DNS.Secret = strings.TrimSpace(v.DnsSecret)
		dc.DNS.ExtParam = strings.TrimSpace(v.DnsExtParam)
		if dc.DNS.Name == "cloudflare" {
			proxied := strings.ToLower(strings.TrimSpace(v.DnsProxied))
			if proxied == "true" || proxied == "false" {
				dc.DNS.Proxied = proxied
			}
		}

		dc.Ipv4.Enable = v.Ipv4Enable
		dc.Ipv4.GetType = v.Ipv4GetType
		dc.Ipv4.URL = strings.TrimSpace(v.Ipv4Url)
		dc.Ipv4.NetInterface = v.Ipv4NetInterface
		dc.Ipv4.Cmd = strings.TrimSpace(v.Ipv4Cmd)
		dc.Ipv4.Domains = util.SplitLines(v.Ipv4Domains)

		dc.Ipv6.Enable = v.Ipv6Enable
		dc.Ipv6.GetType = v.Ipv6GetType
		dc.Ipv6.URL = strings.TrimSpace(v.Ipv6Url)
		dc.Ipv6.NetInterface = v.Ipv6NetInterface
		dc.Ipv6.Cmd = strings.TrimSpace(v.Ipv6Cmd)
		dc.Ipv6.Ipv6Reg = strings.TrimSpace(v.Ipv6Reg)
		dc.Ipv6.Domains = util.SplitLines(v.Ipv6Domains)
		dc.HttpInterface = strings.TrimSpace(v.HttpInterface)

		if config.IsCmdDisabled() && (dc.Ipv4.GetType == "cmd" || dc.Ipv6.GetType == "cmd" || dc.Ipv4.Cmd != "" || dc.Ipv6.Cmd != "") {
			returnError(w, util.LogStr("已禁用通过系统命令获取IP"))
			return
		}

		if k < len(oldDnsConf) {
			c := &oldDnsConf[k]
			idHide, secretHide := getHideIDSecret(c)
			if dc.DNS.ID == idHide {
				dc.DNS.ID = c.DNS.ID
			}
			if dc.DNS.Secret == secretHide {
				dc.DNS.Secret = c.DNS.Secret
			}
		}
		dnsConfArray = append(dnsConfArray, dc)
	}
	conf.DnsConf = dnsConfArray

	if err := conf.SaveConfig(); err != nil {
		returnError(w, err.Error())
		return
	}

	triggerDnsUpdateAfterSave(oldDnsConf, conf.DnsConf)
	returnOK(w, "ok", map[string]interface{}{
		"dnsConf": getDnsConfStr(conf.DnsConf),
	})
}
