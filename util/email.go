package util

import (
	"bytes"
	"crypto/tls"
	"errors"
	"fmt"
	"html"
	"mime"
	"mime/multipart"
	"mime/quotedprintable"
	"net"
	"net/mail"
	"net/smtp"
	"net/textproto"
	"strings"
	"time"
)

// SMTPSettings holds outbound SMTP server settings for 2FA recovery emails.
type SMTPSettings struct {
	Host     string
	Port     int
	Username string
	Password string
	From     string
	TLSMode  string
}

// ValidateEmail checks that raw is a clean single email address without header-injection characters.
func ValidateEmail(raw string) (string, bool) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || strings.ContainsAny(trimmed, "\r\n\x00<>") {
		return "", false
	}
	parsed, err := mail.ParseAddress(trimmed)
	if err != nil || parsed == nil {
		return "", false
	}
	addr := strings.TrimSpace(parsed.Address)
	if !strings.EqualFold(addr, trimmed) {
		return "", false
	}
	at := strings.LastIndexByte(addr, '@')
	if at <= 0 || at >= len(addr)-1 {
		return "", false
	}
	domain := addr[at+1:]
	if !strings.Contains(domain, ".") || strings.HasPrefix(domain, ".") || strings.HasSuffix(domain, ".") {
		return "", false
	}
	return addr, true
}

// MaskEmail obscures the local part of an email address for UI hints.
func MaskEmail(raw string) string {
	addr, ok := ValidateEmail(raw)
	if !ok {
		return ""
	}
	at := strings.IndexByte(addr, '@')
	local := addr[:at]
	domain := addr[at:]
	if len(local) <= 2 {
		return local[:1] + "***" + domain
	}
	return local[:1] + "***" + local[len(local)-1:] + domain
}

// IsValidSMTPHost checks that host is a valid non-metadata hostname or IP (including IPv6).
func IsValidSMTPHost(raw string) (string, bool) {
	host := strings.TrimSpace(raw)
	if host == "" || strings.ContainsAny(host, "\r\n\x00 /?#\\") {
		return "", false
	}
	trimmedBrackets := strings.TrimSuffix(strings.TrimPrefix(host, "["), "]")
	if ip := net.ParseIP(trimmedBrackets); ip != nil {
		if IsBlockedMetadataIP(ip) {
			return "", false
		}
		return trimmedBrackets, true
	}
	if IsBlockedMetadataURL("http://" + host) {
		return "", false
	}
	return host, true
}

type smtpLoginAuth struct {
	username string
	password string
	step     int
}

func isLocalSMTPHost(name string) bool {
	return name == "localhost" || name == "127.0.0.1" || name == "::1"
}

func (a *smtpLoginAuth) Start(server *smtp.ServerInfo) (string, []byte, error) {
	if server == nil || (!server.TLS && !isLocalSMTPHost(server.Name)) {
		return "", nil, errors.New("unencrypted connection")
	}
	a.step = 0
	return "LOGIN", nil, nil
}

func (a *smtpLoginAuth) Next(fromServer []byte, more bool) ([]byte, error) {
	if !more {
		return nil, nil
	}
	prompt := strings.ToLower(strings.TrimSpace(string(fromServer)))
	switch {
	case strings.Contains(prompt, "user"):
		a.step = 1
		return []byte(a.username), nil
	case strings.Contains(prompt, "pass"):
		a.step = 2
		return []byte(a.password), nil
	case a.step == 0:
		a.step = 1
		return []byte(a.username), nil
	case a.step == 1:
		a.step = 2
		return []byte(a.password), nil
	default:
		return nil, fmt.Errorf("unexpected SMTP LOGIN challenge: %q", string(fromServer))
	}
}

func selectSMTPAuth(username, password, host, authParam string) smtp.Auth {
	hasPlain := false
	hasLogin := false
	hasCramMD5 := false
	for _, mech := range strings.Fields(strings.ToUpper(authParam)) {
		switch mech {
		case "PLAIN":
			hasPlain = true
		case "LOGIN":
			hasLogin = true
		case "CRAM-MD5":
			hasCramMD5 = true
		}
	}
	if hasPlain || (!hasLogin && !hasCramMD5) {
		return smtp.PlainAuth("", username, password, host)
	}
	if hasLogin {
		return &smtpLoginAuth{username: username, password: password}
	}
	return smtp.CRAMMD5Auth(username, password)
}

// BuildRecoveryEmailHTML builds a responsive branded HTML email for 2FA recovery OTP delivery.
func BuildRecoveryEmailHTML(username, code, validMinutes string) string {
	safeUser := html.EscapeString(username)
	safeCode := html.EscapeString(code)
	safeTTL := html.EscapeString(validMinutes)
	return fmt.Sprintf(`<!DOCTYPE html>
<html lang="vi">
<head><meta charset="UTF-8"><meta name="viewport" content="width=device-width,initial-scale=1"></head>
<body style="margin:0;padding:24px 12px;background-color:#f3f5f9;font-family:-apple-system,BlinkMacSystemFont,'Segoe UI',Roboto,Arial,sans-serif;color:#0f172a;">
  <table role="presentation" width="100%%" cellspacing="0" cellpadding="0" style="max-width:560px;margin:0 auto;background:#ffffff;border:1px solid #e2e8f0;border-radius:14px;overflow:hidden;">
    <tr>
      <td style="padding:22px 26px;background:linear-gradient(135deg,#1d4ed8,#2563eb);color:#ffffff;">
        <div style="font-size:12px;letter-spacing:0.08em;text-transform:uppercase;opacity:0.88;">DDNS-PRO Security</div>
        <div style="font-size:20px;font-weight:700;margin-top:4px;">Mã khôi phục xác thực 2 yếu tố (2FA)</div>
      </td>
    </tr>
    <tr>
      <td style="padding:26px;">
        <p style="margin:0 0 14px;font-size:14px;line-height:1.6;color:#334155;">Hệ thống nhận được yêu cầu khôi phục hoặc tắt 2FA cho tài khoản quản trị <strong style="color:#0f172a;">%s</strong>.</p>
        <div style="margin:20px 0;padding:18px 20px;background-color:#eff6ff;border:1px dashed #60a5fa;border-radius:12px;text-align:center;">
          <div style="font-size:12px;color:#1d4ed8;text-transform:uppercase;letter-spacing:0.06em;margin-bottom:8px;">Mã xác minh dùng một lần</div>
          <div style="font-family:ui-monospace,SFMono-Regular,Menlo,Consolas,monospace;font-size:32px;font-weight:700;letter-spacing:6px;color:#1e3a8a;">%s</div>
          <div style="font-size:12px;color:#475569;margin-top:8px;">Có hiệu lực trong <strong>%s</strong> (tối đa 5 lần nhập sai)</div>
        </div>
        <div style="margin-top:16px;padding:12px 14px;background-color:#fef2f2;border:1px solid #fecaca;border-radius:10px;font-size:13px;line-height:1.55;color:#991b1b;">
          <strong>Lưu ý bảo mật:</strong> Không chia sẻ mã này cho bất kỳ ai. Nếu yêu cầu không phải do quản trị viên thực hiện, hãy đổi mật khẩu tài khoản ngay lập tức.
        </div>
      </td>
    </tr>
    <tr>
      <td style="padding:14px 26px;background-color:#f8fafc;border-top:1px solid #e2e8f0;font-size:12px;color:#64748b;">
        Email tự động từ hệ thống quản trị DDNS-PRO.
      </td>
    </tr>
  </table>
</body>
</html>`, safeUser, safeCode, safeTTL)
}

// BuildTestEmailHTML builds a responsive branded HTML email verifying SMTP connectivity.
func BuildTestEmailHTML(toEmail, smtpHost, tlsMode string) string {
	safeTo := html.EscapeString(toEmail)
	safeHost := html.EscapeString(smtpHost)
	safeTLS := html.EscapeString(strings.ToUpper(tlsMode))
	if safeTLS == "" {
		safeTLS = "STARTTLS"
	}
	return fmt.Sprintf(`<!DOCTYPE html>
<html lang="vi">
<head><meta charset="UTF-8"><meta name="viewport" content="width=device-width,initial-scale=1"></head>
<body style="margin:0;padding:24px 12px;background-color:#f3f5f9;font-family:-apple-system,BlinkMacSystemFont,'Segoe UI',Roboto,Arial,sans-serif;color:#0f172a;">
  <table role="presentation" width="100%%" cellspacing="0" cellpadding="0" style="max-width:560px;margin:0 auto;background:#ffffff;border:1px solid #e2e8f0;border-radius:14px;overflow:hidden;">
    <tr>
      <td style="padding:22px 26px;background:linear-gradient(135deg,#0f766e,#16a34a);color:#ffffff;">
        <div style="font-size:12px;letter-spacing:0.08em;text-transform:uppercase;opacity:0.9;">DDNS-PRO Mail</div>
        <div style="font-size:20px;font-weight:700;margin-top:4px;">Kiểm tra cấu hình email thành công</div>
      </td>
    </tr>
    <tr>
      <td style="padding:26px;">
        <p style="margin:0 0 16px;font-size:14px;line-height:1.6;color:#334155;">Kết nối máy chủ gửi email SMTP và địa chỉ email khôi phục 2FA đã sẵn sàng hoạt động.</p>
        <table role="presentation" width="100%%" cellspacing="0" cellpadding="0" style="background-color:#f8fafc;border:1px solid #e2e8f0;border-radius:10px;font-size:13px;">
          <tr>
            <td style="padding:10px 14px;color:#64748b;border-bottom:1px solid #e2e8f0;width:40%%;">Email nhận khôi phục</td>
            <td style="padding:10px 14px;color:#0f172a;font-weight:600;border-bottom:1px solid #e2e8f0;">%s</td>
          </tr>
          <tr>
            <td style="padding:10px 14px;color:#64748b;border-bottom:1px solid #e2e8f0;">Máy chủ SMTP</td>
            <td style="padding:10px 14px;color:#0f172a;font-weight:600;border-bottom:1px solid #e2e8f0;">%s</td>
          </tr>
          <tr>
            <td style="padding:10px 14px;color:#64748b;">Chế độ mã hóa</td>
            <td style="padding:10px 14px;color:#15803d;font-weight:600;">%s</td>
          </tr>
        </table>
      </td>
    </tr>
    <tr>
      <td style="padding:14px 26px;background-color:#f8fafc;border-top:1px solid #e2e8f0;font-size:12px;color:#64748b;">
        Hãy bấm Lưu cấu hình trong DDNS-PRO để lưu các thiết lập này.
      </td>
    </tr>
  </table>
</body>
</html>`, safeTo, safeHost, safeTLS)
}

// BuildDDNSAlertEmailHTML builds a responsive HTML email summarizing DDNS sync updates or failures.
func BuildDDNSAlertEmailHTML(configName, ipv4Addr, ipv4Status, ipv6Addr, ipv6Status string, domainLines []string) string {
	safeName := html.EscapeString(configName)
	safeV4 := html.EscapeString(ipv4Addr)
	if safeV4 == "" {
		safeV4 = "—"
	}
	safeV6 := html.EscapeString(ipv6Addr)
	if safeV6 == "" {
		safeV6 = "—"
	}
	safeV4St := html.EscapeString(ipv4Status)
	safeV6St := html.EscapeString(ipv6Status)
	var listHTML strings.Builder
	for _, line := range domainLines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		listHTML.WriteString(`<li style="margin:4px 0;color:#334155;">` + html.EscapeString(trimmed) + `</li>`)
	}
	domainsBlock := ""
	if listHTML.Len() > 0 {
		domainsBlock = `<ul style="margin:12px 0 0;padding-left:18px;font-size:13px;">` + listHTML.String() + `</ul>`
	}
	return fmt.Sprintf(`<!DOCTYPE html>
<html lang="vi">
<head><meta charset="UTF-8"><meta name="viewport" content="width=device-width,initial-scale=1"></head>
<body style="margin:0;padding:24px 12px;background-color:#f3f5f9;font-family:-apple-system,BlinkMacSystemFont,'Segoe UI',Roboto,Arial,sans-serif;color:#0f172a;">
  <table role="presentation" width="100%%" cellspacing="0" cellpadding="0" style="max-width:560px;margin:0 auto;background:#ffffff;border:1px solid #e2e8f0;border-radius:14px;overflow:hidden;">
    <tr>
      <td style="padding:20px 26px;background:linear-gradient(135deg,#1d4ed8,#2563eb);color:#ffffff;">
        <div style="font-size:12px;letter-spacing:0.08em;text-transform:uppercase;opacity:0.88;">DDNS-PRO Sync Alert</div>
        <div style="font-size:19px;font-weight:700;margin-top:4px;">Cập nhật DDNS: %s</div>
      </td>
    </tr>
    <tr>
      <td style="padding:24px 26px;">
        <table role="presentation" width="100%%" cellspacing="0" cellpadding="0" style="background-color:#f8fafc;border:1px solid #e2e8f0;border-radius:10px;font-size:13px;">
          <tr>
            <td style="padding:10px 14px;color:#64748b;border-bottom:1px solid #e2e8f0;width:36%%;">IPv4 (%s)</td>
            <td style="padding:10px 14px;color:#0f172a;font-family:ui-monospace,SFMono-Regular,Menlo,Consolas,monospace;border-bottom:1px solid #e2e8f0;">%s</td>
          </tr>
          <tr>
            <td style="padding:10px 14px;color:#64748b;">IPv6 (%s)</td>
            <td style="padding:10px 14px;color:#0f172a;font-family:ui-monospace,SFMono-Regular,Menlo,Consolas,monospace;">%s</td>
          </tr>
        </table>
        %s
      </td>
    </tr>
    <tr>
      <td style="padding:14px 26px;background-color:#f8fafc;border-top:1px solid #e2e8f0;font-size:12px;color:#64748b;">
        Email thông báo tự động từ DDNS-PRO.
      </td>
    </tr>
  </table>
</body>
</html>`, safeName, safeV4St, safeV4, safeV6St, safeV6, domainsBlock)
}

// SendSMTPMail delivers a plain-text UTF-8 email using SafeDialControl and TLS 1.2+.
func SendSMTPMail(cfg SMTPSettings, to, subject, body string) error {
	return SendSMTPMailWithHTML(cfg, to, subject, body, "")
}

// SendSMTPMailWithHTML delivers a UTF-8 email (multipart/alternative when htmlBody is non-empty).
func SendSMTPMailWithHTML(cfg SMTPSettings, to, subject, body, htmlBody string) error {
	host, hostOK := IsValidSMTPHost(cfg.Host)
	if !hostOK {
		return errors.New("SMTP host is invalid or disallowed")
	}
	if strings.ContainsAny(subject, "\r\n\x00") {
		return errors.New("invalid email subject")
	}

	cleanTo, ok := ValidateEmail(to)
	if !ok {
		return errors.New("invalid recipient email address")
	}
	fromCandidate := strings.TrimSpace(cfg.From)
	if fromCandidate == "" {
		fromCandidate = strings.TrimSpace(cfg.Username)
	}
	cleanFrom, ok := ValidateEmail(fromCandidate)
	if !ok {
		return errors.New("invalid sender (From) email address")
	}

	tlsMode := strings.ToLower(strings.TrimSpace(cfg.TLSMode))
	port := cfg.Port
	if port <= 0 {
		if tlsMode == "ssl" {
			port = 465
		} else {
			port = 587
		}
	}
	if port < 1 || port > 65535 {
		return errors.New("invalid SMTP port")
	}
	if tlsMode == "" {
		if port == 465 {
			tlsMode = "ssl"
		} else {
			tlsMode = "starttls"
		}
	}

	addr := net.JoinHostPort(host, fmt.Sprintf("%d", port))
	dialer := &net.Dialer{
		Timeout: 15 * time.Second,
		Control: SafeDialControl,
	}
	tlsCfg := &tls.Config{
		MinVersion:         tls.VersionTLS12,
		ServerName:         host,
		InsecureSkipVerify: insecureSkipVerify,
	}

	var conn net.Conn
	var err error
	if tlsMode == "ssl" {
		conn, err = tls.DialWithDialer(dialer, "tcp", addr, tlsCfg)
	} else {
		conn, err = dialer.Dial("tcp", addr)
	}
	if err != nil {
		return err
	}
	_ = conn.SetDeadline(time.Now().Add(25 * time.Second))

	client, err := smtp.NewClient(conn, host)
	if err != nil {
		_ = conn.Close()
		return err
	}
	defer func() {
		_ = client.Close()
	}()

	if tlsMode == "starttls" {
		supported, _ := client.Extension("STARTTLS")
		if !supported {
			return errors.New("SMTP server does not support STARTTLS")
		}
		if err := client.StartTLS(tlsCfg); err != nil {
			return err
		}
	} else if tlsMode != "ssl" && tlsMode != "none" {
		return errors.New("unsupported SMTP TLS mode")
	}

	if strings.TrimSpace(cfg.Username) != "" {
		_, authParam := client.Extension("AUTH")
		auth := selectSMTPAuth(strings.TrimSpace(cfg.Username), cfg.Password, host, authParam)
		if err := client.Auth(auth); err != nil {
			return err
		}
	}

	if err := client.Mail(cleanFrom); err != nil {
		return err
	}
	if err := client.Rcpt(cleanTo); err != nil {
		return err
	}

	w, err := client.Data()
	if err != nil {
		return err
	}

	var msg bytes.Buffer
	encodedSubject := mime.QEncoding.Encode("UTF-8", subject)
	msg.WriteString("From: " + cleanFrom + "\r\n")
	msg.WriteString("To: " + cleanTo + "\r\n")
	msg.WriteString("Subject: " + encodedSubject + "\r\n")
	msg.WriteString("Date: " + time.Now().UTC().Format(time.RFC1123Z) + "\r\n")
	msg.WriteString("MIME-Version: 1.0\r\n")

	normalizedText := strings.ReplaceAll(body, "\r\n", "\n")
	if strings.TrimSpace(htmlBody) == "" {
		msg.WriteString("Content-Type: text/plain; charset=UTF-8\r\n\r\n")
		msg.WriteString(normalizedText)
		msg.WriteString("\r\n")
	} else {
		mw := multipart.NewWriter(&msg)
		msg.WriteString("Content-Type: multipart/alternative; boundary=\"" + mw.Boundary() + "\"\r\n\r\n")

		textHdr := textproto.MIMEHeader{}
		textHdr.Set("Content-Type", "text/plain; charset=UTF-8")
		textHdr.Set("Content-Transfer-Encoding", "quoted-printable")
		textPart, pErr := mw.CreatePart(textHdr)
		if pErr != nil {
			_ = w.Close()
			return pErr
		}
		qpw := quotedprintable.NewWriter(textPart)
		_, _ = qpw.Write([]byte(normalizedText))
		_ = qpw.Close()

		htmlHdr := textproto.MIMEHeader{}
		htmlHdr.Set("Content-Type", "text/html; charset=UTF-8")
		htmlHdr.Set("Content-Transfer-Encoding", "quoted-printable")
		htmlPart, hErr := mw.CreatePart(htmlHdr)
		if hErr != nil {
			_ = w.Close()
			return hErr
		}
		qph := quotedprintable.NewWriter(htmlPart)
		_, _ = qph.Write([]byte(strings.ReplaceAll(htmlBody, "\r\n", "\n")))
		_ = qph.Close()
		_ = mw.Close()
	}

	if _, err := w.Write(msg.Bytes()); err != nil {
		_ = w.Close()
		return err
	}
	if err := w.Close(); err != nil {
		return err
	}
	return client.Quit()
}
