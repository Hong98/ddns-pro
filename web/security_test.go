package web

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Hong98/ddns-pro/config"
	"github.com/Hong98/ddns-pro/dns"
	"github.com/Hong98/ddns-pro/util"
)

func TestShouldAllowWanOnInit(t *testing.T) {
	tests := []struct {
		name       string
		remoteAddr string
		host       string
		referer    string
		want       bool
	}{
		{"LAN with empty referer stays LAN-only", "192.168.1.5:12345", "192.168.1.10:9876", "", false},
		{"LAN with LAN referer stays LAN-only", "192.168.1.5:12345", "192.168.1.10:9876", "http://192.168.1.10:9876/login", false},
		{"LAN with spoofed external referer stays LAN-only", "192.168.1.5:12345", "192.168.1.10:9876", "https://evil.example.com/login", false},
		{"LAN behind public reverse proxy referer allows WAN", "172.17.0.1:54321", "ddns.example.com", "https://ddns.example.com/login", true},
		{"Direct public WAN remoteAddr allows WAN", "203.0.113.10:54321", "203.0.113.10:9876", "", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/loginFunc", nil)
			req.RemoteAddr = tt.remoteAddr
			req.Host = tt.host
			if tt.referer != "" {
				req.Header.Set("Referer", tt.referer)
			}
			if got := shouldAllowWanOnInit(req); got != tt.want {
				t.Fatalf("shouldAllowWanOnInit() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestLoginSecurityAndLockout(t *testing.T) {
	t.Setenv(util.ConfigFilePathENV, filepath.Join(t.TempDir(), "conf.yaml"))
	ld.resetAll()
	t.Cleanup(ld.resetAll)

	hashed, err := util.HashPassword("Str0ng!Pass#2026")
	if err != nil {
		t.Fatalf("HashPassword: %v", err)
	}
	seed := config.Config{
		User: config.User{
			Username: "admin",
			Password: hashed,
		},
		NotAllowWanAccess: true,
		Lang:              "vi",
	}
	if err := seed.SaveConfig(); err != nil {
		t.Fatalf("SaveConfig: %v", err)
	}

	t.Run("successful login hides token from JSON and sets Lax cookie", func(t *testing.T) {
		body, _ := json.Marshal(map[string]string{
			"Username": "admin",
			"Password": "Str0ng!Pass#2026",
		})
		req := httptest.NewRequest(http.MethodPost, "/loginFunc", bytes.NewReader(body))
		req.RemoteAddr = "127.0.0.1:9999"
		rec := httptest.NewRecorder()
		RequirePost(LoginFunc)(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200", rec.Code)
		}
		var res Result
		if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
			t.Fatalf("decode JSON: %v", err)
		}
		if res.Code != http.StatusOK || res.Data != nil {
			t.Fatalf("expected Code=200 and Data=nil, got %+v", res)
		}
		cookies := rec.Result().Cookies()
		if len(cookies) != 1 || !cookies[0].HttpOnly || cookies[0].SameSite != http.SameSiteLaxMode {
			t.Fatalf("expected HttpOnly SameSite=Lax cookie, got %+v", cookies)
		}
		if got := rec.Header().Get("X-Frame-Options"); got != "DENY" {
			t.Fatalf("X-Frame-Options = %q, want DENY", got)
		}
	})

	t.Run("rejects oversized body and hides raw JSON decode error", func(t *testing.T) {
		oversized := strings.Repeat("a", maxJSONBodyBytes+128)
		req := httptest.NewRequest(http.MethodPost, "/loginFunc", strings.NewReader(`{"Username":"`+oversized+`"}`))
		req.RemoteAddr = "127.0.0.1:9999"
		rec := httptest.NewRecorder()
		RequirePost(LoginFunc)(rec, req)

		var res Result
		if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
			t.Fatalf("decode JSON: %v", err)
		}
		if res.Code == http.StatusOK || strings.Contains(res.Msg, "http: request body too large") {
			t.Fatalf("expected generic error for oversized JSON body, got %+v", res)
		}
	})

	t.Run("lockout blocks attacker IP after 5 failed attempts without locking other IPs", func(t *testing.T) {
		ld.resetAll()
		now := time.Now()
		attackerIP := "203.0.113.50"
		adminIP := "192.168.1.20"
		for i := 0; i < 5; i++ {
			if ld.isLocked(attackerIP, now) {
				t.Fatalf("unexpected lock before 5 failures at %d", i)
			}
			ld.recordFailure(attackerIP, now)
		}
		if !ld.isLocked(attackerIP, now.Add(10*time.Minute)) {
			t.Fatal("expected attacker IP to remain locked within 30 minutes")
		}
		if ld.isLocked(adminIP, now.Add(10*time.Minute)) {
			t.Fatal("expected admin IP not to be locked out by attacker IP failures")
		}
		if ld.isLocked(attackerIP, now.Add(loginFailLockDuration+time.Second)) {
			t.Fatal("expected lock to expire after 30 minutes")
		}
	})
}

func TestCSRFAndMethodEnforcement(t *testing.T) {
	t.Setenv(util.ConfigFilePathENV, filepath.Join(t.TempDir(), "conf.yaml"))
	seed := config.Config{
		User: config.User{
			Username: "admin",
			Password: "$2a$10$abcdefghijklmnopqrstuvABCDEFGHIJKLMNOPQRSTUVWXYZ01234",
		},
		NotAllowWanAccess: true,
		Lang:              "vi",
	}
	if err := seed.SaveConfig(); err != nil {
		t.Fatalf("SaveConfig: %v", err)
	}

	sessionCookie := &http.Cookie{
		Name:     cookieName,
		Value:    "session-secret-token",
		Path:     "/",
		Expires:  time.Now().Add(time.Hour),
		HttpOnly: true,
	}
	setSession(sessionCookie, "csrf-secret-token")
	t.Cleanup(func() {
		setSession(&http.Cookie{}, "")
	})

	handler := Auth(RequirePostCSRF(func(w http.ResponseWriter, r *http.Request) {
		returnOK(w, "ok", nil)
	}))

	t.Run("rejects GET request", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/save", nil)
		req.RemoteAddr = "127.0.0.1:1234"
		req.AddCookie(sessionCookie)
		rec := httptest.NewRecorder()
		handler(rec, req)
		if rec.Code != http.StatusMethodNotAllowed {
			t.Fatalf("status = %d, want 405", rec.Code)
		}
	})

	t.Run("rejects missing CSRF token", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/save", strings.NewReader("{}"))
		req.RemoteAddr = "127.0.0.1:1234"
		req.AddCookie(sessionCookie)
		rec := httptest.NewRecorder()
		handler(rec, req)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("status = %d, want 403", rec.Code)
		}
	})

	t.Run("rejects cross-site Sec-Fetch-Site", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/save", strings.NewReader("{}"))
		req.RemoteAddr = "127.0.0.1:1234"
		req.AddCookie(sessionCookie)
		req.Header.Set("X-CSRF-Token", "csrf-secret-token")
		req.Header.Set("Sec-Fetch-Site", "cross-site")
		rec := httptest.NewRecorder()
		handler(rec, req)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("status = %d, want 403", rec.Code)
		}
	})

	t.Run("rejects mismatched Origin", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:9876/save", strings.NewReader("{}"))
		req.Host = "127.0.0.1:9876"
		req.RemoteAddr = "127.0.0.1:1234"
		req.AddCookie(sessionCookie)
		req.Header.Set("X-CSRF-Token", "csrf-secret-token")
		req.Header.Set("Origin", "https://evil.example.com")
		rec := httptest.NewRecorder()
		handler(rec, req)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("status = %d, want 403", rec.Code)
		}
	})

	t.Run("allows same-origin POST with valid CSRF token", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:9876/save", strings.NewReader("{}"))
		req.Host = "127.0.0.1:9876"
		req.RemoteAddr = "127.0.0.1:1234"
		req.AddCookie(sessionCookie)
		req.Header.Set("X-CSRF-Token", "csrf-secret-token")
		req.Header.Set("Origin", "http://127.0.0.1:9876")
		rec := httptest.NewRecorder()
		handler(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200", rec.Code)
		}
		if got := rec.Header().Get("X-Content-Type-Options"); got != "nosniff" {
			t.Fatalf("X-Content-Type-Options = %q, want nosniff", got)
		}
	})
}

func TestMemoryLogsConcurrency(t *testing.T) {
	logs := &MemoryLogs{MaxNum: 50}
	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 50; j++ {
				_, _ = logs.Write([]byte("line\n"))
				_ = logs.snapshot()
				if j%10 == 0 {
					logs.clear()
				}
			}
		}()
	}
	wg.Wait()
}

func TestWritingRendersCSRFMetaAndSafeLogoutButton(t *testing.T) {
	t.Setenv(util.ConfigFilePathENV, filepath.Join(t.TempDir(), "conf.yaml"))
	seed := config.Config{
		User: config.User{
			Username: "admin",
			Password: "$2a$10$abcdefghijklmnopqrstuvABCDEFGHIJKLMNOPQRSTUVWXYZ01234",
		},
		NotAllowWanAccess: true,
		Lang:              "vi",
	}
	_ = seed.SaveConfig()

	sessionCookie := &http.Cookie{
		Name:     cookieName,
		Value:    "session-secret-token",
		Path:     "/",
		Expires:  time.Now().Add(time.Hour),
		HttpOnly: true,
	}
	setSession(sessionCookie, "csrf-token-abc")
	t.Cleanup(func() { setSession(&http.Cookie{}, "") })

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.RemoteAddr = "127.0.0.1:1234"
	req.AddCookie(sessionCookie)
	rec := httptest.NewRecorder()
	Auth(Writing)(rec, req)

	body := rec.Body.String()
	if !strings.Contains(body, `<meta name="csrf-token" content="csrf-token-abc">`) {
		t.Fatal("expected csrf-token meta tag in rendered writing.html")
	}
	if strings.Contains(body, `href="./logout"`) || !strings.Contains(body, `id="logoutBtn"`) {
		t.Fatal("expected logout control to use POST button #logoutBtn instead of GET anchor")
	}
}

func TestWanBlockingBehindDockerBridgeOrProxy(t *testing.T) {
	t.Setenv(util.ConfigFilePathENV, filepath.Join(t.TempDir(), "conf.yaml"))
	seed := config.Config{
		User: config.User{
			Username: "admin",
			Password: "$2a$10$abcdefghijklmnopqrstuvABCDEFGHIJKLMNOPQRSTUVWXYZ01234",
		},
		NotAllowWanAccess: true,
		Lang:              "vi",
	}
	_ = seed.SaveConfig()

	req := httptest.NewRequest(http.MethodGet, "/login", nil)
	req.RemoteAddr = "172.17.0.1:45678"
	req.Header.Set("X-Forwarded-For", "198.51.100.25")
	rec := httptest.NewRecorder()
	AuthAssert(Login)(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 when forwarded WAN client hits Docker bridge with NotAllowWanAccess=true, got %d", rec.Code)
	}
	if csp := rec.Header().Get("Content-Security-Policy"); csp == "" {
		t.Fatal("expected Content-Security-Policy header to be set")
	}
}

func TestSaveRotatesSessionOnPasswordChange(t *testing.T) {
	t.Setenv(util.ConfigFilePathENV, filepath.Join(t.TempDir(), "conf.yaml"))
	hashed, err := util.HashPassword("Str0ng!OldPass#2026")
	if err != nil {
		t.Fatalf("HashPassword: %v", err)
	}
	seed := config.Config{
		User: config.User{
			Username: "admin",
			Password: hashed,
		},
		NotAllowWanAccess: true,
		Lang:              "vi",
	}
	if err := seed.SaveConfig(); err != nil {
		t.Fatalf("SaveConfig: %v", err)
	}

	oldCookie := &http.Cookie{
		Name:     cookieName,
		Value:    "old-session-token",
		Path:     "/",
		Expires:  time.Now().Add(time.Hour),
		HttpOnly: true,
	}
	setSession(oldCookie, "old-csrf-token")
	t.Cleanup(func() { setSession(&http.Cookie{}, "") })

	payload, _ := json.Marshal(map[string]interface{}{
		"Username":          "admin",
		"Password":          "N3w!Str0ngPass#2026",
		"NotAllowWanAccess": true,
		"Lang":              "vi",
		"DnsConf":           []dnsConf4JS{},
	})
	req := httptest.NewRequest(http.MethodPost, "/save", bytes.NewReader(payload))
	req.RemoteAddr = "127.0.0.1:1234"
	req.AddCookie(oldCookie)
	req.Header.Set("X-CSRF-Token", "old-csrf-token")
	rec := httptest.NewRecorder()
	Auth(RequirePostCSRF(Save))(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	var resp map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	if resp["result"] != "ok" || resp["csrfToken"] == "" || resp["csrfToken"] == "old-csrf-token" {
		t.Fatalf("expected new csrfToken after password change, got %+v", resp)
	}
	newToken, _, _ := getSessionSnapshot()
	if newToken == "" || newToken == "old-session-token" {
		t.Fatal("expected session token to rotate after password change")
	}
}

func TestSameSiteWithoutOriginRejectionAndReverseProxyOrigin(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "https://ddns.example.com/loginFunc", strings.NewReader("{}"))
	req.Header.Set("X-Forwarded-Proto", "https")
	req.Header.Set("Sec-Fetch-Site", "same-site")
	rec := httptest.NewRecorder()
	RequirePost(func(w http.ResponseWriter, r *http.Request) {
		returnOK(w, "ok", nil)
	})(rec, req)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected same-site POST without Origin to be rejected with 403, got %d", rec.Code)
	}
	if hsts := rec.Header().Get("Strict-Transport-Security"); hsts != "" {
		t.Fatalf("expected backend not to emit Strict-Transport-Security header, got %q", hsts)
	}

	proxyReq := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:9876/loginFunc", strings.NewReader("{}"))
	proxyReq.RemoteAddr = "172.17.0.1:44444"
	proxyReq.Host = "127.0.0.1:9876"
	proxyReq.Header.Set("X-Forwarded-Host", "ddns.example.com")
	proxyReq.Header.Set("Origin", "https://ddns.example.com")
	proxyRec := httptest.NewRecorder()
	RequirePost(func(w http.ResponseWriter, r *http.Request) {
		returnOK(w, "ok", nil)
	})(proxyRec, proxyReq)
	if proxyRec.Code != http.StatusOK {
		t.Fatalf("expected reverse-proxy Origin matching X-Forwarded-Host to be allowed, got %d", proxyRec.Code)
	}
}

func TestSaveRejectsCmdWhenDisabled(t *testing.T) {
	t.Setenv(util.ConfigFilePathENV, filepath.Join(t.TempDir(), "conf.yaml"))
	t.Setenv(config.DisableCmdENV, "1")
	hashed, _ := util.HashPassword("Str0ng!Pass#2026")
	seed := config.Config{
		User: config.User{
			Username: "admin",
			Password: hashed,
		},
		NotAllowWanAccess: true,
		Lang:              "vi",
	}
	_ = seed.SaveConfig()

	payload, _ := json.Marshal(map[string]interface{}{
		"Username":          "admin",
		"Password":          "",
		"NotAllowWanAccess": true,
		"Lang":              "vi",
		"DnsConf": []dnsConf4JS{
			{
				DnsName:     "cloudflare",
				Ipv4Enable:  true,
				Ipv4GetType: "cmd",
				Ipv4Cmd:     "echo 1.2.3.4",
				Ipv4Domains: "sub.example.com",
				Ipv6GetType: "netInterface",
			},
		},
	})
	req := httptest.NewRequest(http.MethodPost, "/save", bytes.NewReader(payload))
	res := checkAndSave(req)
	if res == "ok" {
		t.Fatal("expected checkAndSave to reject cmd getType when DDNS_DISABLE_CMD is enabled")
	}
}

func TestAuthClearsStaleClientCookieWithoutDroppingActiveSession(t *testing.T) {
	t.Setenv(util.ConfigFilePathENV, filepath.Join(t.TempDir(), "conf.yaml"))
	seed := config.Config{
		User: config.User{
			Username: "admin",
			Password: "$2a$10$abcdefghijklmnopqrstuvABCDEFGHIJKLMNOPQRSTUVWXYZ01234",
		},
		NotAllowWanAccess: true,
		Lang:              "vi",
	}
	_ = seed.SaveConfig()

	activeCookie := &http.Cookie{
		Name:     cookieName,
		Value:    "active-server-token",
		Path:     "/",
		Expires:  time.Now().Add(time.Hour),
		HttpOnly: true,
	}
	setSession(activeCookie, "active-csrf")
	t.Cleanup(func() { setSession(&http.Cookie{}, "") })

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.RemoteAddr = "127.0.0.1:1234"
	req.AddCookie(&http.Cookie{Name: cookieName, Value: "stale-old-token"})
	rec := httptest.NewRecorder()
	Auth(Writing)(rec, req)

	if rec.Code != http.StatusFound {
		t.Fatalf("status = %d, want 302", rec.Code)
	}
	cookies := rec.Result().Cookies()
	if len(cookies) != 1 || cookies[0].Name != cookieName || cookies[0].MaxAge != -1 {
		t.Fatalf("expected stale token cookie to be cleared via MaxAge=-1, got %+v", cookies)
	}
	serverToken, _, _ := getSessionSnapshot()
	if serverToken != "active-server-token" {
		t.Fatalf("expected active server session to stay intact, got %q", serverToken)
	}
}

func TestStrictCSPAnd2FALoginFlow(t *testing.T) {
	t.Setenv(util.ConfigFilePathENV, filepath.Join(t.TempDir(), "conf.yaml"))
	ld.resetAll()
	t.Cleanup(ld.resetAll)

	totpMu.Lock()
	pendingTOTPSecret = ""
	lastUsedTOTPStep = -1
	totpMu.Unlock()

	hashed, err := util.HashPassword("Str0ng!Pass#2026")
	if err != nil {
		t.Fatalf("HashPassword: %v", err)
	}
	seed := config.Config{
		User: config.User{
			Username: "admin",
			Password: hashed,
		},
		NotAllowWanAccess: true,
		Lang:              "vi",
	}
	if err := seed.SaveConfig(); err != nil {
		t.Fatalf("SaveConfig: %v", err)
	}

	// Strict CSP and HTML Content-Type check on login page (no 'unsafe-inline' in script-src, no UTF-8 BOM)
	loginRec := httptest.NewRecorder()
	loginReq := httptest.NewRequest(http.MethodGet, "/login", nil)
	loginReq.RemoteAddr = "127.0.0.1:1234"
	AuthAssert(Login)(loginRec, loginReq)
	csp := loginRec.Header().Get("Content-Security-Policy")
	if !strings.Contains(csp, "script-src 'self';") {
		t.Fatalf("expected strict script-src 'self' CSP, got %q", csp)
	}
	if ct := loginRec.Header().Get("Content-Type"); !strings.Contains(ct, "text/html") {
		t.Fatalf("expected login Content-Type text/html, got %q", ct)
	}
	if strings.HasPrefix(loginRec.Body.String(), "\xef\xbb\xbf") {
		t.Fatal("login response must not contain UTF-8 BOM")
	}

	// Log in without 2FA first
	sessionCookie := &http.Cookie{
		Name:     cookieName,
		Value:    "session-secret-token",
		Path:     "/",
		Expires:  time.Now().Add(time.Hour),
		HttpOnly: true,
	}
	setSession(sessionCookie, "csrf-token-2fa")
	t.Cleanup(func() { setSession(&http.Cookie{}, "") })

	// Verify Writing page sets explicit text/html Content-Type and has no UTF-8 BOM
	homeReq := httptest.NewRequest(http.MethodGet, "/", nil)
	homeReq.RemoteAddr = "127.0.0.1:1234"
	homeReq.AddCookie(sessionCookie)
	homeRec := httptest.NewRecorder()
	Auth(Writing)(homeRec, homeReq)
	if homeRec.Code != http.StatusOK {
		t.Fatalf("Writing status = %d", homeRec.Code)
	}
	if ct := homeRec.Header().Get("Content-Type"); !strings.Contains(ct, "text/html") {
		t.Fatalf("expected Writing Content-Type text/html, got %q", ct)
	}
	if !strings.HasPrefix(homeRec.Body.String(), "<!DOCTYPE html>") {
		t.Fatal("Writing response must start with <!DOCTYPE html> without UTF-8 BOM")
	}

	// 1. TOTPSetup
	setupReq := httptest.NewRequest(http.MethodPost, "/totpSetup", strings.NewReader("{}"))
	setupReq.RemoteAddr = "127.0.0.1:1234"
	setupReq.AddCookie(sessionCookie)
	setupReq.Header.Set("X-CSRF-Token", "csrf-token-2fa")
	setupRec := httptest.NewRecorder()
	Auth(RequirePostCSRF(TOTPSetup))(setupRec, setupReq)
	if setupRec.Code != http.StatusOK {
		t.Fatalf("TOTPSetup status = %d", setupRec.Code)
	}
	var setupRes struct {
		Code int               `json:"Code"`
		Data map[string]string `json:"Data"`
	}
	if err := json.Unmarshal(setupRec.Body.Bytes(), &setupRes); err != nil {
		t.Fatalf("decode TOTPSetup: %v", err)
	}
	secret := setupRes.Data["secret"]
	if secret == "" ||
		!strings.HasPrefix(setupRes.Data["otpauth"], "otpauth://totp/") ||
		!strings.HasPrefix(setupRes.Data["qrDataUri"], "data:image/png;base64,") {
		t.Fatalf("unexpected TOTPSetup response: %+v", setupRes)
	}

	// Find a valid code for current time
	var validCode string
	for i := 0; i <= 999999; i++ {
		cand := strings.ReplaceAll(strings.TrimSpace(
			func(n int) string {
				b := make([]byte, 6)
				for j := 5; j >= 0; j-- {
					b[j] = byte('0' + n%10)
					n /= 10
				}
				return string(b)
			}(i)), " ", "")
		if _, ok := util.VerifyTOTP(secret, cand, time.Now()); ok {
			validCode = cand
			break
		}
	}
	if validCode == "" {
		t.Fatal("failed to compute valid TOTP code")
	}

	// 2. TOTPEnable
	enableBody, _ := json.Marshal(map[string]string{"Code": validCode})
	enableReq := httptest.NewRequest(http.MethodPost, "/totpEnable", bytes.NewReader(enableBody))
	enableReq.RemoteAddr = "127.0.0.1:1234"
	enableReq.AddCookie(sessionCookie)
	enableReq.Header.Set("X-CSRF-Token", "csrf-token-2fa")
	enableRec := httptest.NewRecorder()
	Auth(RequirePostCSRF(TOTPEnable))(enableRec, enableReq)
	if enableRec.Code != http.StatusOK {
		t.Fatalf("TOTPEnable status = %d", enableRec.Code)
	}
	var enableRes struct {
		Code int               `json:"Code"`
		Data map[string]string `json:"Data"`
	}
	_ = json.Unmarshal(enableRec.Body.Bytes(), &enableRes)
	newCookies := enableRec.Result().Cookies()
	if len(newCookies) == 0 || enableRes.Data["csrfToken"] == "" {
		t.Fatalf("expected rotated session cookie and csrfToken after TOTPEnable")
	}

	// 2b. Re-calling TOTPSetup while 2FA is already enabled must be rejected
	reSetupReq := httptest.NewRequest(http.MethodPost, "/totpSetup", strings.NewReader("{}"))
	reSetupReq.RemoteAddr = "127.0.0.1:1234"
	reSetupReq.AddCookie(newCookies[0])
	reSetupReq.Header.Set("X-CSRF-Token", enableRes.Data["csrfToken"])
	reSetupRec := httptest.NewRecorder()
	Auth(RequirePostCSRF(TOTPSetup))(reSetupRec, reSetupReq)
	var reSetupRes Result
	_ = json.Unmarshal(reSetupRec.Body.Bytes(), &reSetupRes)
	if reSetupRes.Code == http.StatusOK {
		t.Fatal("expected TOTPSetup to be rejected when 2FA is already enabled")
	}

	// 3. LoginFunc without TOTPCode prompts totpRequired
	loginBody, _ := json.Marshal(map[string]string{"Username": "admin", "Password": "Str0ng!Pass#2026"})
	lReq1 := httptest.NewRequest(http.MethodPost, "/loginFunc", bytes.NewReader(loginBody))
	lReq1.RemoteAddr = "127.0.0.1:1234"
	lRec1 := httptest.NewRecorder()
	RequirePost(LoginFunc)(lRec1, lReq1)
	var lRes1 struct {
		Code int                    `json:"Code"`
		Data map[string]interface{} `json:"Data"`
	}
	if err := json.Unmarshal(lRec1.Body.Bytes(), &lRes1); err != nil {
		t.Fatalf("decode lRes1: %v", err)
	}
	if lRes1.Code != http.StatusUnauthorized || lRes1.Data["totpRequired"] != true {
		t.Fatalf("expected totpRequired=true with 401 Code, got %+v", lRes1)
	}

	// 4. Replay of the same TOTP code used during enrollment must be rejected
	replayBody, _ := json.Marshal(map[string]string{"Username": "admin", "Password": "Str0ng!Pass#2026", "TOTPCode": validCode})
	lReq2 := httptest.NewRequest(http.MethodPost, "/loginFunc", bytes.NewReader(replayBody))
	lReq2.RemoteAddr = "127.0.0.1:1234"
	lRec2 := httptest.NewRecorder()
	RequirePost(LoginFunc)(lRec2, lReq2)
	var lRes2 Result
	_ = json.Unmarshal(lRec2.Body.Bytes(), &lRes2)
	if lRes2.Code == http.StatusOK {
		t.Fatal("expected replayed TOTP code to be rejected")
	}

	// 5. Reset lastUsedTOTPStep to simulate next time window and verify login succeeds
	totpMu.Lock()
	lastUsedTOTPStep = -1
	totpMu.Unlock()
	lReq3 := httptest.NewRequest(http.MethodPost, "/loginFunc", bytes.NewReader(replayBody))
	lReq3.RemoteAddr = "127.0.0.1:1234"
	lRec3 := httptest.NewRecorder()
	RequirePost(LoginFunc)(lRec3, lReq3)
	var lRes3 Result
	_ = json.Unmarshal(lRec3.Body.Bytes(), &lRes3)
	if lRes3.Code != http.StatusOK {
		t.Fatalf("expected login with valid TOTP code to succeed, got %+v", lRes3)
	}
}

func extractDigitsFromEmailBody(body string) string {
	for _, line := range strings.Split(body, "\n") {
		trimmed := strings.TrimSpace(line)
		if len(trimmed) == 8 {
			allDigits := true
			for i := 0; i < 8; i++ {
				if trimmed[i] < '0' || trimmed[i] > '9' {
					allDigits = false
					break
				}
			}
			if allDigits {
				return trimmed
			}
		}
	}
	return ""
}

func TestTOTPEmailRecoveryFlow(t *testing.T) {
	t.Setenv(util.ConfigFilePathENV, filepath.Join(t.TempDir(), "conf.yaml"))
	ld.resetAll()
	clearRecoveryState()
	clearPendingTOTP()
	totpMu.Lock()
	recoveryCooldownUntil = time.Time{}
	lastUsedTOTPStep = -1
	totpMu.Unlock()
	t.Cleanup(func() {
		ld.resetAll()
		clearRecoveryState()
		clearPendingTOTP()
		totpMu.Lock()
		recoveryCooldownUntil = time.Time{}
		lastUsedTOTPStep = -1
		totpMu.Unlock()
	})

	secret, err := util.GenerateTOTPSecret()
	if err != nil {
		t.Fatalf("GenerateTOTPSecret: %v", err)
	}
	hashed, err := util.HashPassword("Str0ng!Pass#2026")
	if err != nil {
		t.Fatalf("HashPassword: %v", err)
	}
	seed := config.Config{
		User: config.User{
			Username:    "admin",
			Password:    hashed,
			Email:       "recovery@cui.vn",
			TOTPEnabled: true,
			TOTPSecret:  secret,
		},
		SMTP: config.SMTPConfig{
			Host:     "smtp.example.com",
			Port:     587,
			Username: "noreply@cui.vn",
			Password: "smtp-password",
			From:     "noreply@cui.vn",
			TLSMode:  "starttls",
		},
		NotAllowWanAccess: true,
		Lang:              "vi",
	}
	if err := seed.SaveConfig(); err != nil {
		t.Fatalf("SaveConfig: %v", err)
	}

	origSender := sendSMTPEmail
	var sentCode string
	sendSMTPEmail = func(cfg util.SMTPSettings, to, subject, body, htmlBody string) error {
		if to != "recovery@cui.vn" {
			t.Fatalf("unexpected recovery recipient: %s", to)
		}
		if !strings.Contains(htmlBody, "DDNS-PRO Security") {
			t.Fatalf("expected branded HTML body in recovery email")
		}
		sentCode = extractDigitsFromEmailBody(body)
		return nil
	}
	t.Cleanup(func() { sendSMTPEmail = origSender })

	// 1. Wrong password cannot trigger recovery email
	badSendBody, _ := json.Marshal(map[string]string{"Username": "admin", "Password": "WrongPassword!"})
	badSendReq := httptest.NewRequest(http.MethodPost, "/totpRecoverySend", bytes.NewReader(badSendBody))
	badSendReq.RemoteAddr = "127.0.0.1:1234"
	badSendRec := httptest.NewRecorder()
	RequirePost(TOTPRecoverySend)(badSendRec, badSendReq)
	var badSendRes Result
	_ = json.Unmarshal(badSendRec.Body.Bytes(), &badSendRes)
	if badSendRes.Code == http.StatusOK || sentCode != "" {
		t.Fatal("wrong password must not trigger recovery email")
	}

	// 2. Valid credentials send 8-digit recovery code and enforce cooldown
	sendBody, _ := json.Marshal(map[string]string{"Username": "admin", "Password": "Str0ng!Pass#2026"})
	sendReq := httptest.NewRequest(http.MethodPost, "/totpRecoverySend", bytes.NewReader(sendBody))
	sendReq.RemoteAddr = "127.0.0.1:1234"
	sendRec := httptest.NewRecorder()
	RequirePost(TOTPRecoverySend)(sendRec, sendReq)
	var sendRes Result
	_ = json.Unmarshal(sendRec.Body.Bytes(), &sendRes)
	if sendRes.Code != http.StatusOK || len(sentCode) != 8 {
		t.Fatalf("expected recovery email with 8-digit code, got code=%d sent=%q", sendRes.Code, sentCode)
	}

	// Cooldown blocks immediate second send
	cooldownReq := httptest.NewRequest(http.MethodPost, "/totpRecoverySend", bytes.NewReader(sendBody))
	cooldownReq.RemoteAddr = "127.0.0.1:1234"
	cooldownRec := httptest.NewRecorder()
	RequirePost(TOTPRecoverySend)(cooldownRec, cooldownReq)
	var cooldownRes Result
	_ = json.Unmarshal(cooldownRec.Body.Bytes(), &cooldownRes)
	if cooldownRes.Code == http.StatusOK {
		t.Fatal("expected cooldown to block immediate recovery resend")
	}

	// 3. Rekey recovery flow disables old 2FA and returns new QR + CSRF
	rekeyBody, _ := json.Marshal(map[string]string{
		"Username":     "admin",
		"Password":     "Str0ng!Pass#2026",
		"RecoveryCode": sentCode,
		"Action":       "rekey",
	})
	rekeyReq := httptest.NewRequest(http.MethodPost, "/totpRecoveryVerify", bytes.NewReader(rekeyBody))
	rekeyReq.RemoteAddr = "127.0.0.1:1234"
	rekeyRec := httptest.NewRecorder()
	RequirePost(TOTPRecoveryVerify)(rekeyRec, rekeyReq)
	var rekeyRes struct {
		Code int               `json:"Code"`
		Data map[string]string `json:"Data"`
	}
	_ = json.Unmarshal(rekeyRec.Body.Bytes(), &rekeyRes)
	if rekeyRes.Code != http.StatusOK || rekeyRes.Data["action"] != "rekey" ||
		!strings.HasPrefix(rekeyRes.Data["qrDataUri"], "data:image/png;base64,") ||
		rekeyRes.Data["csrfToken"] == "" {
		t.Fatalf("unexpected rekey recovery response: %+v", rekeyRes)
	}

	// Same recovery code is single-use and cannot be replayed
	replayReq := httptest.NewRequest(http.MethodPost, "/totpRecoveryVerify", bytes.NewReader(rekeyBody))
	replayReq.RemoteAddr = "127.0.0.1:1234"
	replayRec := httptest.NewRecorder()
	RequirePost(TOTPRecoveryVerify)(replayRec, replayReq)
	var replayRes Result
	_ = json.Unmarshal(replayRec.Body.Bytes(), &replayRes)
	if replayRes.Code == http.StatusOK {
		t.Fatal("recovery code must be single-use")
	}

	// Config on disk has 2FA disabled until user confirms the new QR code
	confAfter, err := config.GetConfigCached()
	if err != nil || confAfter.TOTPEnabled {
		t.Fatalf("expected TOTPEnabled=false after recovery consume, got err=%v enabled=%v", err, confAfter.TOTPEnabled)
	}
}

func findValidTOTPCodeForSecret(t *testing.T, secret string) string {
	t.Helper()
	now := time.Now()
	for i := 0; i <= 999999; i++ {
		b := [6]byte{}
		n := i
		for j := 5; j >= 0; j-- {
			b[j] = byte('0' + n%10)
			n /= 10
		}
		cand := string(b[:])
		if _, ok := util.VerifyTOTP(secret, cand, now); ok {
			return cand
		}
	}
	t.Fatal("failed to find valid TOTP code")
	return ""
}

func TestEndToEndHTTPServerFlow(t *testing.T) {
	dir := t.TempDir()
	confPath := filepath.Join(dir, "conf.yaml")
	t.Setenv(util.ConfigFilePathENV, confPath)
	ld.resetAll()
	clearRecoveryState()
	clearPendingTOTP()
	totpMu.Lock()
	recoveryCooldownUntil = time.Time{}
	lastUsedTOTPStep = -1
	totpMu.Unlock()

	origSender := sendSMTPEmail
	origSaveTrigger := triggerDnsUpdateAfterSave
	triggerDnsUpdateAfterSave = func(_, _ []config.DnsConfig) {}
	var lastRecoveryCode string
	var lastTestPassword string
	sendSMTPEmail = func(cfg util.SMTPSettings, to, subject, body, htmlBody string) error {
		lastTestPassword = cfg.Password
		if !strings.Contains(htmlBody, "DDNS-PRO") {
			t.Fatalf("expected branded HTML email body")
		}
		if code := extractDigitsFromEmailBody(body); code != "" {
			lastRecoveryCode = code
		}
		return nil
	}
	t.Cleanup(func() {
		sendSMTPEmail = origSender
		triggerDnsUpdateAfterSave = origSaveTrigger
		ld.resetAll()
		clearRecoveryState()
		clearPendingTOTP()
		setSession(&http.Cookie{}, "")
	})

	hashed, err := util.HashPassword("Str0ng!Pass#2026")
	if err != nil {
		t.Fatalf("HashPassword: %v", err)
	}
	seed := config.Config{
		User: config.User{
			Username: "admin",
			Password: hashed,
		},
		NotAllowWanAccess: true,
		Lang:              "vi",
	}
	if err := seed.SaveConfig(); err != nil {
		t.Fatalf("SaveConfig: %v", err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/login", AuthAssert(Login))
	mux.HandleFunc("/loginFunc", AuthAssert(RequirePost(LoginFunc)))
	mux.HandleFunc("/totpRecoverySend", AuthAssert(RequirePost(TOTPRecoverySend)))
	mux.HandleFunc("/totpRecoveryVerify", AuthAssert(RequirePost(TOTPRecoveryVerify)))
	mux.HandleFunc("/", Auth(Writing))
	mux.HandleFunc("/save", Auth(RequirePostCSRF(Save)))
	mux.HandleFunc("/emailTest", Auth(RequirePostCSRF(EmailTest)))
	mux.HandleFunc("/totpSetup", Auth(RequirePostCSRF(TOTPSetup)))
	mux.HandleFunc("/totpEnable", Auth(RequirePostCSRF(TOTPEnable)))
	mux.HandleFunc("/logout", Auth(RequirePostCSRF(Logout)))

	srv := httptest.NewServer(mux)
	defer srv.Close()

	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatalf("cookiejar: %v", err)
	}
	client := &http.Client{
		Jar: jar,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}

	// Unauthenticated GET / redirects to ./login
	unauthResp, err := client.Get(srv.URL + "/")
	if err != nil {
		t.Fatalf("unauth GET /: %v", err)
	}
	unauthResp.Body.Close()
	if unauthResp.StatusCode != http.StatusFound {
		t.Fatalf("unauth GET / status = %d, want 302", unauthResp.StatusCode)
	}

	// Login via /loginFunc
	loginPayload, _ := json.Marshal(map[string]string{"Username": "admin", "Password": "Str0ng!Pass#2026"})
	loginReq, _ := http.NewRequest(http.MethodPost, srv.URL+"/loginFunc", bytes.NewReader(loginPayload))
	loginReq.Header.Set("Content-Type", "application/json")
	loginResp, err := client.Do(loginReq)
	if err != nil {
		t.Fatalf("POST /loginFunc: %v", err)
	}
	loginResp.Body.Close()
	if loginResp.StatusCode != http.StatusOK {
		t.Fatalf("POST /loginFunc status = %d", loginResp.StatusCode)
	}

	// Authenticated GET / renders HTML with text/html, CSP, Permissions-Policy, and no BOM
	homeResp, err := client.Get(srv.URL + "/")
	if err != nil {
		t.Fatalf("GET /: %v", err)
	}
	homeBytes, _ := io.ReadAll(homeResp.Body)
	homeResp.Body.Close()
	homeHTML := string(homeBytes)
	if homeResp.StatusCode != http.StatusOK || !strings.Contains(homeResp.Header.Get("Content-Type"), "text/html") {
		t.Fatalf("GET / status=%d content-type=%q", homeResp.StatusCode, homeResp.Header.Get("Content-Type"))
	}
	if homeResp.Header.Get("Permissions-Policy") == "" || !strings.Contains(homeResp.Header.Get("Content-Security-Policy"), "script-src 'self';") {
		t.Fatalf("missing expected security headers on GET /: %+v", homeResp.Header)
	}
	if !strings.HasPrefix(homeHTML, "<!DOCTYPE html>") {
		t.Fatal("GET / HTML must start cleanly with <!DOCTYPE html>")
	}
	csrfMatch := regexp.MustCompile(`<meta name="csrf-token" content="([^"]+)"`).FindStringSubmatch(homeHTML)
	if len(csrfMatch) < 2 {
		t.Fatal("failed to locate csrf-token meta on GET /")
	}
	csrf := csrfMatch[1]

	// Save email & SMTP config via POST /save
	saveBody, _ := json.Marshal(map[string]interface{}{
		"Username":          "admin",
		"Email":             "recovery@cui.vn",
		"SMTPHost":          "smtp.example.com",
		"SMTPPort":          587,
		"SMTPUsername":      "noreply@cui.vn",
		"SMTPPassword":      "super-smtp-pass",
		"SMTPFrom":          "noreply@cui.vn",
		"SMTPTLSMode":       "starttls",
		"NotAllowWanAccess": true,
		"Lang":              "vi",
		"DnsConf":           []interface{}{},
	})
	saveReq, _ := http.NewRequest(http.MethodPost, srv.URL+"/save", bytes.NewReader(saveBody))
	saveReq.Header.Set("Content-Type", "application/json")
	saveReq.Header.Set("X-CSRF-Token", csrf)
	saveResp, err := client.Do(saveReq)
	if err != nil {
		t.Fatalf("POST /save: %v", err)
	}
	saveResp.Body.Close()
	if saveResp.StatusCode != http.StatusOK {
		t.Fatalf("POST /save status = %d", saveResp.StatusCode)
	}

	// Verify GET / does not expose SMTPPassword, and EmailTest with blank password uses saved SMTP password
	homeResp2, err := client.Get(srv.URL + "/")
	if err != nil {
		t.Fatalf("GET / after save: %v", err)
	}
	homeBytes2, _ := io.ReadAll(homeResp2.Body)
	homeResp2.Body.Close()
	if strings.Contains(string(homeBytes2), "super-smtp-pass") {
		t.Fatal("SMTP password leaked into GET / HTML")
	}

	rawYAML, _ := os.ReadFile(confPath)
	if strings.Contains(string(rawYAML), "super-smtp-pass") || strings.Contains(string(rawYAML), "recovery@cui.vn") {
		t.Fatal("Email or SMTP password stored in plaintext in YAML")
	}

	testEmailPayload, _ := json.Marshal(map[string]interface{}{
		"Email":        "recovery@cui.vn",
		"SMTPHost":     "smtp.example.com",
		"SMTPPort":     587,
		"SMTPUsername": "noreply@cui.vn",
		"SMTPPassword": "",
		"SMTPFrom":     "noreply@cui.vn",
		"SMTPTLSMode":  "starttls",
	})
	testEmailReq, _ := http.NewRequest(http.MethodPost, srv.URL+"/emailTest", bytes.NewReader(testEmailPayload))
	testEmailReq.Header.Set("Content-Type", "application/json")
	testEmailReq.Header.Set("X-CSRF-Token", csrf)
	testEmailResp, err := client.Do(testEmailReq)
	if err != nil {
		t.Fatalf("POST /emailTest: %v", err)
	}
	testEmailResp.Body.Close()
	if testEmailResp.StatusCode != http.StatusOK || lastTestPassword != "super-smtp-pass" {
		t.Fatalf("POST /emailTest status=%d pwd=%q", testEmailResp.StatusCode, lastTestPassword)
	}

	// Enroll 2FA (setup -> enable), then logout, recover via email rekey, enable new 2FA, and verify final logout
	setupReq, _ := http.NewRequest(http.MethodPost, srv.URL+"/totpSetup", strings.NewReader("{}"))
	setupReq.Header.Set("Content-Type", "application/json")
	setupReq.Header.Set("X-CSRF-Token", csrf)
	setupResp, _ := client.Do(setupReq)
	var setupJSON struct {
		Code int               `json:"Code"`
		Data map[string]string `json:"Data"`
	}
	_ = json.NewDecoder(setupResp.Body).Decode(&setupJSON)
	setupResp.Body.Close()
	if setupJSON.Code != http.StatusOK || setupJSON.Data["secret"] == "" {
		t.Fatalf("TOTPSetup over HTTP failed: %+v", setupJSON)
	}

	enableCode := findValidTOTPCodeForSecret(t, setupJSON.Data["secret"])
	enableBody, _ := json.Marshal(map[string]string{"Code": enableCode})
	enableReq, _ := http.NewRequest(http.MethodPost, srv.URL+"/totpEnable", bytes.NewReader(enableBody))
	enableReq.Header.Set("Content-Type", "application/json")
	enableReq.Header.Set("X-CSRF-Token", csrf)
	enableResp, _ := client.Do(enableReq)
	var enableJSON struct {
		Code int               `json:"Code"`
		Data map[string]string `json:"Data"`
	}
	_ = json.NewDecoder(enableResp.Body).Decode(&enableJSON)
	enableResp.Body.Close()
	csrf = enableJSON.Data["csrfToken"]

	logoutReq, _ := http.NewRequest(http.MethodPost, srv.URL+"/logout", strings.NewReader("{}"))
	logoutReq.Header.Set("Content-Type", "application/json")
	logoutReq.Header.Set("X-CSRF-Token", csrf)
	logoutResp, _ := client.Do(logoutReq)
	logoutResp.Body.Close()
	if logoutResp.StatusCode != http.StatusFound {
		t.Fatalf("POST /logout status = %d, want 302", logoutResp.StatusCode)
	}

	// Request recovery email and verify rekey
	recSendReq, _ := http.NewRequest(http.MethodPost, srv.URL+"/totpRecoverySend", bytes.NewReader(loginPayload))
	recSendReq.Header.Set("Content-Type", "application/json")
	recSendResp, _ := client.Do(recSendReq)
	recSendResp.Body.Close()
	if recSendResp.StatusCode != http.StatusOK || len(lastRecoveryCode) != 8 {
		t.Fatalf("POST /totpRecoverySend status=%d code=%q", recSendResp.StatusCode, lastRecoveryCode)
	}

	rekeyPayload, _ := json.Marshal(map[string]string{
		"Username":     "admin",
		"Password":     "Str0ng!Pass#2026",
		"RecoveryCode": lastRecoveryCode,
		"Action":       "rekey",
	})
	rekeyReq, _ := http.NewRequest(http.MethodPost, srv.URL+"/totpRecoveryVerify", bytes.NewReader(rekeyPayload))
	rekeyReq.Header.Set("Content-Type", "application/json")
	rekeyResp, _ := client.Do(rekeyReq)
	var rekeyJSON struct {
		Code int               `json:"Code"`
		Data map[string]string `json:"Data"`
	}
	_ = json.NewDecoder(rekeyResp.Body).Decode(&rekeyJSON)
	rekeyResp.Body.Close()
	if rekeyJSON.Code != http.StatusOK || rekeyJSON.Data["secret"] == "" || rekeyJSON.Data["csrfToken"] == "" {
		t.Fatalf("POST /totpRecoveryVerify failed: %+v", rekeyJSON)
	}

	// Confirm newly issued QR secret completes login session cleanly
	totpMu.Lock()
	lastUsedTOTPStep = -1
	totpMu.Unlock()
	newCode := findValidTOTPCodeForSecret(t, rekeyJSON.Data["secret"])
	reEnableBody, _ := json.Marshal(map[string]string{"Code": newCode})
	reEnableReq, _ := http.NewRequest(http.MethodPost, srv.URL+"/totpEnable", bytes.NewReader(reEnableBody))
	reEnableReq.Header.Set("Content-Type", "application/json")
	reEnableReq.Header.Set("X-CSRF-Token", rekeyJSON.Data["csrfToken"])
	reEnableResp, _ := client.Do(reEnableReq)
	reEnableResp.Body.Close()
	if reEnableResp.StatusCode != http.StatusOK {
		t.Fatalf("POST /totpEnable after recovery status = %d", reEnableResp.StatusCode)
	}

	// Verify session is now authenticated on GET /
	finalHome, err := client.Get(srv.URL + "/")
	if err != nil {
		t.Fatalf("final GET /: %v", err)
	}
	finalHome.Body.Close()
	if finalHome.StatusCode != http.StatusOK {
		t.Fatalf("final GET / status = %d, want 200", finalHome.StatusCode)
	}
}

func TestSessionPersistenceAcrossContainerRestart(t *testing.T) {
	dir := t.TempDir()
	confPath := filepath.Join(dir, "conf.yaml")
	t.Setenv(util.ConfigFilePathENV, confPath)
	ld.resetAll()
	setSession(&http.Cookie{}, "")
	t.Cleanup(func() {
		ld.resetAll()
		setSession(&http.Cookie{}, "")
	})

	hashed, err := util.HashPassword("Str0ng!Pass#2026")
	if err != nil {
		t.Fatalf("HashPassword: %v", err)
	}
	seed := config.Config{
		User: config.User{
			Username: "admin",
			Password: hashed,
		},
		NotAllowWanAccess: true,
		Lang:              "vi",
	}
	if err := seed.SaveConfig(); err != nil {
		t.Fatalf("SaveConfig: %v", err)
	}

	loginPayload, _ := json.Marshal(map[string]string{"Username": "admin", "Password": "Str0ng!Pass#2026"})
	loginReq := httptest.NewRequest(http.MethodPost, "/loginFunc", bytes.NewReader(loginPayload))
	loginReq.RemoteAddr = "127.0.0.1:1234"
	loginRec := httptest.NewRecorder()
	RequirePost(LoginFunc)(loginRec, loginReq)
	cookies := loginRec.Result().Cookies()
	if len(cookies) != 1 || cookies[0].Value == "" {
		t.Fatalf("expected login session cookie, got %+v", cookies)
	}
	origToken := cookies[0].Value

	sessBytes, err := os.ReadFile(filepath.Join(dir, ".ddns_pro_session"))
	if err != nil {
		t.Fatalf("expected persisted .ddns_pro_session file: %v", err)
	}
	if strings.Contains(string(sessBytes), origToken) {
		t.Fatal("persisted session token must be encrypted, not plaintext")
	}

	// Simulate container restart (wipe in-memory session state)
	sessionMu.Lock()
	cookieInSystem = &http.Cookie{}
	csrfTokenInSystem = ""
	sessionLoadedPath = ""
	sessionMu.Unlock()

	authReq := httptest.NewRequest(http.MethodGet, "/", nil)
	authReq.RemoteAddr = "127.0.0.1:1234"
	authReq.AddCookie(cookies[0])
	authRec := httptest.NewRecorder()
	Auth(Writing)(authRec, authReq)
	if authRec.Code != http.StatusOK {
		t.Fatalf("expected restored session after restart to return 200, got %d", authRec.Code)
	}

	// Explicit logout removes .ddns_pro_session and invalidates cookie even after restart
	_, _, csrf := getSessionSnapshot()
	logoutReq := httptest.NewRequest(http.MethodPost, "/logout", strings.NewReader("{}"))
	logoutReq.RemoteAddr = "127.0.0.1:1234"
	logoutReq.AddCookie(cookies[0])
	logoutReq.Header.Set("X-CSRF-Token", csrf)
	logoutRec := httptest.NewRecorder()
	Auth(RequirePostCSRF(Logout))(logoutRec, logoutReq)
	if logoutRec.Code != http.StatusFound {
		t.Fatalf("Logout status = %d, want 302", logoutRec.Code)
	}
	if _, statErr := os.Stat(filepath.Join(dir, ".ddns_pro_session")); !os.IsNotExist(statErr) {
		t.Fatalf("expected .ddns_pro_session to be deleted on logout, got %v", statErr)
	}
}

func TestSessionLifetimeAndSlidingRenewal(t *testing.T) {
	dir := t.TempDir()
	confPath := filepath.Join(dir, "conf.yaml")
	t.Setenv(util.ConfigFilePathENV, confPath)
	ld.resetAll()
	setSession(&http.Cookie{}, "")
	t.Cleanup(func() {
		ld.resetAll()
		setSession(&http.Cookie{}, "")
	})

	hashed, err := util.HashPassword("Str0ng!Pass#2026")
	if err != nil {
		t.Fatalf("HashPassword: %v", err)
	}
	// WAN access allowed (NotAllowWanAccess = false), no 2FA -> should get 7 days instead of 1 day
	seed := config.Config{
		User: config.User{
			Username: "admin",
			Password: hashed,
		},
		NotAllowWanAccess: false,
		Lang:              "vi",
	}
	if err := seed.SaveConfig(); err != nil {
		t.Fatalf("SaveConfig: %v", err)
	}

	loginPayload, _ := json.Marshal(map[string]string{"Username": "admin", "Password": "Str0ng!Pass#2026"})
	loginReq := httptest.NewRequest(http.MethodPost, "/loginFunc", bytes.NewReader(loginPayload))
	loginReq.RemoteAddr = "203.0.113.10:1234"
	loginRec := httptest.NewRecorder()
	RequirePost(LoginFunc)(loginRec, loginReq)
	cookies := loginRec.Result().Cookies()
	if len(cookies) != 1 {
		t.Fatalf("expected 1 cookie, got %d", len(cookies))
	}
	if remaining := time.Until(cookies[0].Expires); remaining < 6*24*time.Hour {
		t.Fatalf("expected WAN session TTL >= 6 days (7d), got %v", remaining)
	}

	// Simulate nearing expiration (< 3.5 days remaining) and verify Auth slides expiration forward
	nearExpiryCookie := &http.Cookie{
		Name:     cookieName,
		Value:    cookies[0].Value,
		Path:     "/",
		Expires:  time.Now().Add(24 * time.Hour),
		HttpOnly: true,
	}
	setSessionForUser(nearExpiryCookie, "csrf-slide", "admin")

	slideReq := httptest.NewRequest(http.MethodGet, "/", nil)
	slideReq.RemoteAddr = "203.0.113.10:1234"
	slideReq.AddCookie(nearExpiryCookie)
	slideRec := httptest.NewRecorder()
	Auth(Writing)(slideRec, slideReq)
	if slideRec.Code != http.StatusOK {
		t.Fatalf("Auth status = %d", slideRec.Code)
	}
	renewedCookies := slideRec.Result().Cookies()
	if len(renewedCookies) != 1 || time.Until(renewedCookies[0].Expires) < 6*24*time.Hour {
		t.Fatalf("expected sliding renewal cookie to ~7 days, got %+v", renewedCookies)
	}
}

func TestPublicIPEndpointAndLiveRefresh(t *testing.T) {
	dir := t.TempDir()
	confPath := filepath.Join(dir, "conf.yaml")
	t.Setenv(util.ConfigFilePathENV, confPath)

	ipSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("203.0.113.77"))
	}))
	defer ipSrv.Close()

	hashed, err := util.HashPassword("Str0ng!Pass#2026")
	if err != nil {
		t.Fatalf("HashPassword: %v", err)
	}
	dc := config.DnsConfig{Name: "1 - Cloudflare"}
	dc.DNS.Name = "cloudflare"
	dc.Ipv4.Enable = true
	dc.Ipv4.GetType = "url"
	dc.Ipv4.URL = ipSrv.URL

	seed := config.Config{
		User: config.User{
			Username: "admin",
			Password: hashed,
		},
		DnsConf:           []config.DnsConfig{dc},
		NotAllowWanAccess: true,
		Lang:              "vi",
	}
	if err := seed.SaveConfig(); err != nil {
		t.Fatalf("SaveConfig: %v", err)
	}

	sessionCookie := &http.Cookie{
		Name:     cookieName,
		Value:    "public-ip-session",
		Path:     "/",
		Expires:  time.Now().Add(time.Hour),
		HttpOnly: true,
	}
	setSession(sessionCookie, "csrf-public-ip")
	t.Cleanup(func() { setSession(&http.Cookie{}, "") })

	refReq := httptest.NewRequest(http.MethodPost, "/refreshPublicIp", strings.NewReader(`{"Index":0}`))
	refReq.RemoteAddr = "127.0.0.1:1234"
	refReq.AddCookie(sessionCookie)
	refReq.Header.Set("X-CSRF-Token", "csrf-public-ip")
	refRec := httptest.NewRecorder()
	Auth(RequirePostCSRF(RefreshPublicIP))(refRec, refReq)
	if refRec.Code != http.StatusOK {
		t.Fatalf("RefreshPublicIP status = %d", refRec.Code)
	}

	getReq := httptest.NewRequest(http.MethodGet, "/publicIp", nil)
	getReq.RemoteAddr = "127.0.0.1:1234"
	getReq.AddCookie(sessionCookie)
	getRec := httptest.NewRecorder()
	Auth(PublicIP)(getRec, getReq)
	var res struct {
		Code int `json:"Code"`
		Data struct {
			Configs []dns.PublicIPStatus `json:"configs"`
		} `json:"Data"`
	}
	if err := json.Unmarshal(getRec.Body.Bytes(), &res); err != nil {
		t.Fatalf("decode PublicIP response: %v", err)
	}
	if res.Code != http.StatusOK || len(res.Data.Configs) != 1 || res.Data.Configs[0].IPv4 != "203.0.113.77" {
		t.Fatalf("unexpected PublicIP response: %+v", res)
	}

	badSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte("down"))
	}))
	defer badSrv.Close()

	// CSRF is required on /checkIpApis
	noCsrfReq := httptest.NewRequest(http.MethodPost, "/checkIpApis", strings.NewReader(`{"ipVersion":"ipv4","urls":["`+ipSrv.URL+`"]}`))
	noCsrfReq.RemoteAddr = "127.0.0.1:1234"
	noCsrfReq.AddCookie(sessionCookie)
	noCsrfRec := httptest.NewRecorder()
	Auth(RequirePostCSRF(CheckIPApis))(noCsrfRec, noCsrfReq)
	if noCsrfRec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 without CSRF token, got %d", noCsrfRec.Code)
	}

	probeBody, err := json.Marshal(map[string]interface{}{
		"ipVersion": "ipv4",
		"urls":      []string{ipSrv.URL, badSrv.URL},
	})
	if err != nil {
		t.Fatalf("marshal payload: %v", err)
	}
	probeReq := httptest.NewRequest(http.MethodPost, "/checkIpApis", strings.NewReader(string(probeBody)))
	probeReq.RemoteAddr = "127.0.0.1:1234"
	probeReq.AddCookie(sessionCookie)
	probeReq.Header.Set("X-CSRF-Token", "csrf-public-ip")
	probeRec := httptest.NewRecorder()
	Auth(RequirePostCSRF(CheckIPApis))(probeRec, probeReq)
	if probeRec.Code != http.StatusOK {
		t.Fatalf("CheckIPApis status = %d", probeRec.Code)
	}

	var probeRes struct {
		Code int `json:"Code"`
		Data struct {
			IPVersion string                              `json:"ipVersion"`
			Results   map[string]config.APIHealthStatus   `json:"results"`
			APIHealth map[string]map[string]config.APIHealthStatus `json:"apiHealth"`
		} `json:"Data"`
	}
	if err := json.Unmarshal(probeRec.Body.Bytes(), &probeRes); err != nil {
		t.Fatalf("decode CheckIPApis response: %v", err)
	}
	if probeRes.Data.IPVersion != "ipv4" || !probeRes.Data.Results[ipSrv.URL].OK || probeRes.Data.Results[badSrv.URL].OK {
		t.Fatalf("unexpected CheckIPApis results: %+v", probeRes.Data)
	}
	if !probeRes.Data.APIHealth["ipv4"][ipSrv.URL].OK || probeRes.Data.APIHealth["ipv4"][badSrv.URL].OK {
		t.Fatalf("unexpected apiHealth snapshot: %+v", probeRes.Data.APIHealth)
	}
}

func TestMultiSessionAndSelectiveRevoke(t *testing.T) {
	dir := t.TempDir()
	confPath := filepath.Join(dir, "conf.yaml")
	t.Setenv(util.ConfigFilePathENV, confPath)
	ld.resetAll()
	setSession(&http.Cookie{}, "")
	t.Cleanup(func() {
		ld.resetAll()
		setSession(&http.Cookie{}, "")
	})

	hashed, err := util.HashPassword("Str0ng!Pass#2026")
	if err != nil {
		t.Fatalf("HashPassword: %v", err)
	}
	seed := config.Config{
		User: config.User{
			Username: "admin",
			Password: hashed,
		},
		NotAllowWanAccess: true,
		Lang:              "vi",
	}
	if err := seed.SaveConfig(); err != nil {
		t.Fatalf("SaveConfig: %v", err)
	}

	loginDevice := func(ua, ip string) (*http.Cookie, string) {
		body, _ := json.Marshal(map[string]string{"Username": "admin", "Password": "Str0ng!Pass#2026"})
		req := httptest.NewRequest(http.MethodPost, "/loginFunc", bytes.NewReader(body))
		req.RemoteAddr = ip
		req.Header.Set("User-Agent", ua)
		rec := httptest.NewRecorder()
		RequirePost(LoginFunc)(rec, req)
		cookies := rec.Result().Cookies()
		if rec.Code != http.StatusOK || len(cookies) != 1 {
			t.Fatalf("login failed for %s: code=%d cookies=%+v", ua, rec.Code, cookies)
		}
		csrf := getSessionCSRFForRequest(&http.Request{Header: http.Header{"Cookie": {cookies[0].String()}}})
		return cookies[0], csrf
	}

	c1, csrf1 := loginDevice("Mozilla/5.0 PC", "127.0.0.1:1001")
	c2, csrf2 := loginDevice("Mozilla/5.0 Mobile", "127.0.0.1:1002")
	if c1.Value == c2.Value || csrf1 == csrf2 {
		t.Fatal("expected distinct session cookies and CSRF tokens per device")
	}

	// Both devices stay authenticated concurrently and see their own current session
	for _, c := range []*http.Cookie{c1, c2} {
		req := httptest.NewRequest(http.MethodGet, "/sessions", nil)
		req.RemoteAddr = "127.0.0.1:1234"
		req.AddCookie(c)
		rec := httptest.NewRecorder()
		Auth(SessionsList)(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("SessionsList failed: %d", rec.Code)
		}
		var sRes struct {
			Code int `json:"Code"`
			Data struct {
				Sessions []SessionSummary `json:"sessions"`
			} `json:"Data"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &sRes); err != nil {
			t.Fatalf("decode SessionsList: %v", err)
		}
		if len(sRes.Data.Sessions) != 2 {
			t.Fatalf("expected 2 active sessions, got %d", len(sRes.Data.Sessions))
		}
		curCount := 0
		for _, s := range sRes.Data.Sessions {
			if s.Current {
				curCount++
			}
		}
		if curCount != 1 {
			t.Fatalf("expected exactly 1 current session marker, got %d", curCount)
		}
	}

	// Revoke other sessions from device 2 -> device 1 is rejected while device 2 stays active
	revReq := httptest.NewRequest(http.MethodPost, "/revokeSession", strings.NewReader(`{"id":"others"}`))
	revReq.RemoteAddr = "127.0.0.1:1234"
	revReq.AddCookie(c2)
	revReq.Header.Set("X-CSRF-Token", csrf2)
	revRec := httptest.NewRecorder()
	Auth(RequirePostCSRF(RevokeSession))(revRec, revReq)
	if revRec.Code != http.StatusOK {
		t.Fatalf("RevokeSession failed: %d", revRec.Code)
	}

	req1 := httptest.NewRequest(http.MethodGet, "/", nil)
	req1.RemoteAddr = "127.0.0.1:1234"
	req1.AddCookie(c1)
	rec1 := httptest.NewRecorder()
	Auth(Writing)(rec1, req1)
	if rec1.Code != http.StatusFound {
		t.Fatalf("expected revoked device 1 to redirect to login, got %d", rec1.Code)
	}

	req2 := httptest.NewRequest(http.MethodGet, "/", nil)
	req2.RemoteAddr = "127.0.0.1:1234"
	req2.AddCookie(c2)
	rec2 := httptest.NewRecorder()
	Auth(Writing)(rec2, req2)
	if rec2.Code != http.StatusOK {
		t.Fatalf("expected active device 2 to remain 200, got %d", rec2.Code)
	}
}

func TestBackupCodesLoginAndWebhookExportMasking(t *testing.T) {
	dir := t.TempDir()
	confPath := filepath.Join(dir, "conf.yaml")
	t.Setenv(util.ConfigFilePathENV, confPath)
	t.Setenv(config.DisableCmdENV, "1")
	ld.resetAll()
	setSession(&http.Cookie{}, "")
	t.Cleanup(func() {
		ld.resetAll()
		setSession(&http.Cookie{}, "")
	})

	hashed, _ := util.HashPassword("Str0ng!Pass#2026")
	plainCodes, hashedCodes, err := util.GenerateBackupCodes(8)
	if err != nil {
		t.Fatalf("GenerateBackupCodes: %v", err)
	}

	dc := config.DnsConfig{Name: "1 - Cloudflare"}
	dc.DNS.Name = "cloudflare"
	dc.DNS.Secret = "cf-super-secret-token-999"

	seed := config.Config{
		User: config.User{
			Username:        "admin",
			Password:        hashed,
			TOTPEnabled:     true,
			TOTPSecret:      "JBSWY3DPEHPK3PXP",
			TOTPBackupCodes: hashedCodes,
		},
		Webhook: config.Webhook{
			WebhookURL:     "https://api.telegram.org/bot123456:SECRET_BOT_TOKEN/sendMessage?chat_id=1",
			WebhookHeaders: "Authorization: Bearer secret-bearer\nContent-Type: application/json",
		},
		DnsConf:           []config.DnsConfig{dc},
		NotAllowWanAccess: true,
		NotifyEmail:       true,
		Lang:              "vi",
	}
	if err := seed.SaveConfig(); err != nil {
		t.Fatalf("SaveConfig: %v", err)
	}

	// Login using backup code succeeds once and consumes the code
	loginBody, _ := json.Marshal(map[string]string{
		"Username": "admin",
		"Password": "Str0ng!Pass#2026",
		"TOTPCode": plainCodes[0],
	})
	req1 := httptest.NewRequest(http.MethodPost, "/loginFunc", bytes.NewReader(loginBody))
	req1.RemoteAddr = "127.0.0.1:1234"
	rec1 := httptest.NewRecorder()
	RequirePost(LoginFunc)(rec1, req1)
	if rec1.Code != http.StatusOK {
		t.Fatalf("expected backup code login 200, got %d body=%s", rec1.Code, rec1.Body.String())
	}
	sessCookie := rec1.Result().Cookies()[0]
	csrf := getSessionCSRFForRequest(&http.Request{Header: http.Header{"Cookie": {sessCookie.String()}}})

	// Reusing same backup code must fail
	reqReuse := httptest.NewRequest(http.MethodPost, "/loginFunc", bytes.NewReader(loginBody))
	reqReuse.RemoteAddr = "127.0.0.1:1234"
	recReuse := httptest.NewRecorder()
	RequirePost(LoginFunc)(recReuse, reqReuse)
	if !strings.Contains(recReuse.Body.String(), `"Code":400`) && recReuse.Code == http.StatusOK && strings.Contains(recReuse.Body.String(), `"Code":200`) {
		t.Fatalf("expected consumed backup code reuse to fail, got %s", recReuse.Body.String())
	}

	// Writing masks WebhookURL & WebhookHeaders; ExportConfig redacts secrets by default
	writeReq := httptest.NewRequest(http.MethodGet, "/", nil)
	writeReq.RemoteAddr = "127.0.0.1:1234"
	writeReq.AddCookie(sessCookie)
	writeRec := httptest.NewRecorder()
	Auth(Writing)(writeRec, writeReq)
	if strings.Contains(writeRec.Body.String(), "SECRET_BOT_TOKEN") || strings.Contains(writeRec.Body.String(), "secret-bearer") {
		t.Fatal("Writing page leaked plaintext Webhook secrets")
	}

	expReq := httptest.NewRequest(http.MethodPost, "/exportConfig", strings.NewReader(`{"includeSecrets":false}`))
	expReq.RemoteAddr = "127.0.0.1:1234"
	expReq.AddCookie(sessCookie)
	expReq.Header.Set("X-CSRF-Token", csrf)
	expRec := httptest.NewRecorder()
	Auth(RequirePostCSRF(ExportConfig))(expRec, expReq)
	if expRec.Code != http.StatusOK {
		t.Fatalf("ExportConfig status = %d", expRec.Code)
	}
	expBody := expRec.Body.String()
	if strings.Contains(expBody, "cf-super-secret-token-999") || strings.Contains(expBody, "SECRET_BOT_TOKEN") || strings.Contains(expBody, "JBSWY3DPEHPK3PXP") {
		t.Fatalf("ExportConfig leaked secrets when includeSecrets=false: %s", expBody)
	}

	// ImportConfig rejects cmd when DDNS_DISABLE_CMD=1
	badImport := `{"lang":"vi","dnsConf":[{"DnsName":"cloudflare","Ipv4Enable":true,"Ipv4GetType":"cmd","Ipv4Cmd":"id"}]}`
	impReq := httptest.NewRequest(http.MethodPost, "/importConfig", strings.NewReader(badImport))
	impReq.RemoteAddr = "127.0.0.1:1234"
	impReq.AddCookie(sessCookie)
	impReq.Header.Set("X-CSRF-Token", csrf)
	impRec := httptest.NewRecorder()
	Auth(RequirePostCSRF(ImportConfig))(impRec, impReq)
	if strings.Contains(impRec.Body.String(), `"Code":200`) {
		t.Fatalf("expected ImportConfig to reject cmd when disabled, got %s", impRec.Body.String())
	}
}
