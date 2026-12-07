package web

import (
	"crypto/subtle"
	"embed"
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"
	"net/url"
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

// 登录检测 (mutex-protected, no leaked ticker goroutines)
type loginDetect struct {
	mu          sync.Mutex
	failedTimes uint32
	lockedUntil time.Time
}

var ld = &loginDetect{}

func (l *loginDetect) isLocked(now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.lockedUntil.IsZero() {
		return false
	}
	if now.Before(l.lockedUntil) {
		return true
	}
	// Lock duration expired; reset counter cleanly
	l.failedTimes = 0
	l.lockedUntil = time.Time{}
	return false
}

func (l *loginDetect) recordFailure(now time.Time) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.failedTimes++
	if l.failedTimes >= 5 {
		l.lockedUntil = now.Add(loginFailLockDuration)
	}
}

func (l *loginDetect) reset() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.failedTimes = 0
	l.lockedUntil = time.Time{}
}

// Login login page
func Login(writer http.ResponseWriter, request *http.Request) {
	setSecurityHeaders(writer, true)
	tmpl, err := template.ParseFS(loginEmbedFile, "login.html")
	if err != nil {
		fmt.Println("Error happened..")
		fmt.Println(err)
		return
	}

	conf, _ := config.GetConfigCached()

	err = tmpl.Execute(writer, struct {
		EmptyUser bool   // 未填写用户名和密码
		Lang      string // 当前后端语言
	}{
		EmptyUser: conf.Username == "" && conf.Password == "",
		Lang:      util.NormalizeLang(conf.Lang),
	})
	if err != nil {
		fmt.Println("Error happened..")
		fmt.Println(err)
	}
}

func shouldAllowWanOnInit(r *http.Request) bool {
	if !util.IsPrivateNetwork(r.RemoteAddr) {
		return true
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

	now := time.Now()
	if ld.isLocked(now) {
		returnError(w, util.LogStr("登录失败次数过多，请稍后再试"))
		return
	}

	// 从请求中读取 JSON 数据
	var data struct {
		Username string `json:"Username"`
		Password string `json:"Password"`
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

	// 初始化用户名密码
	if conf.Username == "" && conf.Password == "" {
		if time.Since(startTime) > saveLimit {
			returnError(w, util.LogStr("需在 %s 之前完成用户名密码设置,请重启ddns-pro", startTime.Add(saveLimit).Format("2006-01-02 15:04:05")))
			return
		}

		conf.NotAllowWanAccess = !shouldAllowWanOnInit(r)

		conf.Username = data.Username
		hashedPwd, err := conf.CheckPassword(data.Password)
		if err != nil {
			returnError(w, err.Error())
			return
		}
		conf.Password = hashedPwd
		if err := conf.SaveConfig(); err != nil {
			returnError(w, err.Error())
			return
		}
	}

	// 恒定时间比较用户名并始终校验密码哈希，避免用户名枚举侧信道
	userOK := subtle.ConstantTimeCompare([]byte(data.Username), []byte(conf.Username)) == 1
	pwdOK := util.PasswordOK(conf.Password, data.Password)
	if userOK && pwdOK {
		ld.reset()

		// 设置cookie过期时间为1天
		timeoutDays := 1
		if conf.NotAllowWanAccess {
			// 内网访问cookie过期时间为30天
			timeoutDays = 30
		}

		newCookie := &http.Cookie{
			Name:     cookieName,
			Value:    util.GenerateToken(data.Username),
			Path:     "/",
			Expires:  time.Now().AddDate(0, 0, timeoutDays),
			HttpOnly: true,
			SameSite: http.SameSiteLaxMode,
			Secure:   isHTTPSRequest(r),
		}
		csrfToken := util.GenerateToken("csrf")
		setSession(newCookie, csrfToken)
		http.SetCookie(w, newCookie)

		util.Log("%q 登录成功", util.GetRequestIPStr(r))

		returnOK(w, util.LogStr("登录成功"), nil)
		return
	}

	ld.recordFailure(now)
	util.Log("%q 帐号密码不正确", util.GetRequestIPStr(r))
	returnError(w, util.LogStr("用户名或密码错误"))
}
