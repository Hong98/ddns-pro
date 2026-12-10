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
	activeSessions    []*config.PersistedSession
)

func sanitizeSessionUserAgent(ua string) string {
	ua = strings.Map(func(r rune) rune {
		if r < 0x20 || r == 0x7f {
			return ' '
		}
		return r
	}, strings.TrimSpace(ua))
	if len(ua) > 96 {
		return ua[:96]
	}
	return ua
}

func syncLatestLegacyPointersLocked() {
	if len(activeSessions) == 0 {
		cookieInSystem = &http.Cookie{}
		csrfTokenInSystem = ""
		return
	}
	latest := activeSessions[0]
	cookieInSystem = &http.Cookie{
		Name:     cookieName,
		Value:    latest.Token,
		Path:     "/",
		Expires:  time.Unix(0, latest.ExpiresUnix),
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	}
	csrfTokenInSystem = latest.CSRFToken
}

func persistActiveSessionsLocked() error {
	now := time.Now()
	filtered := make([]*config.PersistedSession, 0, len(activeSessions))
	out := make([]config.PersistedSession, 0, len(activeSessions))
	for _, s := range activeSessions {
		if s == nil || s.Token == "" || s.CSRFToken == "" || !time.Unix(0, s.ExpiresUnix).After(now) {
			continue
		}
		filtered = append(filtered, s)
		out = append(out, *s)
	}
	activeSessions = filtered
	if len(activeSessions) > config.MaxPersistedSessions {
		activeSessions = activeSessions[:config.MaxPersistedSessions]
		out = out[:config.MaxPersistedSessions]
	}
	syncLatestLegacyPointersLocked()
	if len(out) == 0 {
		return config.ClearEncryptedSession()
	}
	return config.SaveEncryptedSessions(out)
}

func ensureSessionsLoadedLocked() {
	curPath := util.GetConfigFilePath()
	// Allow tests simulating restart by wiping cookieInSystem + sessionLoadedPath to reload from disk
	if sessionLoadedPath == curPath && (cookieInSystem != nil && cookieInSystem.Value != "" || len(activeSessions) == 0) {
		return
	}
	if sessionLoadedPath == "" && (cookieInSystem == nil || cookieInSystem.Value == "") {
		activeSessions = nil
	}
	sessionLoadedPath = curPath
	if curPath == "" || len(activeSessions) > 0 {
		return
	}
	if loaded, ok := config.LoadEncryptedSessions(); ok {
		conf, err := config.GetConfigCached()
		if err == nil && conf.Username != "" {
			for i := range loaded {
				if subtle.ConstantTimeCompare([]byte(loaded[i].Username), []byte(conf.Username)) == 1 {
					cp := loaded[i]
					activeSessions = append(activeSessions, &cp)
				}
			}
			syncLatestLegacyPointersLocked()
		}
	}
}

func getSessionSnapshot() (token string, expires time.Time, csrf string) {
	sessionMu.RLock()
	curPath := util.GetConfigFilePath()
	ready := sessionLoadedPath == curPath && (len(activeSessions) == 0 || (cookieInSystem != nil && cookieInSystem.Value != ""))
	if ready {
		if len(activeSessions) > 0 {
			s := activeSessions[0]
			sessionMu.RUnlock()
			return s.Token, time.Unix(0, s.ExpiresUnix), s.CSRFToken
		}
		if cookieInSystem != nil {
			token, expires, csrf = cookieInSystem.Value, cookieInSystem.Expires, csrfTokenInSystem
		}
		sessionMu.RUnlock()
		return
	}
	sessionMu.RUnlock()

	sessionMu.Lock()
	defer sessionMu.Unlock()
	ensureSessionsLoadedLocked()
	if len(activeSessions) > 0 {
		s := activeSessions[0]
		return s.Token, time.Unix(0, s.ExpiresUnix), s.CSRFToken
	}
	if cookieInSystem == nil {
		return "", time.Time{}, ""
	}
	return cookieInSystem.Value, cookieInSystem.Expires, csrfTokenInSystem
}

func findSessionForRequest(r *http.Request) (config.PersistedSession, bool) {
	if r == nil {
		return config.PersistedSession{}, false
	}
	cookieInWeb, err := r.Cookie(cookieName)
	if err != nil || cookieInWeb.Value == "" {
		return config.PersistedSession{}, false
	}

	sessionMu.Lock()
	defer sessionMu.Unlock()
	ensureSessionsLoadedLocked()

	now := time.Now()
	for _, s := range activeSessions {
		if s == nil || s.Token == "" {
			continue
		}
		if subtle.ConstantTimeCompare([]byte(s.Token), []byte(cookieInWeb.Value)) == 1 && time.Unix(0, s.ExpiresUnix).After(now) {
			if s.ClientIP == "" {
				if ip := clientIPKey(r); ip != "" && ip != "unknown" {
					s.ClientIP = ip
				}
			}
			if s.UserAgent == "" {
				s.UserAgent = sanitizeSessionUserAgent(r.UserAgent())
			}
			return *s, true
		}
	}
	if cookieInSystem != nil && cookieInSystem.Value != "" &&
		subtle.ConstantTimeCompare([]byte(cookieInSystem.Value), []byte(cookieInWeb.Value)) == 1 &&
		cookieInSystem.Expires.After(now) {
		return config.PersistedSession{
			ID:          config.SessionIDForToken(cookieInSystem.Value),
			Token:       cookieInSystem.Value,
			CSRFToken:   csrfTokenInSystem,
			ExpiresUnix: cookieInSystem.Expires.UnixNano(),
		}, true
	}
	return config.PersistedSession{}, false
}

func getSessionCSRFForRequest(r *http.Request) string {
	if sess, ok := findSessionForRequest(r); ok && sess.CSRFToken != "" {
		return sess.CSRFToken
	}
	_, _, csrf := getSessionSnapshot()
	return csrf
}

func setSession(cookie *http.Cookie, csrf string) {
	sessionMu.Lock()
	defer sessionMu.Unlock()
	cookieInSystem = cookie
	csrfTokenInSystem = csrf
	sessionLoadedPath = util.GetConfigFilePath()
	if cookie == nil || cookie.Value == "" || csrf == "" {
		activeSessions = nil
		_ = config.ClearEncryptedSession()
		return
	}
	nowUnix := time.Now().UnixNano()
	activeSessions = []*config.PersistedSession{{
		ID:          config.SessionIDForToken(cookie.Value),
		Token:       cookie.Value,
		CSRFToken:   csrf,
		CreatedUnix: nowUnix,
		LastSeen:    nowUnix,
		ExpiresUnix: cookie.Expires.UnixNano(),
	}}
}

func setSessionForUser(cookie *http.Cookie, csrf, username string) {
	sessionMu.Lock()
	defer sessionMu.Unlock()
	sessionLoadedPath = util.GetConfigFilePath()
	if cookie != nil && cookie.Value != "" && csrf != "" && username != "" {
		nowUnix := time.Now().UnixNano()
		activeSessions = []*config.PersistedSession{{
			ID:          config.SessionIDForToken(cookie.Value),
			Token:       cookie.Value,
			CSRFToken:   csrf,
			Username:    username,
			CreatedUnix: nowUnix,
			LastSeen:    nowUnix,
			ExpiresUnix: cookie.Expires.UnixNano(),
		}}
		if err := persistActiveSessionsLocked(); err != nil {
			util.Log("Lưu phiên đăng nhập thất bại: %v", err)
		}
	} else {
		activeSessions = nil
		syncLatestLegacyPointersLocked()
		_ = config.ClearEncryptedSession()
	}
}

func sessionTTL(conf config.Config) time.Duration {
	if conf.NotAllowWanAccess || conf.TOTPEnabled {
		return 30 * 24 * time.Hour
	}
	return 7 * 24 * time.Hour
}

func renewSessionExpiry(w http.ResponseWriter, r *http.Request, token string, username string, ttl time.Duration) {
	sessionMu.Lock()
	defer sessionMu.Unlock()
	now := time.Now()
	newExp := now.Add(ttl)

	var matched *config.PersistedSession
	for _, s := range activeSessions {
		if s != nil && subtle.ConstantTimeCompare([]byte(s.Token), []byte(token)) == 1 {
			s.ExpiresUnix = newExp.UnixNano()
			s.LastSeen = now.UnixNano()
			if ip := clientIPKey(r); ip != "" && ip != "unknown" {
				s.ClientIP = ip
			}
			matched = s
			break
		}
	}
	if matched == nil && cookieInSystem != nil && subtle.ConstantTimeCompare([]byte(cookieInSystem.Value), []byte(token)) == 1 && csrfTokenInSystem != "" {
		rec := &config.PersistedSession{
			ID:          config.SessionIDForToken(token),
			Token:       token,
			CSRFToken:   csrfTokenInSystem,
			Username:    username,
			ClientIP:    clientIPKey(r),
			UserAgent:   sanitizeSessionUserAgent(r.UserAgent()),
			CreatedUnix: now.UnixNano(),
			LastSeen:    now.UnixNano(),
			ExpiresUnix: newExp.UnixNano(),
		}
		activeSessions = append([]*config.PersistedSession{rec}, activeSessions...)
		matched = rec
	}
	if matched == nil {
		return
	}

	renewed := &http.Cookie{
		Name:     cookieName,
		Value:    matched.Token,
		Path:     "/",
		Expires:  newExp,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   isHTTPSRequest(r),
	}
	if err := persistActiveSessionsLocked(); err != nil {
		util.Log("Gia hạn phiên đăng nhập thất bại: %v", err)
	}
	http.SetCookie(w, renewed)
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

	var targetToken string
	if r != nil {
		if c, err := r.Cookie(cookieName); err == nil {
			targetToken = c.Value
		}
	}

	sessionMu.Lock()
	ensureSessionsLoadedLocked()
	if targetToken == "" {
		activeSessions = nil
		syncLatestLegacyPointersLocked()
		_ = config.ClearEncryptedSession()
	} else {
		remaining := make([]*config.PersistedSession, 0, len(activeSessions))
		for _, s := range activeSessions {
			if s != nil && subtle.ConstantTimeCompare([]byte(s.Token), []byte(targetToken)) != 1 {
				remaining = append(remaining, s)
			}
		}
		activeSessions = remaining
		_ = persistActiveSessionsLocked()
	}
	sessionMu.Unlock()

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

func issueSessionInternal(w http.ResponseWriter, r *http.Request, username string, notAllowWanAccess bool, exclusive bool) string {
	conf, _ := config.GetConfigCached()
	ttl := 7 * 24 * time.Hour
	if notAllowWanAccess || conf.TOTPEnabled {
		ttl = 30 * 24 * time.Hour
	}
	now := time.Now()
	exp := now.Add(ttl)
	newCookie := &http.Cookie{
		Name:     cookieName,
		Value:    util.GenerateToken(username),
		Path:     "/",
		Expires:  exp,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   isHTTPSRequest(r),
	}
	csrfToken := util.GenerateToken("csrf")
	rec := &config.PersistedSession{
		ID:          config.SessionIDForToken(newCookie.Value),
		Token:       newCookie.Value,
		CSRFToken:   csrfToken,
		Username:    username,
		ClientIP:    clientIPKey(r),
		UserAgent:   sanitizeSessionUserAgent(r.UserAgent()),
		CreatedUnix: now.UnixNano(),
		LastSeen:    now.UnixNano(),
		ExpiresUnix: exp.UnixNano(),
	}

	sessionMu.Lock()
	ensureSessionsLoadedLocked()
	sessionLoadedPath = util.GetConfigFilePath()
	if exclusive {
		activeSessions = []*config.PersistedSession{rec}
	} else {
		activeSessions = append([]*config.PersistedSession{rec}, activeSessions...)
	}
	if err := persistActiveSessionsLocked(); err != nil {
		util.Log("Lưu phiên đăng nhập thất bại: %v", err)
	}
	sessionMu.Unlock()

	http.SetCookie(w, newCookie)
	return csrfToken
}

func issueSession(w http.ResponseWriter, r *http.Request, username string, notAllowWanAccess bool) string {
	return issueSessionInternal(w, r, username, notAllowWanAccess, false)
}

func issueExclusiveSession(w http.ResponseWriter, r *http.Request, username string, notAllowWanAccess bool) string {
	return issueSessionInternal(w, r, username, notAllowWanAccess, true)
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
		expectedCSRF := getSessionCSRFForRequest(r)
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
		if err != nil || cookieInWeb.Value == "" {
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
		if sess, ok := findSessionForRequest(r); ok {
			expires := time.Unix(0, sess.ExpiresUnix)
			ttl := sessionTTL(conf)
			if conf.Username != "" && time.Until(expires) < ttl/2 {
				renewSessionExpiry(w, r, sess.Token, conf.Username, ttl)
			}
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
