package util

import (
	"net"
	"net/http"
	"strings"
)

// IsPrivateNetwork 是否为私有地址
// https://en.wikipedia.org/wiki/Private_network
func IsPrivateNetwork(remoteAddr string) bool {
	// removing optional port from remoteAddr
	if strings.HasPrefix(remoteAddr, "[") { // ipv6
		if index := strings.LastIndex(remoteAddr, "]"); index != -1 {
			remoteAddr = remoteAddr[1:index]
		} else {
			return false
		}
	} else { // ipv4
		if index := strings.LastIndex(remoteAddr, ":"); index != -1 {
			remoteAddr = remoteAddr[:index]
		}
	}

	if ip := net.ParseIP(remoteAddr); ip != nil {
		return ip.IsLoopback() || // 127/8, ::1
			ip.IsPrivate() || // 10/8, 172.16/12, 192.168/16, fc00::/7
			ip.IsLinkLocalUnicast() // 169.254/16, fe80::/10
	}

	return false
}

// IsRequestFromPrivateNetwork reports whether the HTTP request originates from a private network,
// also inspecting common reverse-proxy forwarding headers when RemoteAddr is private/loopback
// so Docker bridge / local reverse proxies cannot mask public WAN clients.
func IsRequestFromPrivateNetwork(r *http.Request) bool {
	if r == nil {
		return false
	}
	if !IsPrivateNetwork(r.RemoteAddr) {
		return false
	}

	for _, headerName := range []string{"CF-Connecting-IP", "True-Client-IP", "X-Real-IP"} {
		if val := strings.TrimSpace(r.Header.Get(headerName)); val != "" {
			if !IsPrivateNetwork(val) {
				return false
			}
		}
	}

	if xff := strings.TrimSpace(r.Header.Get("X-Forwarded-For")); xff != "" {
		for _, part := range strings.Split(xff, ",") {
			ipStr := strings.TrimSpace(part)
			if ipStr != "" && !IsPrivateNetwork(ipStr) {
				return false
			}
		}
	}

	if forwarded := strings.TrimSpace(r.Header.Get("Forwarded")); forwarded != "" {
		for _, entry := range strings.Split(forwarded, ",") {
			for _, param := range strings.Split(entry, ";") {
				kv := strings.SplitN(strings.TrimSpace(param), "=", 2)
				if len(kv) == 2 && strings.EqualFold(strings.TrimSpace(kv[0]), "for") {
					val := strings.Trim(strings.TrimSpace(kv[1]), `"`)
					if val != "" && !strings.HasPrefix(val, "_") && !IsPrivateNetwork(val) {
						return false
					}
				}
			}
		}
	}

	return true
}

func sanitizeHeaderForLog(val string) string {
	val = strings.Map(func(r rune) rune {
		if r < 0x20 || r == 0x7f {
			return ' '
		}
		return r
	}, val)
	val = strings.TrimSpace(val)
	if len(val) > 128 {
		return val[:128] + "..."
	}
	return val
}

// GetRequestIPStr get IP string from request
func GetRequestIPStr(r *http.Request) (addr string) {
	addr = "Remote: " + r.RemoteAddr
	if realIP := sanitizeHeaderForLog(r.Header.Get("X-Real-IP")); realIP != "" {
		addr = addr + " ,Real-IP: " + realIP
	}
	if xff := sanitizeHeaderForLog(r.Header.Get("X-Forwarded-For")); xff != "" {
		addr = addr + " ,Forwarded-For: " + xff
	}
	return addr
}
