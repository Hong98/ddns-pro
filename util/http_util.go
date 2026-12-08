package util

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
)

const MaxHTTPResponseBytes int64 = 1024000

var (
	sensitiveQueryKeys = map[string]struct{}{
		"password":      {},
		"pwd":           {},
		"pass":          {},
		"passwd":        {},
		"key":           {},
		"apikey":        {},
		"api_key":       {},
		"secret":        {},
		"token":         {},
		"signature":     {},
		"accesskeyid":   {},
		"access_key_id": {},
		"auth":          {},
		"authorization": {},
		"credential":    {},
		"private_key":   {},
	}
	botTokenPathRe = regexp.MustCompile(`(/bot\d+:)[^/]+`)
)

// SanitizeURLForLog redacts userinfo, bot tokens, and sensitive query parameters from rawURL for safe logging.
func SanitizeURLForLog(rawURL string) string {
	u, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil {
		return "[invalid-url]"
	}
	u.User = nil
	if u.Path != "" {
		u.Path = botTokenPathRe.ReplaceAllString(u.Path, "${1}***")
	}
	if u.RawPath != "" {
		u.RawPath = botTokenPathRe.ReplaceAllString(u.RawPath, "${1}***")
	}
	if u.RawQuery != "" {
		q, parseErr := url.ParseQuery(u.RawQuery)
		if parseErr != nil {
			u.RawQuery = "***"
		} else {
			changed := false
			for k, vals := range q {
				lower := strings.ToLower(k)
				if _, ok := sensitiveQueryKeys[lower]; ok {
					for i := range vals {
						vals[i] = "***"
					}
					q[k] = vals
					changed = true
				}
			}
			if changed {
				u.RawQuery = q.Encode()
			}
		}
	}
	return u.String()
}

// SanitizeError redacts URL credentials/secrets inside *url.Error before logging or returning to users.
func SanitizeError(err error) error {
	if err == nil {
		return nil
	}
	var urlErr *url.Error
	if errors.As(err, &urlErr) {
		cloned := *urlErr
		cloned.URL = SanitizeURLForLog(urlErr.URL)
		return &cloned
	}
	return err
}

// ReadLimitedBody reads at most MaxHTTPResponseBytes from r.
func ReadLimitedBody(r io.Reader) ([]byte, error) {
	return io.ReadAll(io.LimitReader(r, MaxHTTPResponseBytes))
}

// GetHTTPResponse 处理HTTP结果，返回序列化的json
func GetHTTPResponse(resp *http.Response, err error, result interface{}) error {
	body, err := GetHTTPResponseOrg(resp, err)

	if err == nil {
		// log.Println(string(body))
		if len(body) != 0 {
			err = json.Unmarshal(body, &result)
		}
	}

	return err

}

// GetHTTPResponseOrg 处理HTTP结果，返回byte
func GetHTTPResponseOrg(resp *http.Response, err error) ([]byte, error) {
	if err != nil {
		return nil, SanitizeError(err)
	}

	defer resp.Body.Close()
	body, err := ReadLimitedBody(resp.Body)

	if err != nil {
		return nil, err
	}

	// 300及以上状态码都算异常
	if resp.StatusCode >= 300 {
		err = fmt.Errorf("%s", LogStr("返回内容: %s ,返回状态码: %d", string(body), resp.StatusCode))
	}

	return body, err
}
