package web

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/Hong98/ddns-pro/config"
	"github.com/Hong98/ddns-pro/dns"
	"github.com/Hong98/ddns-pro/util"
)

var triggerDnsUpdateAfterSave = func(oldDnsConf, newDnsConf []config.DnsConfig) {
	if dns.NeedsRunForSavedChanges(oldDnsConf, newDnsConf) {
		go dns.ApplySavedConfig(oldDnsConf, newDnsConf)
	}
}

// Save 保存
func Save(writer http.ResponseWriter, request *http.Request) {
	writer.Header().Set("Content-Type", "application/json; charset=utf-8")
	result, rotateSession := checkAndSaveWithRotation(request)
	dnsConfJsonStr := "[]"
	respPayload := map[string]string{"result": result, "dnsConf": dnsConfJsonStr}
	if result == "ok" {
		conf, _ := config.GetConfigCached()
		respPayload["dnsConf"] = getDnsConfStr(conf.DnsConf)
		if rotateSession {
			respPayload["csrfToken"] = issueExclusiveSession(writer, request, conf.Username, conf.NotAllowWanAccess)
		}
	}
	byt, _ := json.Marshal(respPayload)

	writer.Write(byt)
}

func checkAndSave(request *http.Request) string {
	result, _ := checkAndSaveWithRotation(request)
	return result
}

func checkAndSaveWithRotation(request *http.Request) (string, bool) {
	conf, _ := config.GetConfigCached()
	oldDnsConf := conf.DnsConf
	oldUsername := conf.Username
	oldNotAllowWan := conf.NotAllowWanAccess

	// 从请求中读取 JSON 数据
	var data struct {
		Username           string       `json:"Username"`
		Password           string       `json:"Password"`
		Email              string       `json:"Email"`
		SMTPHost           string       `json:"SMTPHost"`
		SMTPPort           int          `json:"SMTPPort"`
		SMTPUsername       string       `json:"SMTPUsername"`
		SMTPPassword       string       `json:"SMTPPassword"`
		SMTPFrom           string       `json:"SMTPFrom"`
		SMTPTLSMode        string       `json:"SMTPTLSMode"`
		Lang               string       `json:"Lang"`
		NotAllowWanAccess  bool         `json:"NotAllowWanAccess"`
		NotifyEmail        bool         `json:"NotifyEmail"`
		WebhookURL         string       `json:"WebhookURL"`
		WebhookRequestBody string       `json:"WebhookRequestBody"`
		WebhookHeaders     string       `json:"WebhookHeaders"`
		DnsConf            []dnsConf4JS `json:"DnsConf"`
	}

	// 解析请求中的 JSON 数据
	err := json.NewDecoder(request.Body).Decode(&data)
	if err != nil {
		return util.LogStr("数据解析失败, 请刷新页面重试"), false
	}
	usernameNew := strings.TrimSpace(data.Username)
	passwordNew := data.Password
	emailNew := strings.TrimSpace(data.Email)
	if emailNew != "" {
		cleanEmail, ok := util.ValidateEmail(emailNew)
		if !ok {
			return util.LogStr("邮箱格式不正确"), false
		}
		emailNew = cleanEmail
	}
	smtpHost := strings.TrimSpace(data.SMTPHost)
	if smtpHost != "" {
		cleanHost, hostOK := util.IsValidSMTPHost(smtpHost)
		if !hostOK || data.SMTPPort < 0 || data.SMTPPort > 65535 {
			return util.LogStr("SMTP 服务器或端口配置不正确"), false
		}
		smtpHost = cleanHost
	}
	smtpFrom := strings.TrimSpace(data.SMTPFrom)
	if smtpFrom != "" {
		cleanFrom, ok := util.ValidateEmail(smtpFrom)
		if !ok {
			return util.LogStr("邮箱格式不正确"), false
		}
		smtpFrom = cleanFrom
	}

	if strings.TrimSpace(data.Lang) != "" {
		conf.Lang = util.InitLogLang(data.Lang)
	} else {
		conf.Lang = util.InitLogLang(conf.Lang)
	}

	conf.NotAllowWanAccess = data.NotAllowWanAccess
	conf.NotifyEmail = data.NotifyEmail
	conf.Email = emailNew
	conf.SMTP.Host = smtpHost
	conf.SMTP.Port = data.SMTPPort
	conf.SMTP.Username = strings.TrimSpace(data.SMTPUsername)
	if data.SMTPPassword != "" {
		conf.SMTP.Password = data.SMTPPassword
	} else if smtpHost == "" && conf.SMTP.Username == "" && smtpFrom == "" {
		conf.SMTP.Password = ""
	}
	conf.SMTP.From = smtpFrom
	tlsMode := strings.ToLower(strings.TrimSpace(data.SMTPTLSMode))
	switch tlsMode {
	case "starttls", "ssl", "none":
		conf.SMTP.TLSMode = tlsMode
	default:
		conf.SMTP.TLSMode = ""
	}
	submittedWebhookURL := strings.TrimSpace(data.WebhookURL)
	if submittedWebhookURL == "" || submittedWebhookURL != util.MaskWebhookURLForDisplay(conf.WebhookURL) {
		conf.WebhookURL = submittedWebhookURL
	}
	conf.WebhookRequestBody = strings.TrimSpace(data.WebhookRequestBody)
	submittedWebhookHeaders := strings.TrimSpace(data.WebhookHeaders)
	if submittedWebhookHeaders == "" || submittedWebhookHeaders != strings.TrimSpace(util.MaskHeadersForDisplay(conf.WebhookHeaders)) {
		conf.WebhookHeaders = submittedWebhookHeaders
	}

	// 如果新密码不为空则检查是否够强, 内/外网要求强度不同
	conf.Username = usernameNew
	if passwordNew != "" {
		hashedPwd, err := conf.CheckPassword(passwordNew)
		if err != nil {
			return err.Error(), false
		}
		conf.Password = hashedPwd
	}

	// 帐号密码不能为空
	if conf.Username == "" || conf.Password == "" {
		return util.LogStr("必须输入用户名/密码"), false
	}

	dnsConfFromJS := data.DnsConf
	var dnsConfArray []config.DnsConfig
	empty := dnsConf4JS{}
	for k, v := range dnsConfFromJS {
		if v == empty {
			continue
		}
		dnsConf := config.DnsConfig{Name: v.Name, TTL: v.TTL}
		// 覆盖以前的配置
		dnsConf.DNS.Name = v.DnsName
		dnsConf.DNS.ID = strings.TrimSpace(v.DnsID)
		dnsConf.DNS.Secret = strings.TrimSpace(v.DnsSecret)
		dnsConf.DNS.ExtParam = strings.TrimSpace(v.DnsExtParam)
		if dnsConf.DNS.Name == "cloudflare" {
			proxied := strings.ToLower(strings.TrimSpace(v.DnsProxied))
			if proxied == "true" || proxied == "false" {
				dnsConf.DNS.Proxied = proxied
			}
		}

		if v.Ipv4Domains == "" && v.Ipv6Domains == "" {
			util.Log("第 %s 个配置未填写域名", util.Ordinal(k+1, conf.Lang))
		}

		dnsConf.Ipv4.Enable = v.Ipv4Enable
		dnsConf.Ipv4.GetType = v.Ipv4GetType
		dnsConf.Ipv4.URL = strings.TrimSpace(v.Ipv4Url)
		dnsConf.Ipv4.NetInterface = v.Ipv4NetInterface
		dnsConf.Ipv4.Cmd = strings.TrimSpace(v.Ipv4Cmd)
		dnsConf.Ipv4.Domains = util.SplitLines(v.Ipv4Domains)

		dnsConf.Ipv6.Enable = v.Ipv6Enable
		dnsConf.Ipv6.GetType = v.Ipv6GetType
		dnsConf.Ipv6.URL = strings.TrimSpace(v.Ipv6Url)
		dnsConf.Ipv6.NetInterface = v.Ipv6NetInterface
		dnsConf.Ipv6.Cmd = strings.TrimSpace(v.Ipv6Cmd)
		dnsConf.Ipv6.Ipv6Reg = strings.TrimSpace(v.Ipv6Reg)
		dnsConf.Ipv6.Domains = util.SplitLines(v.Ipv6Domains)
		dnsConf.HttpInterface = strings.TrimSpace(v.HttpInterface)

		if config.IsCmdDisabled() && (dnsConf.Ipv4.GetType == "cmd" || dnsConf.Ipv6.GetType == "cmd" || dnsConf.Ipv4.Cmd != "" || dnsConf.Ipv6.Cmd != "") {
			return util.LogStr("已禁用通过系统命令获取IP"), false
		}

		if k < len(conf.DnsConf) {
			c := &conf.DnsConf[k]
			idHide, secretHide := getHideIDSecret(c)
			if dnsConf.DNS.ID == idHide {
				dnsConf.DNS.ID = c.DNS.ID
			}
			if dnsConf.DNS.Secret == secretHide {
				dnsConf.DNS.Secret = c.DNS.Secret
			}
		}

		dnsConfArray = append(dnsConfArray, dnsConf)
	}
	conf.DnsConf = dnsConfArray

	// 保存到用户目录
	err = conf.SaveConfig()
	if err != nil {
		return err.Error(), false
	}

	// 仅在 DNS 提供商、IP 配置或域名发生变更/新增时触发更新
	triggerDnsUpdateAfterSave(oldDnsConf, conf.DnsConf)

	rotateSession := passwordNew != "" || usernameNew != oldUsername || (!oldNotAllowWan && conf.NotAllowWanAccess)
	return "ok", rotateSession
}
