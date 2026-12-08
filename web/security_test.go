package web

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Hong98/ddns-pro/config"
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
