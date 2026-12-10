package config

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/Hong98/ddns-pro/util"
	passwordvalidator "github.com/wagslane/go-password-validator"
	"gopkg.in/yaml.v3"
)

// Ipv4Reg IPv4正则
var Ipv4Reg = regexp.MustCompile(`((25[0-5]|(2[0-4]|1{0,1}[0-9]){0,1}[0-9])\.){3,3}(25[0-5]|(2[0-4]|1{0,1}[0-9]){0,1}[0-9])`)

// Ipv6Reg IPv6正则
// 这里用于从 URL / 命令输出中“抓取”IPv6 字符串，允许包含 IPv4-mapped IPv6，
// 例如 ::ffff:192.168.1.102。最终是否合法由 net.ParseIP 进一步保证会更稳妥，
// 但这里先放宽提取范围，避免因正则过严导致截断或漏匹配。
var Ipv6Reg = regexp.MustCompile(`([0-9A-Fa-f:.]{2,})`)

// DnsConfig 配置
type DnsConfig struct {
	Name string
	Ipv4 struct {
		Enable bool
		// 获取IP类型 url/netInterface
		GetType      string
		URL          string
		NetInterface string
		Cmd          string
		Domains      []string
	}
	Ipv6 struct {
		Enable bool
		// 获取IP类型 url/netInterface
		GetType      string
		URL          string
		NetInterface string
		Cmd          string
		Ipv6Reg      string // ipv6匹配正则表达式
		Domains      []string
	}
	DNS DNS
	TTL string
	// 发送HTTP请求时使用的网卡名称，为空则使用默认网卡
	HttpInterface string
}

// DNS DNS配置
type DNS struct {
	// 名称。如：alidns,webhook
	Name   string
	ID     string
	Secret string
	// ExtParam 扩展参数，用于某些DNS提供商的特殊需求（如Vercel的teamId）
	ExtParam string
	// Proxied Cloudflare 代理状态 ("", "true", "false")
	Proxied string `yaml:"proxied,omitempty"`
}

type Config struct {
	DnsConf []DnsConfig
	User
	Webhook
	SMTP        SMTPConfig `yaml:"smtp,omitempty"`
	NotifyEmail bool       `yaml:"notifyEmail,omitempty"`
	// 禁止公网访问
	NotAllowWanAccess bool
	// 语言
	Lang string
}

// ConfigCache ConfigCache
type cacheType struct {
	ConfigSingle *Config
	Err          error
	Lock         sync.Mutex
}

var cache = &cacheType{}

// GetConfigCached 获得缓存的配置
func GetConfigCached() (conf Config, err error) {
	cache.Lock.Lock()
	defer cache.Lock.Unlock()

	if cache.ConfigSingle != nil {
		return *cache.ConfigSingle, cache.Err
	}

	// init config
	cache.ConfigSingle = &Config{}

	configFilePath := util.GetConfigFilePath()
	_, err = os.Stat(configFilePath)
	if err != nil {
		cache.ConfigSingle.NotAllowWanAccess = true
		cache.Err = err
		return *cache.ConfigSingle, err
	}

	byt, err := os.ReadFile(configFilePath)
	if err != nil {
		util.Log("异常信息: %s", err)
		cache.ConfigSingle.NotAllowWanAccess = true
		cache.Err = err
		return *cache.ConfigSingle, err
	}

	err = yaml.Unmarshal(byt, cache.ConfigSingle)
	if err != nil {
		util.Log("异常信息: %s", err)
		cache.ConfigSingle.NotAllowWanAccess = true
		cache.Err = err
		return *cache.ConfigSingle, err
	}

	if hasEncryptedFields(cache.ConfigSingle) {
		key, keyErr := resolveConfigAESKey(configFilePath, false)
		if keyErr != nil {
			util.Log("异常信息: %s", keyErr)
			cache.ConfigSingle.NotAllowWanAccess = true
			cache.Err = keyErr
			return *cache.ConfigSingle, keyErr
		}
		if decErr := decryptConfigFromStorage(cache.ConfigSingle, key); decErr != nil {
			util.Log("异常信息: %s", decErr)
			cache.ConfigSingle.NotAllowWanAccess = true
			cache.Err = decErr
			return *cache.ConfigSingle, decErr
		}
	}

	// 未填写登录信息, 确保不能从公网访问
	if cache.ConfigSingle.Username == "" && cache.ConfigSingle.Password == "" {
		cache.ConfigSingle.NotAllowWanAccess = true
	}

	// remove err
	cache.Err = nil
	return *cache.ConfigSingle, err
}

// CompatibleConfig 兼容之前的配置文件
func (conf *Config) CompatibleConfig() {
	needsSave := false

	// 如果之前密码不为空且不是bcrypt加密后的密码, 把密码加密并保存
	if conf.Password != "" && !util.IsHashedPassword(conf.Password) {
		hashedPwd, err := util.HashPassword(conf.Password)
		if err == nil {
			conf.Password = hashedPwd
			needsSave = true
		}
	}
	if hasPlaintextSecrets(conf) {
		needsSave = true
	}
	if needsSave {
		_ = conf.SaveConfig()
	}

	// 兼容v5.0.0之前的配置文件
	if len(conf.DnsConf) > 0 {
		return
	}

	configFilePath := util.GetConfigFilePath()
	_, err := os.Stat(configFilePath)
	if err != nil {
		return
	}
	byt, err := os.ReadFile(configFilePath)
	if err != nil {
		return
	}

	dnsConf := &DnsConfig{}
	err = yaml.Unmarshal(byt, dnsConf)
	if err != nil {
		return
	}
	if len(dnsConf.DNS.Name) > 0 {
		cache.Lock.Lock()
		defer cache.Lock.Unlock()
		conf.DnsConf = append(conf.DnsConf, *dnsConf)
		cache.ConfigSingle = conf
	}
}

// SaveConfig 保存配置
func (conf *Config) SaveConfig() (err error) {
	cache.Lock.Lock()
	defer cache.Lock.Unlock()

	configFilePath := util.GetConfigFilePath()
	key, err := resolveConfigAESKey(configFilePath, true)
	if err != nil {
		log.Println(err)
		return err
	}
	encryptedConf, err := encryptConfigForStorage(conf, key)
	if err != nil {
		log.Println(err)
		return err
	}

	byt, err := yaml.Marshal(&encryptedConf)
	if err != nil {
		log.Println(err)
		return err
	}

	err = os.WriteFile(configFilePath, byt, 0600)
	if err != nil {
		log.Println(err)
		return
	}
	_ = os.Chmod(configFilePath, 0600)

	util.Log("配置文件已保存在: %s", configFilePath)

	// 清空配置缓存
	cache.ConfigSingle = nil

	return
}

// 重置密码
func (conf *Config) ResetPassword(newPassword string) {
	// 初始化语言
	util.InitLogLang(conf.Lang)

	// 先检查密码是否安全
	hashedPwd, err := conf.CheckPassword(newPassword)
	if err != nil {
		util.Log(err.Error())
		return
	}

	// 保存配置
	conf.Password = hashedPwd
	_ = conf.SaveConfig()
	_ = ClearEncryptedSession()
	util.Log("用户名 %s 的密码已重置成功! 请重启ddns-pro", conf.Username)
}

// Reset2FA disables two-factor authentication on the configuration file.
func (conf *Config) Reset2FA() {
	util.InitLogLang(conf.Lang)
	conf.TOTPEnabled = false
	conf.TOTPSecret = ""
	conf.TOTPBackupCodes = nil
	_ = conf.SaveConfig()
	_ = ClearEncryptedSession()
	util.Log("已重置两步验证! 请重启ddns-pro")
}

// CheckPassword 检查密码
func (conf *Config) CheckPassword(newPassword string) (hashedPwd string, err error) {
	var minEntropyBits float64 = 50
	if conf.NotAllowWanAccess {
		minEntropyBits = 40
	}
	err = passwordvalidator.Validate(newPassword, minEntropyBits)
	if err != nil {
		return "", errors.New(util.LogStr("密码不安全！尝试使用更复杂的密码"))
	}

	// 加密密码
	hashedPwd, err = util.HashPassword(newPassword)
	if err != nil {
		return "", errors.New(util.LogStr("异常信息: %s", err.Error()))
	}
	return
}

func (conf *DnsConfig) getIpv4AddrFromInterface() string {
	ipv4, _, err := GetNetInterface()
	if err != nil {
		util.Log("从网卡获得IPv4失败")
		return ""
	}

	for _, netInterface := range ipv4 {
		if netInterface.Name == conf.Ipv4.NetInterface && len(netInterface.Address) > 0 {
			return netInterface.Address[0]
		}
	}

	util.Log("从网卡中获得IPv4失败! 网卡名: %s", conf.Ipv4.NetInterface)
	return ""
}

func extractTraceIP(body string) string {
	for _, line := range strings.Split(body, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "ip=") {
			return strings.TrimSpace(strings.TrimPrefix(line, "ip="))
		}
	}
	return ""
}

func fetchIPFromURL(client *http.Client, targetURL string, extract func(string) string) (string, string, error) {
	c := *client
	c.CheckRedirect = util.SafeCheckRedirect
	resp, err := c.Get(targetURL)
	if err != nil {
		return "", "", util.SanitizeError(err)
	}
	defer resp.Body.Close()

	lr := io.LimitReader(resp.Body, 1024000)
	body, err := io.ReadAll(lr)
	if err != nil {
		return "", "", err
	}
	bodyStr := string(body)
	if traceIP := extractTraceIP(bodyStr); traceIP != "" {
		return extract(traceIP), bodyStr, nil
	}
	return extract(bodyStr), bodyStr, nil
}

func fetchIPFromDNS(network, httpInterface, rawURL string) (string, error) {
	parsedURL, err := url.Parse(rawURL)
	if err != nil || parsedURL.Host == "" {
		return "", fmt.Errorf("invalid dns url: %s", rawURL)
	}
	queryDomain := strings.Trim(strings.TrimSpace(parsedURL.Path), "/")
	if queryDomain == "" {
		return "", fmt.Errorf("missing domain in dns url: %s", rawURL)
	}

	resolverAddr := parsedURL.Host
	if _, _, splitErr := net.SplitHostPort(resolverAddr); splitErr != nil {
		resolverAddr = net.JoinHostPort(resolverAddr, "53")
	}

	dialNetwork := "udp4"
	lookupNetwork := "ip4"
	if network == "tcp6" {
		dialNetwork = "udp6"
		lookupNetwork = "ip6"
	}

	dialer := &net.Dialer{Timeout: 5 * time.Second, Control: util.SafeDialControl}
	if httpInterface != "" {
		ipv4, ipv6, ifErr := GetNetInterface()
		if ifErr == nil {
			ifaces := ipv4
			if network == "tcp6" {
				ifaces = ipv6
			}
			for _, item := range ifaces {
				if item.Name == httpInterface && len(item.Address) > 0 {
					if localIP := net.ParseIP(item.Address[0]); localIP != nil {
						dialer.LocalAddr = &net.UDPAddr{IP: localIP}
					}
					break
				}
			}
		}
	}

	resolver := &net.Resolver{
		PreferGo: true,
		Dial: func(ctx context.Context, _, _ string) (net.Conn, error) {
			return dialer.DialContext(ctx, dialNetwork, resolverAddr)
		},
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	ips, err := resolver.LookupIP(ctx, lookupNetwork, queryDomain)
	if err != nil {
		return "", err
	}
	for _, ip := range ips {
		if network == "tcp6" {
			if ip.To4() == nil {
				return ip.String(), nil
			}
		} else if ip4 := ip.To4(); ip4 != nil {
			return ip4.String(), nil
		}
	}
	return "", fmt.Errorf("no matching IP for %s", queryDomain)
}

// APIHealthStatus lưu trạng thái kiểm tra trực tiếp gần nhất của một API lấy IP.
type APIHealthStatus struct {
	OK        bool   `json:"ok"`
	IP        string `json:"ip,omitempty"`
	Error     string `json:"error,omitempty"`
	CheckedAt int64  `json:"checkedAt"`
}

var (
	apiHealthMu  sync.RWMutex
	apiHealthMap = map[string]map[string]APIHealthStatus{
		"ipv4": {},
		"ipv6": {},
	}
)

func normalizeIPVersionKey(ipVersionOrLabel string) string {
	if strings.EqualFold(ipVersionOrLabel, "ipv6") {
		return "ipv6"
	}
	return "ipv4"
}

func recordAPIHealth(ipVersion, targetURL string, ok bool, ip, errMsg string) APIHealthStatus {
	ver := normalizeIPVersionKey(ipVersion)
	trimmed := strings.TrimSpace(targetURL)
	status := APIHealthStatus{
		OK:        ok,
		IP:        strings.TrimSpace(ip),
		Error:     strings.TrimSpace(errMsg),
		CheckedAt: time.Now().UnixMilli(),
	}
	if trimmed == "" {
		return status
	}
	apiHealthMu.Lock()
	if apiHealthMap[ver] == nil {
		apiHealthMap[ver] = make(map[string]APIHealthStatus)
	}
	apiHealthMap[ver][trimmed] = status
	apiHealthMu.Unlock()
	return status
}

// GetAPIHealthSnapshot trả về bản sao trạng thái trực tiếp gần nhất của các API lấy IP.
func GetAPIHealthSnapshot() map[string]map[string]APIHealthStatus {
	apiHealthMu.RLock()
	defer apiHealthMu.RUnlock()

	snapshot := map[string]map[string]APIHealthStatus{
		"ipv4": make(map[string]APIHealthStatus, len(apiHealthMap["ipv4"])),
		"ipv6": make(map[string]APIHealthStatus, len(apiHealthMap["ipv6"])),
	}
	for k, v := range apiHealthMap["ipv4"] {
		snapshot["ipv4"][k] = v
	}
	for k, v := range apiHealthMap["ipv6"] {
		snapshot["ipv6"][k] = v
	}
	return snapshot
}

func probeSingleIPURL(network, httpInterface string, client *http.Client, targetURL, ipLabel string, extract func(string) string) (string, string, APIHealthStatus, error) {
	u := strings.TrimSpace(targetURL)
	if u == "" {
		err := errors.New("empty url")
		return "", "", APIHealthStatus{}, err
	}
	scheme, valid := util.ValidateOutboundURL(u, true)
	if !valid {
		err := errors.New("invalid or blocked url")
		status := recordAPIHealth(ipLabel, u, false, "", err.Error())
		return "", "", status, err
	}
	if scheme == "dns" {
		ip, err := fetchIPFromDNS(network, httpInterface, u)
		if err != nil {
			sanitized := util.SanitizeError(err)
			status := recordAPIHealth(ipLabel, u, false, "", sanitized.Error())
			return "", "", status, sanitized
		}
		if ip == "" {
			err := errors.New("no matching IP in DNS response")
			status := recordAPIHealth(ipLabel, u, false, "", err.Error())
			return "", "", status, err
		}
		status := recordAPIHealth(ipLabel, u, true, ip, "")
		return ip, "", status, nil
	}

	if client == nil {
		client = util.CreateBoundNoProxyHTTPClient(network, httpInterface)
	}
	result, bodyStr, err := fetchIPFromURL(client, u, extract)
	if err != nil {
		sanitized := util.SanitizeError(err)
		status := recordAPIHealth(ipLabel, u, false, "", sanitized.Error())
		return "", bodyStr, status, sanitized
	}
	if result == "" {
		status := recordAPIHealth(ipLabel, u, false, "", "no IP found in response")
		return "", bodyStr, status, nil
	}
	status := recordAPIHealth(ipLabel, u, true, result, "")
	return result, bodyStr, status, nil
}

func fetchIPFromURLs(network, httpInterface, rawURLs, ipLabel string, extract func(string) string) (string, string) {
	var client *http.Client
	for _, raw := range strings.Split(rawURLs, ",") {
		u := strings.TrimSpace(raw)
		if u == "" {
			continue
		}
		scheme, valid := util.ValidateOutboundURL(u, true)
		if valid && scheme != "dns" && client == nil {
			client = util.CreateBoundNoProxyHTTPClient(network, httpInterface)
		}
		result, bodyStr, _, err := probeSingleIPURL(network, httpInterface, client, u, ipLabel, extract)
		safeU := util.SanitizeURLForLog(u)
		if err != nil {
			util.Log("通过接口获取"+ipLabel+"失败! 接口地址: %s", safeU)
			if !strings.Contains(err.Error(), "invalid or blocked url") {
				util.Log("异常信息: %s", err)
			}
			continue
		}
		if result == "" {
			util.Log("获取"+ipLabel+"结果失败! 接口: %s ,返回值: %s", safeU, bodyStr)
			continue
		}
		return result, u
	}
	return "", ""
}

// ProbePublicIPURLs kiểm tra đồng thời danh sách URL API lấy IP với tối đa 6 luồng và timeout 6 giây mỗi kết nối.
func ProbePublicIPURLs(ipVersion, httpInterface string, urls []string) map[string]APIHealthStatus {
	network := "tcp4"
	ipLabel := "IPv4"
	extract := Ipv4Reg.FindString
	if strings.EqualFold(ipVersion, "ipv6") {
		network = "tcp6"
		ipLabel = "IPv6"
		extract = findIPv6InText
	}

	unique := make([]string, 0, len(urls))
	seen := make(map[string]struct{}, len(urls))
	for _, raw := range urls {
		u := strings.TrimSpace(raw)
		if u == "" {
			continue
		}
		if _, ok := seen[u]; ok {
			continue
		}
		seen[u] = struct{}{}
		unique = append(unique, u)
	}

	results := make(map[string]APIHealthStatus, len(unique))
	if len(unique) == 0 {
		return results
	}

	baseClient := util.CreateBoundNoProxyHTTPClient(network, httpInterface)
	probeClient := *baseClient
	probeClient.Timeout = 6 * time.Second

	const maxWorkers = 6
	sem := make(chan struct{}, maxWorkers)
	var wg sync.WaitGroup
	var resMu sync.Mutex

	for _, targetURL := range unique {
		wg.Add(1)
		sem <- struct{}{}
		go func(u string) {
			defer wg.Done()
			defer func() { <-sem }()
			_, _, status, _ := probeSingleIPURL(network, httpInterface, &probeClient, u, ipLabel, extract)
			resMu.Lock()
			results[u] = status
			resMu.Unlock()
		}(targetURL)
	}
	wg.Wait()
	return results
}

// TestPublicIP tests the configured API URLs for the specified IP version ("ipv4" or "ipv6")
// and returns the first resolved IP address and the responding API URL.
func (conf *DnsConfig) TestPublicIP(ipVersion string) (string, string) {
	if strings.EqualFold(ipVersion, "ipv6") {
		return fetchIPFromURLs("tcp6", conf.HttpInterface, conf.Ipv6.URL, "IPv6", findIPv6InText)
	}
	return fetchIPFromURLs("tcp4", conf.HttpInterface, conf.Ipv4.URL, "IPv4", Ipv4Reg.FindString)
}

func (conf *DnsConfig) getIpv4AddrFromUrl() string {
	ip, _ := fetchIPFromURLs("tcp4", conf.HttpInterface, conf.Ipv4.URL, "IPv4", Ipv4Reg.FindString)
	return ip
}

func findIPv6InText(text string) string {
	for _, candidate := range Ipv6Reg.FindAllString(text, -1) {
		if ip := net.ParseIP(candidate); ip != nil && ip.To4() == nil {
			return candidate
		}
	}
	return ""
}

const DisableCmdENV = "DDNS_DISABLE_CMD"

// IsCmdDisabled reports whether OS shell command execution for IP lookup is disabled.
func IsCmdDisabled() bool {
	val := strings.TrimSpace(os.Getenv(DisableCmdENV))
	return strings.EqualFold(val, "true") || val == "1" || strings.EqualFold(val, "yes")
}

func (conf *DnsConfig) getAddrFromCmd(addrType string) string {
	if IsCmdDisabled() {
		util.Log("已禁用通过系统命令获取IP")
		return ""
	}
	var cmd string
	var comp *regexp.Regexp
	if addrType == "IPv4" {
		cmd = conf.Ipv4.Cmd
		comp = Ipv4Reg
	} else {
		cmd = conf.Ipv6.Cmd
		comp = Ipv6Reg
	}
	// cmd is empty
	if cmd == "" {
		return ""
	}
	// run cmd with proper shell and execution timeout
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	var execCmd *exec.Cmd
	if runtime.GOOS == "windows" {
		execCmd = exec.CommandContext(ctx, "powershell", "-Command", cmd)
	} else {
		// If Bash does not exist, use sh
		_, err := exec.LookPath("bash")
		if err != nil {
			execCmd = exec.CommandContext(ctx, "sh", "-c", cmd)
		} else {
			execCmd = exec.CommandContext(ctx, "bash", "-c", cmd)
		}
	}
	// run cmd
	out, err := execCmd.CombinedOutput()
	if err != nil {
		util.Log("获取%s结果失败! 未能成功执行命令：%s, 错误：%q, 退出状态码：%s", addrType, execCmd.String(), out, err)
		return ""
	}
	str := string(out)
	// get result
	result := ""
	if addrType == "IPv4" {
		result = comp.FindString(str)
	} else {
		result = findIPv6InText(str)
	}
	if result == "" {
		util.Log("获取%s结果失败! 命令: %s, 标准输出: %q", addrType, execCmd.String(), str)
	}
	return result
}

// GetIpv4Addr 获得IPv4地址
func (conf *DnsConfig) GetIpv4Addr() string {
	// 判断从哪里获取IP
	switch conf.Ipv4.GetType {
	case "netInterface":
		// 从网卡获取 IP
		return conf.getIpv4AddrFromInterface()
	case "url":
		// 从 URL 获取 IP
		return conf.getIpv4AddrFromUrl()
	case "cmd":
		// 从命令行获取 IP
		return conf.getAddrFromCmd("IPv4")
	default:
		log.Println("IPv4's get IP method is unknown")
		return "" // unknown type
	}
}

func (conf *DnsConfig) getIpv6AddrFromInterface() string {
	_, ipv6, err := GetNetInterface()
	if err != nil {
		util.Log("从网卡获得IPv6失败")
		return ""
	}

	for _, netInterface := range ipv6 {
		if netInterface.Name == conf.Ipv6.NetInterface && len(netInterface.Address) > 0 {
			if conf.Ipv6.Ipv6Reg != "" {
				// 匹配第几个IPv6
				if match, err := regexp.MatchString(`^@\d+$`, conf.Ipv6.Ipv6Reg); err == nil && match {
					num, err := strconv.Atoi(conf.Ipv6.Ipv6Reg[1:])
					if err == nil {
						if num > 0 {
							if num <= len(netInterface.Address) {
								return netInterface.Address[num-1]
							}
							util.Log("未找到第 %d 个IPv6地址! 将使用第一个IPv6地址", num)
							return netInterface.Address[0]
						}
						util.Log("IPv6匹配表达式 %s 不正确! 最小从1开始", conf.Ipv6.Ipv6Reg)
						return ""
					}
				}
				// 正则表达式匹配
				util.Log("IPv6将使用正则表达式 %s 进行匹配", conf.Ipv6.Ipv6Reg)
				for i := 0; i < len(netInterface.Address); i++ {
					matched, err := regexp.MatchString(conf.Ipv6.Ipv6Reg, netInterface.Address[i])
					if matched && err == nil {
						util.Log("匹配成功! 匹配到地址: %s", netInterface.Address[i])
						return netInterface.Address[i]
					}
				}
				util.Log("没有匹配到任何一个IPv6地址, 将使用第一个地址")
			}
			return netInterface.Address[0]
		}
	}

	util.Log("从网卡中获得IPv6失败! 网卡名: %s", conf.Ipv6.NetInterface)
	return ""
}

func (conf *DnsConfig) getIpv6AddrFromUrl() string {
	ip, _ := fetchIPFromURLs("tcp6", conf.HttpInterface, conf.Ipv6.URL, "IPv6", findIPv6InText)
	return ip
}

// GetIpv6Addr 获得IPv6地址
func (conf *DnsConfig) GetIpv6Addr() (result string) {
	// 判断从哪里获取IP
	switch conf.Ipv6.GetType {
	case "netInterface":
		// 从网卡获取 IP
		return conf.getIpv6AddrFromInterface()
	case "url":
		// 从 URL 获取 IP
		return conf.getIpv6AddrFromUrl()
	case "cmd":
		// 从命令行获取 IP
		return conf.getAddrFromCmd("IPv6")
	default:
		log.Println("IPv6's get IP method is unknown")
		return "" // unknown type
	}
}

// GetHTTPClient 获得HTTP客户端，如果配置了HttpInterface则绑定到指定网卡
func (conf *DnsConfig) GetHTTPClient() *http.Client {
	return util.CreateHTTPClientWithInterface(conf.HttpInterface)
}
