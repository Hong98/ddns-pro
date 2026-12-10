package web

import (
	"crypto/subtle"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/Hong98/ddns-pro/config"
	"github.com/Hong98/ddns-pro/util"
)

// SessionSummary exposes non-secret metadata for an active authenticated session.
type SessionSummary struct {
	ID         string `json:"id"`
	Current    bool   `json:"current"`
	ClientIP   string `json:"clientIp"`
	UserAgent  string `json:"userAgent"`
	CreatedAt  int64  `json:"createdAt"`
	LastSeenAt int64  `json:"lastSeenAt"`
	ExpiresAt  int64  `json:"expiresAt"`
}

func buildSessionSummaries(currentToken string) []SessionSummary {
	sessionMu.Lock()
	ensureSessionsLoadedLocked()
	sessionMu.Unlock()

	sessionMu.RLock()
	defer sessionMu.RUnlock()

	now := time.Now()
	out := make([]SessionSummary, 0, len(activeSessions))
	for _, s := range activeSessions {
		if s == nil || s.Token == "" || !time.Unix(0, s.ExpiresUnix).After(now) {
			continue
		}
		isCur := currentToken != "" && subtle.ConstantTimeCompare([]byte(s.Token), []byte(currentToken)) == 1
		out = append(out, SessionSummary{
			ID:         s.ID,
			Current:    isCur,
			ClientIP:   s.ClientIP,
			UserAgent:  s.UserAgent,
			CreatedAt:  s.CreatedUnix / int64(time.Millisecond),
			LastSeenAt: s.LastSeen / int64(time.Millisecond),
			ExpiresAt:  s.ExpiresUnix / int64(time.Millisecond),
		})
	}
	if len(out) == 0 && cookieInSystem != nil && cookieInSystem.Value != "" && cookieInSystem.Expires.After(now) {
		isCur := currentToken != "" && subtle.ConstantTimeCompare([]byte(cookieInSystem.Value), []byte(currentToken)) == 1
		out = append(out, SessionSummary{
			ID:         config.SessionIDForToken(cookieInSystem.Value),
			Current:    isCur,
			LastSeenAt: now.UnixMilli(),
			ExpiresAt:  cookieInSystem.Expires.UnixMilli(),
		})
	}
	return out
}

// SessionsList returns all active encrypted login sessions (without tokens/CSRF secrets).
func SessionsList(w http.ResponseWriter, r *http.Request) {
	curSess, _ := findSessionForRequest(r)
	returnOK(w, "ok", map[string]interface{}{
		"sessions": buildSessionSummaries(curSess.Token),
	})
}

// RevokeSession revokes another session by ID or all other sessions ("others").
func RevokeSession(w http.ResponseWriter, r *http.Request) {
	var data struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&data); err != nil {
		returnError(w, util.LogStr("数据解析失败, 请刷新页面重试"))
		return
	}

	targetID := strings.TrimSpace(data.ID)
	curSess, ok := findSessionForRequest(r)
	if !ok || curSess.Token == "" {
		returnError(w, util.LogStr("未找到当前会话"))
		return
	}

	sessionMu.Lock()
	ensureSessionsLoadedLocked()

	next := make([]*config.PersistedSession, 0, len(activeSessions))
	revokedCount := 0
	for _, s := range activeSessions {
		if s == nil {
			continue
		}
		isCurrent := subtle.ConstantTimeCompare([]byte(s.Token), []byte(curSess.Token)) == 1
		if targetID == "others" {
			if isCurrent {
				next = append(next, s)
			} else {
				revokedCount++
			}
			continue
		}
		if s.ID == targetID && !isCurrent {
			revokedCount++
			continue
		}
		next = append(next, s)
	}
	activeSessions = next
	if err := persistActiveSessionsLocked(); err != nil {
		sessionMu.Unlock()
		returnError(w, err.Error())
		return
	}
	sessionMu.Unlock()

	returnOK(w, "ok", map[string]interface{}{
		"revoked":  revokedCount,
		"sessions": buildSessionSummaries(curSess.Token),
	})
}
