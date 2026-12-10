package web

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/Hong98/ddns-pro/config"
	"github.com/Hong98/ddns-pro/util"
)

const (
	recoveryCodeTTL      = 10 * time.Minute
	recoverySendCooldown = 60 * time.Second
	maxRecoveryAttempts  = 5
)

var (
	totpMu                 sync.Mutex
	pendingTOTPSecret      string
	lastUsedTOTPStep       int64 = -1
	recoveryActive         bool
	recoveryCodeHash       [32]byte
	recoveryExpiresAt      time.Time
	recoveryCooldownUntil  time.Time
	recoveryFailedAttempts int

	sendSMTPEmail = util.SendSMTPMailWithHTML
)

func clearPendingTOTP() {
	totpMu.Lock()
	defer totpMu.Unlock()
	pendingTOTPSecret = ""
}

func clearRecoveryState() {
	totpMu.Lock()
	defer totpMu.Unlock()
	recoveryActive = false
	recoveryCodeHash = [32]byte{}
	recoveryExpiresAt = time.Time{}
	recoveryFailedAttempts = 0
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

func smtpSettingsFromConfig(conf *config.Config) util.SMTPSettings {
	return util.SMTPSettings{
		Host:     conf.SMTP.Host,
		Port:     conf.SMTP.Port,
		Username: conf.SMTP.Username,
		Password: conf.SMTP.Password,
		From:     conf.SMTP.From,
		TLSMode:  conf.SMTP.TLSMode,
	}
}

// TOTPSetup generates a pending TOTP secret, otpauth:// URI, and QR PNG data URI for 2FA enrollment.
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

	account := conf.Username
	if account == "" {
		account = "admin"
	}
	uri := util.BuildTOTPAuthURI("DDNS-PRO", account, secret)
	qrDataURI, err := util.GenerateTOTPQRCodeDataURI(uri)
	if err != nil {
		returnError(w, util.LogStr("异常信息: %s", err.Error()))
		return
	}

	totpMu.Lock()
	pendingTOTPSecret = secret
	totpMu.Unlock()

	returnOK(w, "ok", map[string]string{
		"secret":    secret,
		"otpauth":   uri,
		"qrDataUri": qrDataURI,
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

	backupCodes, hashedBackupCodes, err := util.GenerateBackupCodes(8)
	if err != nil {
		returnError(w, util.LogStr("异常信息: %s", err.Error()))
		return
	}

	conf.TOTPEnabled = true
	conf.TOTPSecret = secret
	conf.TOTPBackupCodes = hashedBackupCodes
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

	newCSRF := issueExclusiveSession(w, r, conf.Username, conf.NotAllowWanAccess)
	returnOK(w, "ok", map[string]interface{}{
		"csrfToken":        newCSRF,
		"backupCodes":      backupCodes,
		"backupCodesCount": len(backupCodes),
	})
}

// TOTPRegenerateBackupCodes replaces the 2FA backup codes after verifying a live TOTP code.
func TOTPRegenerateBackupCodes(w http.ResponseWriter, r *http.Request) {
	conf, _ := config.GetConfigCached()
	if !conf.TOTPEnabled || conf.TOTPSecret == "" {
		returnError(w, util.LogStr("两步验证未启用"))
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

	backupCodes, hashedBackupCodes, err := util.GenerateBackupCodes(8)
	if err != nil {
		returnError(w, util.LogStr("异常信息: %s", err.Error()))
		return
	}
	conf.TOTPBackupCodes = hashedBackupCodes
	if err := conf.SaveConfig(); err != nil {
		returnError(w, err.Error())
		return
	}

	returnOK(w, "ok", map[string]interface{}{
		"backupCodes":      backupCodes,
		"backupCodesCount": len(backupCodes),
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
	clearRecoveryState()

	conf.TOTPEnabled = false
	conf.TOTPSecret = ""
	conf.TOTPBackupCodes = nil
	if err := conf.SaveConfig(); err != nil {
		returnError(w, err.Error())
		return
	}

	newCSRF := issueExclusiveSession(w, r, conf.Username, conf.NotAllowWanAccess)
	returnOK(w, "ok", map[string]interface{}{
		"csrfToken":        newCSRF,
		"backupCodesCount": 0,
	})
}

// TOTPRecoverySend sends a one-time 8-digit recovery code to the configured account email
// after verifying Username and Password and enforcing per-IP lockout + cooldown.
func TOTPRecoverySend(w http.ResponseWriter, r *http.Request) {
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

	var data struct {
		Username string `json:"Username"`
		Password string `json:"Password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&data); err != nil {
		returnError(w, util.LogStr("数据解析失败, 请刷新页面重试"))
		return
	}

	userOK := subtle.ConstantTimeCompare([]byte(data.Username), []byte(conf.Username)) == 1
	pwdOK := util.PasswordOK(conf.Password, data.Password)
	if !userOK || !pwdOK {
		ld.recordFailure(clientIP, now)
		if remoteKey != "" {
			ld.recordFailureWithThreshold(remoteKey, now, maxRemoteProxyFailures)
		}
		returnError(w, util.LogStr("用户名或密码错误"))
		return
	}

	if !conf.TOTPEnabled || conf.TOTPSecret == "" {
		returnError(w, util.LogStr("两步验证码无效或已使用"))
		return
	}
	if conf.Email == "" || conf.SMTP.Host == "" {
		returnError(w, util.LogStr("未配置恢复邮箱或 SMTP 服务"))
		return
	}

	totpMu.Lock()
	if now.Before(recoveryCooldownUntil) {
		waitSec := int(recoveryCooldownUntil.Sub(now).Seconds()) + 1
		totpMu.Unlock()
		returnError(w, util.LogStr("请等待 %d 秒后再重新发送恢复验证码", waitSec))
		return
	}
	totpMu.Unlock()

	code, err := util.GenerateRecoveryCode()
	if err != nil {
		returnError(w, util.LogStr("异常信息: %s", err.Error()))
		return
	}

	codeSum := sha256.Sum256([]byte(code))
	totpMu.Lock()
	recoveryActive = true
	recoveryCodeHash = codeSum
	recoveryExpiresAt = now.Add(recoveryCodeTTL)
	recoveryCooldownUntil = now.Add(recoverySendCooldown)
	recoveryFailedAttempts = 0
	totpMu.Unlock()

	subject := "[DDNS-PRO] Mã xác minh khôi phục xác thực 2 yếu tố (2FA)"
	body := fmt.Sprintf(
		"Mã xác minh một lần để khôi phục/tắt 2FA cho tài khoản %s:\n\n%s\n\nMã có hiệu lực trong 10 phút. Nếu không phải yêu cầu từ quản trị viên, hãy đổi mật khẩu ngay lập tức.",
		conf.Username,
		code,
	)
	htmlBody := util.BuildRecoveryEmailHTML(conf.Username, code, "10 phút")
	if sendErr := sendSMTPEmail(smtpSettingsFromConfig(&conf), conf.Email, subject, body, htmlBody); sendErr != nil {
		totpMu.Lock()
		recoveryActive = false
		recoveryCooldownUntil = time.Time{}
		totpMu.Unlock()
		returnError(w, util.LogStr("发送邮件失败: %s", sendErr.Error()))
		return
	}

	masked := util.MaskEmail(conf.Email)
	util.Log("%q Đã gửi mã khôi phục 2FA tới %s", util.GetRequestIPStr(r), masked)
	returnOK(w, util.LogStr("恢复验证码已发送至 %s", masked), map[string]string{
		"maskedEmail": masked,
	})
}

// TOTPRecoveryVerify verifies Username, Password, and the emailed recovery code,
// logs the user in, and either disables 2FA ("disable") or prepares a new 2FA QR ("rekey").
func TOTPRecoveryVerify(w http.ResponseWriter, r *http.Request) {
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

	var data struct {
		Username     string `json:"Username"`
		Password     string `json:"Password"`
		RecoveryCode string `json:"RecoveryCode"`
		Action       string `json:"Action"`
	}
	if err := json.NewDecoder(r.Body).Decode(&data); err != nil {
		returnError(w, util.LogStr("数据解析失败, 请刷新页面重试"))
		return
	}

	userOK := subtle.ConstantTimeCompare([]byte(data.Username), []byte(conf.Username)) == 1
	pwdOK := util.PasswordOK(conf.Password, data.Password)
	if !userOK || !pwdOK {
		ld.recordFailure(clientIP, now)
		if remoteKey != "" {
			ld.recordFailureWithThreshold(remoteKey, now, maxRemoteProxyFailures)
		}
		returnError(w, util.LogStr("用户名或密码错误"))
		return
	}

	cleanCode := strings.TrimSpace(data.RecoveryCode)
	gotHash := sha256.Sum256([]byte(cleanCode))

	totpMu.Lock()
	active := recoveryActive && cleanCode != "" && now.Before(recoveryExpiresAt)
	matched := active && subtle.ConstantTimeCompare(gotHash[:], recoveryCodeHash[:]) == 1
	if matched {
		recoveryActive = false
		recoveryCodeHash = [32]byte{}
		recoveryFailedAttempts = 0
	} else if recoveryActive {
		recoveryFailedAttempts++
		if now.After(recoveryExpiresAt) || recoveryFailedAttempts >= maxRecoveryAttempts {
			recoveryActive = false
			recoveryCodeHash = [32]byte{}
		}
	}
	totpMu.Unlock()

	if !matched {
		ld.recordFailure(clientIP, now)
		if remoteKey != "" {
			ld.recordFailureWithThreshold(remoteKey, now, maxRemoteProxyFailures)
		}
		returnError(w, util.LogStr("恢复验证码无效或已过期"))
		return
	}

	ld.reset(clientIP)
	if remoteKey != "" {
		ld.reset(remoteKey)
	}

	conf.TOTPEnabled = false
	conf.TOTPSecret = ""
	conf.TOTPBackupCodes = nil
	if err := conf.SaveConfig(); err != nil {
		returnError(w, err.Error())
		return
	}

	newCSRF := issueExclusiveSession(w, r, conf.Username, conf.NotAllowWanAccess)
	action := strings.ToLower(strings.TrimSpace(data.Action))
	if action == "rekey" {
		secret, err := util.GenerateTOTPSecret()
		if err != nil {
			returnError(w, util.LogStr("异常信息: %s", err.Error()))
			return
		}
		uri := util.BuildTOTPAuthURI("DDNS-PRO", conf.Username, secret)
		qrDataURI, err := util.GenerateTOTPQRCodeDataURI(uri)
		if err != nil {
			returnError(w, util.LogStr("异常信息: %s", err.Error()))
			return
		}
		totpMu.Lock()
		pendingTOTPSecret = secret
		totpMu.Unlock()

		util.Log("%q Đã xác minh email khôi phục 2FA và tạo mã QR mới", util.GetRequestIPStr(r))
		returnOK(w, "ok", map[string]string{
			"action":    "rekey",
			"csrfToken": newCSRF,
			"secret":    secret,
			"otpauth":   uri,
			"qrDataUri": qrDataURI,
		})
		return
	}

	util.Log("%q Đã tắt 2FA thành công qua email khôi phục", util.GetRequestIPStr(r))
	returnOK(w, "ok", map[string]string{
		"action": "disable",
	})
}
