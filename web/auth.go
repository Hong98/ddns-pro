package web

import (
	"crypto/subtle"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/Hong98/ddns-pro/config"
	"github.com/Hong98/ddns-pro/util"
)

// ViewFunc func
type ViewFunc func(http.ResponseWriter, *http.Request)

var (
	sessionMu         sync.RWMutex
	csrfTokenInSystem string
	sessionLoadedPath string
)

func getSessionSnapshot() (token string, expires time.Time, csrf string) {
	curPath := util.GetConfigFilePath()
	sessionMu.RLock()
	if sessionLoadedPath == curPath {
		if cookieInSystem != nil {
			token, expires, csrf = cookieInSystem.Value, cookieInSystem.Expires, csrfTokenInSystem
		}
		sessionMu.RUnlock()
		return
	}
	sessionMu.RUnlock()

	sessionMu.Lock()
	defer sessionMu.Unlock()
	if sessionLoadedPath != curPath {
		sessionLoadedPath = curPath
		if (cookieInSystem == nil || cookieInSystem.Value == "") && curPath != "" {
			if tok, c, uname, exp, ok := config.LoadEncryptedSession(); ok {
				conf, err := config.GetConfigCached()
				if err == nil && conf.Username != "" && subtle.ConstantTimeCompare([]byte(uname), []byte(conf.Username)) == 1 {
					cookieInSystem = &http.Cookie{
						Name:     cookieName,
						Value:    tok,
						Path:     "/",
						Expires:  exp,
						HttpOnly: true,
						SameSite: http.SameSiteLaxMode,
					}
					csrfTokenInSystem = c
				}
			}
		}
	}
	if cookieInSystem == nil {
		return "", time.Time{}, ""
	}
	return cookieInSystem.Value, cookieInSystem.Expires, csrfTokenInSystem
}

func setSession(cookie *http.Cookie, csrf string) {
	sessionMu.Lock()
	defer sessionMu.Unlock()
	cookieInSystem = cookie
	csrfTokenInSystem = csrf
	sessionLoadedPath = util.GetConfigFilePath()
	if cookie == nil || cookie.Value == "" || csrf == "" {
		_ = config.ClearEncryptedSession()
	}
}

func setSessionForUser(cookie *http.Cookie, csrf, username string) {
	sessionMu.Lock()
	defer sessionMu.Unlock()
	cookieInSystem = cookie
	csrfTokenInSystem = csrf
	sessionLoadedPath = util.GetConfigFilePath()
	if cookie != nil && cookie.Value != "" && csrf != "" && username != "" {
		_ = config.SaveEncryptedSession(cookie.Value, csrf, username, cookie.Expires)
	} else {
		_ = config.ClearEncryptedSession()
	}
}

func buildExpiredCookie(r *http.Request) *http.Cookie {
	return &http.Cookie{
		Name:     cookieName,
		Value:    "",
		Path:     "/",
		Expires:  time.Unix(0, 0),
		MaxAge:   -1,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   isHTTPSRequest(r),
	}
}

func clearClientCookie(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, buildExpiredCookie(r))
}

func clearSessionCookie(w http.ResponseWriter, r *http.Request) {
	clearPendingTOTP()
	expired := buildExpiredCookie(r)
	setSession(expired, "")
	http.SetCookie(w, expired)
}

func isHTTPSRequest(r *http.Request) bool {
	if r == nil {
		return false
	}
	if r.TLS != nil {
		return true
	}
	return strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https")
}

func setSecurityHeaders(w http.ResponseWriter, noStore bool) {
	h := w.Header()
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("X-Frame-Options", "DENY")
	h.Set("Referrer-Policy", "same-origin")
	h.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
	h.Set("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; object-src 'none'; base-uri 'self'; frame-ancestors 'none'; form-action 'self'")
	if noStore {
		h.Set("Cache-Control", "no-store")
	}
}

func issueSession(w http.ResponseWriter, r *http.Request, username string, notAllowWanAccess bool) string {
	timeoutDays := 1
	if notAllowWanAccess {
		timeoutDays = 30
	}
	newCookie := &http.Cookie{
		Name:     cookieName,
		Value:    util.GenerateToken(username),
		Path:     "/",
		Expires:  time.Now().AddDate(0, 0, timeoutDays),
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   isHTTPSRequest(r),
	}
	csrfToken := util.GenerateToken("csrf")
	setSessionForUser(newCookie, csrfToken, username)
	http.SetCookie(w, newCookie)
	return csrfToken
}

func isExpectedRequestHost(r *http.Request, originHost string) bool {
	if strings.EqualFold(originHost, r.Host) {
		return true
	}
	if util.IsPrivateNetwork(r.RemoteAddr) {
		if xfh := strings.TrimSpace(r.Header.Get("X-Forwarded-Host")); xfh != "" {
			firstHost := strings.TrimSpace(strings.Split(xfh, ",")[0])
			if firstHost != "" && strings.EqualFold(originHost, firstHost) {
				return true
			}
		}
	}
	return false
}

func verifySameOrigin(r *http.Request) bool {
	fetchSite := strings.TrimSpace(r.Header.Get("Sec-Fetch-Site"))
	origin := strings.TrimSpace(r.Header.Get("Origin"))
	if fetchSite != "" {
		if strings.EqualFold(fetchSite, "cross-site") {
			return false
		}
		if strings.EqualFold(fetchSite, "same-site") && origin == "" {
			return false
		}
	}
	if origin != "" {
		u, err := url.Parse(origin)
		if err != nil || u.Host == "" {
			return false
		}
		if !isExpectedRequestHost(r, u.Host) {
			return false
		}
	}
	return true
}

const maxJSONBodyBytes = 1 << 20 // 1 MB

func preparePostRequest(w http.ResponseWriter, r *http.Request) bool {
	setSecurityHeaders(w, true)
	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return false
	}
	if !verifySameOrigin(r) {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return false
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxJSONBodyBytes)
	return true
}

// RequirePost restricts an endpoint to POST requests from same-origin callers.
func RequirePost(f ViewFunc) ViewFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !preparePostRequest(w, r) {
			return
		}
		f(w, r)
	}
}

// RequirePostCSRF restricts an authenticated state-changing endpoint to POST + valid CSRF token.
func RequirePostCSRF(f ViewFunc) ViewFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !preparePostRequest(w, r) {
			return
		}
		_, _, expectedCSRF := getSessionSnapshot()
		gotCSRF := r.Header.Get("X-CSRF-Token")
		if expectedCSRF == "" || subtle.ConstantTimeCompare([]byte(expectedCSRF), []byte(gotCSRF)) != 1 {
			http.Error(w, "Invalid CSRF token", http.StatusForbidden)
			return
		}
		f(w, r)
	}
}

// Auth 验证Token是否已经通过
func Auth(f ViewFunc) ViewFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		setSecurityHeaders(w, true)
		cookieInWeb, err := r.Cookie(cookieName)
		if err != nil {
			http.Redirect(w, r, "./login", http.StatusFound)
			return
		}

		conf, _ := config.GetConfigCached()

		// 禁止公网访问
		if conf.NotAllowWanAccess {
			if !util.IsRequestFromPrivateNetwork(r) {
				http.Error(w, "403 Forbidden: WAN access is disabled (NotAllowWanAccess)", http.StatusForbidden)
				util.Log("%q 被禁止从公网访问", util.GetRequestIPStr(r))
				return
			}
		}

		// 验证token
		token, expires, _ := getSessionSnapshot()
		if token != "" &&
			subtle.ConstantTimeCompare([]byte(token), []byte(cookieInWeb.Value)) == 1 &&
			expires.After(time.Now()) {
			f(w, r) // 执行被装饰的函数
			return
		}

		clearClientCookie(w, r)
		http.Redirect(w, r, "./login", http.StatusFound)
	}
}

// AuthAssert 保护静态等文件不被公网访问
func AuthAssert(f ViewFunc) ViewFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		setSecurityHeaders(w, false)

		conf, err := config.GetConfigCached()

		// 配置文件为空, 启动时间超过3小时禁止从公网访问
		if err != nil &&
			time.Since(startTime) > time.Duration(3*time.Hour) && !util.IsRequestFromPrivateNetwork(r) {
			http.Error(w, "403 Forbidden: Initial WAN setup window expired", http.StatusForbidden)
			util.Log("%q 配置文件为空, 超过3小时禁止从公网访问", util.GetRequestIPStr(r))
			return
		}

		// 禁止公网访问
		if conf.NotAllowWanAccess {
			if !util.IsRequestFromPrivateNetwork(r) {
				http.Error(w, "403 Forbidden: WAN access is disabled (NotAllowWanAccess)", http.StatusForbidden)
				util.Log("%q 被禁止从公网访问", util.GetRequestIPStr(r))
				return
			}
		}

		f(w, r) // 执行被装饰的函数

	}
}
