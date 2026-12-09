package util

import (
	"bufio"
	"encoding/base64"
	"net"
	"net/smtp"
	"strings"
	"testing"
)

func TestSMTPLoginAuthAgainstOutlookStyleServer(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("Listen: %v", err)
	}
	defer ln.Close()

	var gotUser, gotPass, gotData string
	errCh := make(chan error, 1)
	go func() {
		conn, acceptErr := ln.Accept()
		if acceptErr != nil {
			errCh <- acceptErr
			return
		}
		defer conn.Close()

		r := bufio.NewReader(conn)
		writeLine := func(s string) {
			_, _ = conn.Write([]byte(s + "\r\n"))
		}

		writeLine("220 mock-outlook.example.com ESMTP ready")
		for {
			line, readErr := r.ReadString('\n')
			if readErr != nil {
				errCh <- readErr
				return
			}
			line = strings.TrimRight(line, "\r\n")
			switch {
			case strings.HasPrefix(line, "EHLO "):
				writeLine("250-mock-outlook.example.com")
				writeLine("250 AUTH LOGIN XOAUTH2")
			case line == "AUTH LOGIN":
				writeLine("334 " + base64.StdEncoding.EncodeToString([]byte("Username:")))
				uLine, _ := r.ReadString('\n')
				uBytes, _ := base64.StdEncoding.DecodeString(strings.TrimSpace(uLine))
				gotUser = string(uBytes)

				writeLine("334 " + base64.StdEncoding.EncodeToString([]byte("Password:")))
				pLine, _ := r.ReadString('\n')
				pBytes, _ := base64.StdEncoding.DecodeString(strings.TrimSpace(pLine))
				gotPass = string(pBytes)

				writeLine("235 2.7.0 Authentication successful")
			case strings.HasPrefix(line, "MAIL FROM:"):
				writeLine("250 OK")
			case strings.HasPrefix(line, "RCPT TO:"):
				writeLine("250 OK")
			case line == "DATA":
				writeLine("354 End data with <CR><LF>.<CR><LF>")
				var sb strings.Builder
				for {
					dataLine, dErr := r.ReadString('\n')
					if dErr != nil {
						errCh <- dErr
						return
					}
					if strings.TrimRight(dataLine, "\r\n") == "." {
						break
					}
					sb.WriteString(dataLine)
				}
				gotData = sb.String()
				writeLine("250 OK queued")
			case line == "QUIT":
				writeLine("221 Bye")
				errCh <- nil
				return
			default:
				writeLine("504 5.7.4 Unrecognized command: " + line)
			}
		}
	}()

	tcpAddr := ln.Addr().(*net.TCPAddr)
	sendErr := SendSMTPMail(SMTPSettings{
		Host:     "127.0.0.1",
		Port:     tcpAddr.Port,
		Username: "hong98@outlook.com",
		Password: "app-password-123",
		From:     "hong98@outlook.com",
		TLSMode:  "none",
	}, "recovery@cui.vn", "Test Subject", "Hello 2FA recovery")
	if sendErr != nil {
		t.Fatalf("SendSMTPMail failed: %v", sendErr)
	}
	if srvErr := <-errCh; srvErr != nil {
		t.Fatalf("mock SMTP server error: %v", srvErr)
	}
	if gotUser != "hong98@outlook.com" || gotPass != "app-password-123" {
		t.Fatalf("unexpected LOGIN credentials: user=%q pass=%q", gotUser, gotPass)
	}
	if !strings.Contains(gotData, "Hello 2FA recovery") {
		t.Fatalf("expected body in DATA, got %q", gotData)
	}

	// Non-localhost without TLS must refuse LOGIN password transmission
	auth := &smtpLoginAuth{username: "u", password: "p"}
	if _, _, err := auth.Start(&smtp.ServerInfo{Name: "smtp.office365.com", TLS: false}); err == nil {
		t.Fatal("expected unencrypted non-localhost SMTP LOGIN to be refused")
	}

	// HTML template must escape XSS payloads
	htmlOut := BuildRecoveryEmailHTML("<script>alert(1)</script>", "12345678", "10 phút")
	if strings.Contains(htmlOut, "<script>") || !strings.Contains(htmlOut, "&lt;script&gt;alert(1)&lt;/script&gt;") || !strings.Contains(htmlOut, "12345678") {
		t.Fatalf("unexpected recovery HTML escaping/output")
	}
	testHTML := BuildTestEmailHTML("a@cui.vn", "smtp.office365.com", "starttls")
	if !strings.Contains(testHTML, "smtp.office365.com") || !strings.Contains(testHTML, "STARTTLS") {
		t.Fatalf("unexpected test email HTML output")
	}
}
