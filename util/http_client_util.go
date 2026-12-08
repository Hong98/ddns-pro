package util

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"syscall"
	"time"
)

var (
	alibabaMetadataIP = net.ParseIP("100.100.100.200")
	awsIPv6MetadataIP = net.ParseIP("fd00:ec2::254")
)

// IsBlockedMetadataIP reports whether ip points to a cloud instance metadata or link-local address.
func IsBlockedMetadataIP(ip net.IP) bool {
	if ip == nil {
		return false
	}
	if ip4 := ip.To4(); ip4 != nil {
		return ip4.IsLinkLocalUnicast() || ip4.Equal(alibabaMetadataIP)
	}
	return ip.IsLinkLocalUnicast() || ip.Equal(awsIPv6MetadataIP)
}

func isNonCanonicalIPLiteral(host string) bool {
	parts := strings.Split(host, ".")
	if len(parts) < 1 || len(parts) > 4 {
		return false
	}
	for _, part := range parts {
		if part == "" {
			return false
		}
		if _, err := strconv.ParseUint(part, 0, 32); err != nil {
			return false
		}
	}
	return true
}

// IsBlockedMetadataURL reports whether raw targets a known cloud metadata hostname or IP.
func IsBlockedMetadataURL(raw string) bool {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return true
	}
	host := strings.TrimSuffix(strings.ToLower(u.Hostname()), ".")
	if host == "" {
		return true
	}
	if host == "metadata.google.internal" || host == "metadata.goog" || host == "metadata.azure.internal" {
		return true
	}
	if ip := net.ParseIP(host); ip != nil {
		return IsBlockedMetadataIP(ip)
	}
	return isNonCanonicalIPLiteral(host)
}

// ValidateOutboundURL validates scheme and rejects cloud metadata hosts.
func ValidateOutboundURL(raw string, allowDNS bool) (string, bool) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Host == "" {
		return "", false
	}
	scheme := strings.ToLower(u.Scheme)
	switch scheme {
	case "http", "https":
	case "dns":
		if !allowDNS {
			return "", false
		}
	default:
		return "", false
	}
	if IsBlockedMetadataURL(raw) {
		return "", false
	}
	return scheme, true
}

// SafeDialControl rejects resolved cloud metadata / link-local IPs right before connect(),
// preventing DNS rebinding attacks against IMDS endpoints.
func SafeDialControl(_, address string, _ syscall.RawConn) error {
	host, _, err := net.SplitHostPort(address)
	if err != nil {
		host = address
	}
	if zoneIdx := strings.IndexByte(host, '%'); zoneIdx != -1 {
		host = host[:zoneIdx]
	}
	if ip := net.ParseIP(host); ip != nil && IsBlockedMetadataIP(ip) {
		return fmt.Errorf("blocked connection to metadata/link-local address %s", ip.String())
	}
	return nil
}

// SafeCheckRedirect limits HTTP redirects and rejects redirects to unsafe schemes,
// HTTPS->HTTP downgrades, or metadata targets.
func SafeCheckRedirect(req *http.Request, via []*http.Request) error {
	if len(via) >= 5 {
		return errors.New("stopped after 5 redirects")
	}
	if req.URL == nil || (req.URL.Scheme != "http" && req.URL.Scheme != "https") || IsBlockedMetadataURL(req.URL.String()) {
		return errors.New("disallowed redirect target")
	}
	if len(via) > 0 && via[len(via)-1].URL != nil &&
		strings.EqualFold(via[len(via)-1].URL.Scheme, "https") &&
		!strings.EqualFold(req.URL.Scheme, "https") {
		return errors.New("disallowed HTTPS to HTTP downgrade redirect")
	}
	return nil
}

func safeProxyFromEnvironment(req *http.Request) (*url.URL, error) {
	if req != nil && req.URL != nil && IsBlockedMetadataURL(req.URL.String()) {
		return nil, fmt.Errorf("blocked metadata URL: %s", req.URL.Hostname())
	}
	return http.ProxyFromEnvironment(req)
}

func getLocalAddrFromInterfaceByNetwork(ifaceName, network string) (string, error) {
	iface, err := net.InterfaceByName(ifaceName)
	if err != nil {
		return "", fmt.Errorf("interface %s not found: %v", ifaceName, err)
	}
	addrs, err := iface.Addrs()
	if err != nil {
		return "", fmt.Errorf("get interface %s addresses failed: %v", ifaceName, err)
	}

	hasGlobalUnicast := false
	for _, addr := range addrs {
		ipNet, ok := addr.(*net.IPNet)
		if !ok || !ipNet.IP.IsGlobalUnicast() {
			continue
		}
		hasGlobalUnicast = true
		if isIPMatchedNetwork(ipNet.IP, network) {
			return ipNet.IP.String(), nil
		}
	}
	if hasGlobalUnicast && (network == "tcp4" || network == "tcp6") {
		return "", fmt.Errorf("interface %s has no usable %s address", ifaceName, network)
	}
	return "", fmt.Errorf("interface %s has no usable global-unicast address", ifaceName)
}

func isIPMatchedNetwork(ip net.IP, network string) bool {
	switch network {
	case "tcp4":
		return ip.To4() != nil
	case "tcp6":
		return ip.To16() != nil && ip.To4() == nil
	default:
		return true
	}
}

func localTCPAddr(ip net.IP, network, ifaceName string) *net.TCPAddr {
	addr := &net.TCPAddr{IP: ip}
	if network == "tcp6" && ifaceName != "" {
		addr.Zone = ifaceName
	}
	return addr
}

var dialer = &net.Dialer{
	Timeout:   30 * time.Second,
	KeepAlive: 30 * time.Second,
	Control:   SafeDialControl,
}

// newHTTPDialer creates a dialer that preserves the custom DNS resolver set by SetDNS.
func newHTTPDialer(localAddr *net.TCPAddr) *net.Dialer {
	return &net.Dialer{
		Timeout:   30 * time.Second,
		KeepAlive: 30 * time.Second,
		LocalAddr: localAddr,
		Resolver:  dialer.Resolver,
		Control:   SafeDialControl,
	}
}

func buildTLSConfig() *tls.Config {
	return &tls.Config{
		MinVersion:         tls.VersionTLS12,
		InsecureSkipVerify: insecureSkipVerify,
	}
}

var defaultTransport = &http.Transport{
	// from http.DefaultTransport
	Proxy: safeProxyFromEnvironment,
	DialContext: func(ctx context.Context, network, address string) (net.Conn, error) {
		return dialer.DialContext(ctx, network, address)
	},
	TLSClientConfig:       buildTLSConfig(),
	ForceAttemptHTTP2:     true,
	MaxIdleConns:          100,
	IdleConnTimeout:       90 * time.Second,
	TLSHandshakeTimeout:   10 * time.Second,
	ExpectContinueTimeout: 1 * time.Second,
}

// insecureSkipVerify 全局TLS验证跳过标志
var insecureSkipVerify bool

// CreateHTTPClient Create Default HTTP Client
func CreateHTTPClient() *http.Client {
	return &http.Client{
		Timeout:   30 * time.Second,
		Transport: defaultTransport,
	}
}

// GetLocalAddrFromInterface 根据网卡名称获取本地IP地址
func GetLocalAddrFromInterface(ifaceName string) (string, error) {
	iface, err := net.InterfaceByName(ifaceName)
	if err != nil {
		return "", fmt.Errorf("找不到网卡 %s: %v", ifaceName, err)
	}
	addrs, err := iface.Addrs()
	if err != nil {
		return "", fmt.Errorf("获取网卡 %s 地址失败: %v", ifaceName, err)
	}
	for _, addr := range addrs {
		if ipNet, ok := addr.(*net.IPNet); ok && ipNet.IP.IsGlobalUnicast() {
			return ipNet.IP.String(), nil
		}
	}
	return "", fmt.Errorf("网卡 %s 没有可用的单播地址", ifaceName)
}

// CreateHTTPClientWithInterface 创建绑定指定网卡的HTTP客户端
func CreateHTTPClientWithInterface(ifaceName string) *http.Client {
	if ifaceName == "" {
		return CreateHTTPClient()
	}
	localIP, err := GetLocalAddrFromInterface(ifaceName)
	if err != nil {
		Log("绑定网卡失败, 将使用默认网卡. 网卡: %s, 错误: %v", ifaceName, err)
		return CreateHTTPClient()
	}
	localAddr := &net.TCPAddr{IP: net.ParseIP(localIP)}
	boundDialer := newHTTPDialer(localAddr)
	setLinuxBindToDevice(boundDialer, ifaceName)
	transport := &http.Transport{
		Proxy: safeProxyFromEnvironment,
		DialContext: func(ctx context.Context, network, address string) (net.Conn, error) {
			return boundDialer.DialContext(ctx, network, address)
		},
		TLSClientConfig:       buildTLSConfig(),
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          100,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
	}
	return &http.Client{
		Timeout:   30 * time.Second,
		Transport: transport,
	}
}

// CreateBoundNoProxyHTTPClient 创建无代理且绑定指定网卡的HTTP客户端
func CreateBoundNoProxyHTTPClient(network, ifaceName string) *http.Client {
	if ifaceName == "" {
		return CreateNoProxyHTTPClient(network)
	}
	localIP, err := getLocalAddrFromInterfaceByNetwork(ifaceName, network)
	if err != nil {
		Log("绑定网卡失败, 将使用默认网卡. 网卡: %s, 错误: %v", ifaceName, err)
		return CreateNoProxyHTTPClient(network)
	}
	localAddrIP := net.ParseIP(localIP)
	if localAddrIP == nil {
		Log("绑定网卡失败, 将使用默认网卡. 网卡: %s, 网络: %s, 错误: 本地IP无效: %s", ifaceName, network, localIP)
		return CreateNoProxyHTTPClient(network)
	}
	localAddr := localTCPAddr(localAddrIP, network, ifaceName)
	boundDialer := newHTTPDialer(localAddr)
	setLinuxBindToDevice(boundDialer, ifaceName)
	transport := &http.Transport{
		// no proxy
		DisableKeepAlives: true,
		DialContext: func(ctx context.Context, _, address string) (net.Conn, error) {
			return boundDialer.DialContext(ctx, network, address)
		},
		TLSClientConfig:       buildTLSConfig(),
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          100,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
	}
	return &http.Client{
		Timeout:   30 * time.Second,
		Transport: transport,
	}
}

var noProxyTcp4Transport = &http.Transport{
	// no proxy
	// DisableKeepAlives
	DisableKeepAlives: true,
	// tcp4
	DialContext: func(ctx context.Context, network, address string) (net.Conn, error) {
		return dialer.DialContext(ctx, "tcp4", address)
	},
	TLSClientConfig: buildTLSConfig(),
	// from http.DefaultTransport
	ForceAttemptHTTP2:     true,
	MaxIdleConns:          100,
	IdleConnTimeout:       90 * time.Second,
	TLSHandshakeTimeout:   10 * time.Second,
	ExpectContinueTimeout: 1 * time.Second,
}

var noProxyTcp6Transport = &http.Transport{
	// no proxy
	// DisableKeepAlives
	DisableKeepAlives: true,
	// tcp6
	DialContext: func(ctx context.Context, network, address string) (net.Conn, error) {
		return dialer.DialContext(ctx, "tcp6", address)
	},
	TLSClientConfig: buildTLSConfig(),
	// from http.DefaultTransport
	ForceAttemptHTTP2:     true,
	MaxIdleConns:          100,
	IdleConnTimeout:       90 * time.Second,
	TLSHandshakeTimeout:   10 * time.Second,
	ExpectContinueTimeout: 1 * time.Second,
}

// CreateNoProxyHTTPClient Create NoProxy HTTP Client
func CreateNoProxyHTTPClient(network string) *http.Client {
	if network == "tcp6" {
		return &http.Client{
			Timeout:   30 * time.Second,
			Transport: noProxyTcp6Transport,
		}
	}

	return &http.Client{
		Timeout:   30 * time.Second,
		Transport: noProxyTcp4Transport,
	}
}

// SetInsecureSkipVerify 将所有 http.Transport 的 InsecureSkipVerify 设置为 true
func SetInsecureSkipVerify() {
	insecureSkipVerify = true
	transports := []*http.Transport{defaultTransport, noProxyTcp4Transport, noProxyTcp6Transport}

	for _, transport := range transports {
		transport.TLSClientConfig = buildTLSConfig()
	}
}
