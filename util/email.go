package util

import (
	"bytes"
	"crypto/tls"
	"errors"
	"fmt"
	"mime"
	"net"
	"net/mail"
	"net/smtp"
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

// SendSMTPMail delivers a plain-text UTF-8 email using SafeDialControl and TLS 1.2+.
func SendSMTPMail(cfg SMTPSettings, to, subject, body string) error {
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
	msg.WriteString("Content-Type: text/plain; charset=UTF-8\r\n\r\n")
	msg.WriteString(strings.ReplaceAll(body, "\r\n", "\n"))
	msg.WriteString("\r\n")

	if _, err := w.Write(msg.Bytes()); err != nil {
		_ = w.Close()
		return err
	}
	if err := w.Close(); err != nil {
		return err
	}
	return client.Quit()
}
