package web

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/Hong98/ddns-pro/config"
	"github.com/Hong98/ddns-pro/util"
)

// EmailTest sends a test email using the submitted SMTP parameters (falling back to the stored SMTP password if blank).
func EmailTest(w http.ResponseWriter, r *http.Request) {
	conf, _ := config.GetConfigCached()

	var data struct {
		Email        string `json:"Email"`
		SMTPHost     string `json:"SMTPHost"`
		SMTPPort     int    `json:"SMTPPort"`
		SMTPUsername string `json:"SMTPUsername"`
		SMTPPassword string `json:"SMTPPassword"`
		SMTPFrom     string `json:"SMTPFrom"`
		SMTPTLSMode  string `json:"SMTPTLSMode"`
	}
	if err := json.NewDecoder(r.Body).Decode(&data); err != nil {
		returnError(w, util.LogStr("数据解析失败, 请刷新页面重试"))
		return
	}

	toEmail, ok := util.ValidateEmail(data.Email)
	if !ok {
		returnError(w, util.LogStr("邮箱格式不正确"))
		return
	}
	host, hostOK := util.IsValidSMTPHost(data.SMTPHost)
	if !hostOK || data.SMTPPort < 0 || data.SMTPPort > 65535 {
		returnError(w, util.LogStr("SMTP 服务器或端口配置不正确"))
		return
	}

	password := data.SMTPPassword
	if password == "" {
		password = conf.SMTP.Password
	}

	settings := util.SMTPSettings{
		Host:     host,
		Port:     data.SMTPPort,
		Username: strings.TrimSpace(data.SMTPUsername),
		Password: password,
		From:     strings.TrimSpace(data.SMTPFrom),
		TLSMode:  strings.TrimSpace(data.SMTPTLSMode),
	}

	textBody := "Email kiểm tra từ DDNS-PRO. Cấu hình SMTP và địa chỉ email khôi phục 2FA đã sẵn sàng."
	htmlBody := util.BuildTestEmailHTML(toEmail, host, settings.TLSMode)
	err := sendSMTPEmail(
		settings,
		toEmail,
		"[DDNS-PRO] Kiểm tra cấu hình email khôi phục 2FA",
		textBody,
		htmlBody,
	)
	if err != nil {
		util.Log("Gửi email thử nghiệm thất bại: %v", err)
		returnError(w, util.LogStr("发送邮件失败: %s", err.Error()))
		return
	}

	util.Log("Đã gửi email thử nghiệm thành công tới %s", util.MaskEmail(toEmail))
	returnOK(w, util.LogStr("测试邮件发送成功"), nil)
}
