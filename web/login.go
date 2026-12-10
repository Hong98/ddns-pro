package web

import (
	"crypto/subtle"
	"embed"
	"encoding/json"
	"fmt"
	"html/template"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/Hong98/ddns-pro/config"
	"github.com/Hong98/ddns-pro/util"
)

//go:embed login.html
var loginEmbedFile embed.FS

// CookieName cookie name
const cookieName = "token"

// CookieInSystem only one cookie (guarded by sessionMu in auth.go)
var cookieInSystem = &http.Cookie{}

// 服务启动时间
var startTime = time.Now()

// 保存限制时间
const saveLimit = time.Duration(30) * time.Minute

// 登录失败锁定时间
const loginFailLockDuration = time.Duration(30) * time.Minute

const (
	maxTrackedLoginIPs     = 10000
	maxRemoteProxyFailures = 25
)

type loginFailEntry struct {
	failedTimes uint32
	lockedUntil time.Time
	lastSeen    time.Time
}

// 登录检测 (per-IP, mutex-protected, no leaked ticker goroutines)
type loginDetect struct {
	mu      sync.Mutex
	entries map[string]*loginFailEntry
}

var (
	ld         = &loginDetect{entries: make(map[string]*loginFailEntry)}
	initUserMu sync.Mutex
)

func extractHostIP(addr string) string {
	addr = strings.TrimSpace(addr)
	if addr == "" {
		return ""
	}
	if host, _, err := net.SplitHostPort(addr); err == nil {
		addr = host
	}
	if ip := net.ParseIP(addr); ip != nil {
		return ip.String()
	}
	return addr
}

func clientIPKey(r *http.Request) string {
	if r == nil {
		return "unknown"
	}
	if !util.IsPrivateNetwork(r.RemoteAddr) {
		return extractHostIP(r.RemoteAddr)
	}
	for _, hdr := range []string{"CF-Connecting-IP", "True-Client-IP", "X-Real-IP"} {
		if val := extractHostIP(r.Header.Get(hdr)); val != "" {
			return val
		}
	}
	if xff := strings.TrimSpace(r.Header.Get("X-Forwarded-For")); xff != "" {
		parts := strings.Split(xff, ",")
		if last := extractHostIP(parts[len(parts)-1]); last != "" {
			return last
		}
	}
	if remote := extractHostIP(r.RemoteAddr); remote != "" {
		return remote
	}
	return "unknown"
}

func (l *loginDetect) isLocked(ip string, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	entry, ok := l.entries[ip]
	if !ok || entry.lockedUntil.IsZero() {
		return false
	}
	if now.Before(entry.lockedUntil) {
		return true
	}
	delete(l.entries, ip)
	return false
}

func (l *loginDetect) recordFailureWithThreshold(ip string, now time.Time, threshold uint32) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.entries == nil {
		l.entries = make(map[string]*loginFailEntry)
	}
	if len(l.entries) >= maxTrackedLoginIPs {
		for k, v := range l.entries {
			if (!v.lockedUntil.IsZero() && !now.Before(v.lockedUntil)) ||
				(v.lockedUntil.IsZero() && now.Sub(v.lastSeen) > loginFailLockDuration) {
				delete(l.entries, k)
			}
		}
		if len(l.entries) >= maxTrackedLoginIPs {
			for k := range l.entries {
				delete(l.entries, k)
				break
			}
		}
	}
	entry, ok := l.entries[ip]
	if !ok {
		entry = &loginFailEntry{}
		l.entries[ip] = entry
	}
	entry.lastSeen = now
	entry.failedTimes++
	if entry.failedTimes >= threshold {
		entry.lockedUntil = now.Add(loginFailLockDuration)
	}
}

func (l *loginDetect) recordFailure(ip string, now time.Time) {
	l.recordFailureWithThreshold(ip, now, 5)
}

func (l *loginDetect) reset(ip string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.entries, ip)
}

func (l *loginDetect) resetAll() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.entries = make(map[string]*loginFailEntry)
}

// Login login page
func Login(writer http.ResponseWriter, request *http.Request) {
	setSecurityHeaders(writer, true)
	if _, err := request.Cookie(cookieName); err == nil {
		if _, ok := findSessionForRequest(request); !ok {
			clearClientCookie(writer, request)
		}
	}
	tmpl, err := template.ParseFS(loginEmbedFile, "login.html")
	if err != nil {
		fmt.Println("Error happened..")
		fmt.Println(err)
		return
	}

	conf, _ := config.GetConfigCached()

	writer.Header().Set("Content-Type", "text/html; charset=utf-8")
	err = tmpl.Execute(writer, struct {
		EmptyUser bool   // 未填写用户名和密码
		Lang      string // 当前后端语言
		Version   string // 版本号
	}{
		EmptyUser: conf.Username == "" && conf.Password == "",
		Lang:      util.NormalizeLang(conf.Lang),
		Version:   os.Getenv(VersionEnv),
	})
	if err != nil {
		fmt.Println("Error happened..")
		fmt.Println(err)
	}
}

func shouldAllowWanOnInit(r *http.Request) bool {
	if !util.IsRequestFromPrivateNetwork(r) {
		return true
	}
	if util.IsPrivateNetwork(r.Host) {
		return false
	}
	ref := strings.TrimSpace(r.Header.Get("Referer"))
	if ref == "" {
		return false
	}
	u, err := url.Parse(ref)
	return err == nil && u.Host != "" && !util.IsPrivateNetwork(u.Host)
}

// LoginFunc login func
func LoginFunc(w http.ResponseWriter, r *http.Request) {
	setSecurityHeaders(w, true)
	conf, _ := config.GetConfigCached()
	util.InitLogLang(conf.Lang)

	clientIP := clientIPKey(r)
	remoteIP := extractHostIP(r.RemoteAddr)
	remoteKey := ""
	if remoteIP != "" && remoteIP != clientIP {
		remoteKey = "remote:" + remoteIP
	}
	now := time.Now()
	if ld.isLocked(clientIP, now) || (remoteKey != "" && ld.isLocked(remoteKey, now)) {
		returnError(w, util.LogStr("登录失败次数过多，请稍后再试"))
		return
	}

	// 从请求中读取 JSON 数据
	var data struct {
		Username string `json:"Username"`
		Password string `json:"Password"`
		TOTPCode string `json:"TOTPCode"`
	}

	err := json.NewDecoder(r.Body).Decode(&data)
	if err != nil {
		returnError(w, util.LogStr("数据解析失败, 请刷新页面重试"))
		return
	}

	// 用户名密码不能为空
	if data.Username == "" || data.Password == "" {
		returnError(w, util.LogStr("必须输入用户名/密码"))
		return
	}

	// 初始化用户名密码（加锁防止并发初始化竞争）
	if conf.Username == "" && conf.Password == "" {
		initUserMu.Lock()
		conf, _ = config.GetConfigCached()
		if conf.Username == "" && conf.Password == "" {
			if time.Since(startTime) > saveLimit {
				initUserMu.Unlock()
				returnError(w, util.LogStr("需在 %s 之前完成用户名密码设置,请重启ddns-pro", startTime.Add(saveLimit).Format("2006-01-02 15:04:05")))
				return
			}

			conf.NotAllowWanAccess = !shouldAllowWanOnInit(r)
			conf.Username = data.Username
			hashedPwd, err := conf.CheckPassword(data.Password)
			if err != nil {
				initUserMu.Unlock()
				returnError(w, err.Error())
				return
			}
			conf.Password = hashedPwd
			if err := conf.SaveConfig(); err != nil {
				initUserMu.Unlock()
				returnError(w, err.Error())
				return
			}
		}
		initUserMu.Unlock()
	}

	// 恒定时间比较用户名并始终校验密码哈希，避免用户名枚举侧信道
	userOK := subtle.ConstantTimeCompare([]byte(data.Username), []byte(conf.Username)) == 1
	pwdOK := util.PasswordOK(conf.Password, data.Password)
	if userOK && pwdOK {
		if conf.TOTPEnabled && conf.TOTPSecret != "" {
			if strings.TrimSpace(data.TOTPCode) == "" {
				w.Header().Set("Content-Type", "application/json; charset=utf-8")
				recoveryAvailable := conf.Email != "" && conf.SMTP.Host != ""
				respData := map[string]interface{}{
					"totpRequired":      true,
					"recoveryAvailable": recoveryAvailable,
				}
				if recoveryAvailable {
					respData["maskedEmail"] = util.MaskEmail(conf.Email)
				}
				_ = json.NewEncoder(w).Encode(&Result{
					Code: http.StatusUnauthorized,
					Msg:  util.LogStr("请输入两步验证码"),
					Data: respData,
				})
				return
			}
			step, ok := util.VerifyTOTP(conf.TOTPSecret, data.TOTPCode, now)
			if ok && !isTOTPStepUsed(step) {
				markTOTPStepUsed(step)
			} else if remaining, usedBackup := util.MatchAndConsumeBackupCode(conf.TOTPBackupCodes, data.TOTPCode); usedBackup {
				conf.TOTPBackupCodes = remaining
				if saveErr := conf.SaveConfig(); saveErr != nil {
					util.Log("Lưu mã dự phòng 2FA sau khi sử dụng thất bại: %v", saveErr)
				} else {
					util.Log("%q Đăng nhập bằng mã dự phòng 2FA (còn %d mã)", util.GetRequestIPStr(r), len(remaining))
				}
			} else {
				ld.recordFailure(clientIP, now)
				if remoteKey != "" {
					ld.recordFailureWithThreshold(remoteKey, now, maxRemoteProxyFailures)
				}
				util.Log("%q 帐号密码不正确", util.GetRequestIPStr(r))
				returnError(w, util.LogStr("两步验证码无效或已使用"))
				return
			}
		}

		ld.reset(clientIP)
		if remoteKey != "" {
			ld.reset(remoteKey)
		}
		issueSession(w, r, data.Username, conf.NotAllowWanAccess)

		util.Log("%q 登录成功", util.GetRequestIPStr(r))

		returnOK(w, util.LogStr("登录成功"), nil)
		return
	}

	ld.recordFailure(clientIP, now)
	if remoteKey != "" {
		ld.recordFailureWithThreshold(remoteKey, now, maxRemoteProxyFailures)
	}
	util.Log("%q 帐号密码不正确", util.GetRequestIPStr(r))
	returnError(w, util.LogStr("用户名或密码错误"))
}
