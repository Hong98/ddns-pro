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
		referer    string
		want       bool
	}{
		{"LAN with empty referer stays LAN-only", "192.168.1.5:12345", "", false},
		{"LAN with LAN referer stays LAN-only", "192.168.1.5:12345", "http://192.168.1.10:9876/login", false},
		{"LAN behind public reverse proxy referer allows WAN", "172.17.0.1:54321", "https://ddns.example.com/login", true},
		{"Direct public WAN remoteAddr allows WAN", "203.0.113.10:54321", "", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/loginFunc", nil)
			req.RemoteAddr = tt.remoteAddr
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
	ld.reset()
	t.Cleanup(ld.reset)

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

	t.Run("lockout blocks after 5 failed attempts and recovers after expiry", func(t *testing.T) {
		ld.reset()
		now := time.Now()
		for i := 0; i < 5; i++ {
			if ld.isLocked(now) {
				t.Fatalf("unexpected lock before 5 failures at %d", i)
			}
			ld.recordFailure(now)
		}
		if !ld.isLocked(now.Add(10 * time.Minute)) {
			t.Fatal("expected account to remain locked within 30 minutes")
		}
		if ld.isLocked(now.Add(loginFailLockDuration + time.Second)) {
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
