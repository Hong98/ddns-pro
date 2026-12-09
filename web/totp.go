package web

import (
	"encoding/json"
	"net/http"
	"sync"
	"time"

	"github.com/Hong98/ddns-pro/config"
	"github.com/Hong98/ddns-pro/util"
)

var (
	totpMu            sync.Mutex
	pendingTOTPSecret string
	lastUsedTOTPStep  int64 = -1
)

func clearPendingTOTP() {
	totpMu.Lock()
	defer totpMu.Unlock()
	pendingTOTPSecret = ""
}

func isTOTPStepUsed(step int64) bool {
	totpMu.Lock()
	defer totpMu.Unlock()
	return lastUsedTOTPStep >= 0 && step <= lastUsedTOTPStep
}

func markTOTPStepUsed(step int64) {
	totpMu.Lock()
	defer totpMu.Unlock()
	if step > lastUsedTOTPStep {
		lastUsedTOTPStep = step
	}
}

// TOTPSetup generates a pending TOTP secret and otpauth:// URI for 2FA enrollment.
func TOTPSetup(w http.ResponseWriter, r *http.Request) {
	conf, _ := config.GetConfigCached()
	if conf.TOTPEnabled && conf.TOTPSecret != "" {
		returnError(w, util.LogStr("两步验证已开启, 请先禁用后再重新设置"))
		return
	}
	secret, err := util.GenerateTOTPSecret()
	if err != nil {
		returnError(w, util.LogStr("异常信息: %s", err.Error()))
		return
	}

	totpMu.Lock()
	pendingTOTPSecret = secret
	totpMu.Unlock()

	account := conf.Username
	if account == "" {
		account = "admin"
	}
	uri := util.BuildTOTPAuthURI("DDNS-PRO", account, secret)
	returnOK(w, "ok", map[string]string{
		"secret":  secret,
		"otpauth": uri,
	})
}

// TOTPEnable verifies the initial 6-digit code and persists 2FA configuration.
func TOTPEnable(w http.ResponseWriter, r *http.Request) {
	conf, _ := config.GetConfigCached()
	if conf.TOTPEnabled && conf.TOTPSecret != "" {
		returnError(w, util.LogStr("两步验证已开启, 请先禁用后再重新设置"))
		return
	}
	var data struct {
		Code string `json:"Code"`
	}
	if err := json.NewDecoder(r.Body).Decode(&data); err != nil {
		returnError(w, util.LogStr("数据解析失败, 请刷新页面重试"))
		return
	}

	totpMu.Lock()
	secret := pendingTOTPSecret
	totpMu.Unlock()

	step, ok := util.VerifyTOTP(secret, data.Code, time.Now())
	if !ok {
		returnError(w, util.LogStr("两步验证码无效或已使用"))
		return
	}

	conf.TOTPEnabled = true
	conf.TOTPSecret = secret
	if err := conf.SaveConfig(); err != nil {
		returnError(w, err.Error())
		return
	}

	totpMu.Lock()
	pendingTOTPSecret = ""
	if step > lastUsedTOTPStep {
		lastUsedTOTPStep = step
	}
	totpMu.Unlock()

	newCSRF := issueSession(w, r, conf.Username, conf.NotAllowWanAccess)
	returnOK(w, "ok", map[string]string{
		"csrfToken": newCSRF,
	})
}

// TOTPDisable verifies the current TOTP code and disables 2FA.
func TOTPDisable(w http.ResponseWriter, r *http.Request) {
	conf, _ := config.GetConfigCached()
	if !conf.TOTPEnabled || conf.TOTPSecret == "" {
		returnOK(w, "ok", nil)
		return
	}

	var data struct {
		Code string `json:"Code"`
	}
	if err := json.NewDecoder(r.Body).Decode(&data); err != nil {
		returnError(w, util.LogStr("数据解析失败, 请刷新页面重试"))
		return
	}

	step, ok := util.VerifyTOTP(conf.TOTPSecret, data.Code, time.Now())
	if !ok || isTOTPStepUsed(step) {
		returnError(w, util.LogStr("两步验证码无效或已使用"))
		return
	}
	markTOTPStepUsed(step)

	conf.TOTPEnabled = false
	conf.TOTPSecret = ""
	if err := conf.SaveConfig(); err != nil {
		returnError(w, err.Error())
		return
	}

	newCSRF := issueSession(w, r, conf.Username, conf.NotAllowWanAccess)
	returnOK(w, "ok", map[string]string{
		"csrfToken": newCSRF,
	})
}
