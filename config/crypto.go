package config

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/Hong98/ddns-pro/util"
)

const (
	// ConfigKeyENV allows supplying an explicit master secret for encrypting tokens in config YAML.
	ConfigKeyENV    = "DDNS_CONFIG_KEY"
	encryptedPrefix = "enc:v1:"
)

func configKeyFilePath(configPath string) string {
	dir := filepath.Dir(configPath)
	return filepath.Join(dir, ".ddns_pro_key")
}

func resolveConfigAESKey(configPath string, createIfMissing bool) ([]byte, error) {
	if envKey := strings.TrimSpace(os.Getenv(ConfigKeyENV)); envKey != "" {
		sum := sha256.Sum256([]byte(envKey))
		return sum[:], nil
	}

	keyPath := configKeyFilePath(configPath)
	raw, err := os.ReadFile(keyPath)
	if err == nil {
		trimmed := strings.TrimSpace(string(raw))
		if decoded, decErr := hex.DecodeString(trimmed); decErr == nil && len(decoded) == 32 {
			return decoded, nil
		}
		if len(raw) == 32 {
			return raw, nil
		}
		return nil, errors.New("invalid config encryption key format")
	}
	if !os.IsNotExist(err) || !createIfMissing {
		return nil, err
	}

	var key [32]byte
	if _, randErr := rand.Read(key[:]); randErr != nil {
		return nil, randErr
	}
	encoded := hex.EncodeToString(key[:]) + "\n"
	if writeErr := os.WriteFile(keyPath, []byte(encoded), 0600); writeErr != nil {
		return nil, writeErr
	}
	_ = os.Chmod(keyPath, 0600)
	return key[:], nil
}

func encryptSecretValue(plaintext string, key []byte) (string, error) {
	if plaintext == "" || strings.HasPrefix(plaintext, encryptedPrefix) {
		return plaintext, nil
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return "", err
	}
	ciphertext := gcm.Seal(nonce, nonce, []byte(plaintext), nil)
	return encryptedPrefix + base64.StdEncoding.EncodeToString(ciphertext), nil
}

func decryptSecretValue(val string, key []byte) (string, error) {
	if !strings.HasPrefix(val, encryptedPrefix) {
		return val, nil
	}
	payload, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(val, encryptedPrefix))
	if err != nil {
		return "", err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonceSize := gcm.NonceSize()
	if len(payload) < nonceSize {
		return "", errors.New("ciphertext too short")
	}
	plaintext, err := gcm.Open(nil, payload[:nonceSize], payload[nonceSize:], nil)
	if err != nil {
		return "", err
	}
	return string(plaintext), nil
}

func hasEncryptedFields(conf *Config) bool {
	if strings.HasPrefix(conf.Email, encryptedPrefix) ||
		strings.HasPrefix(conf.TOTPSecret, encryptedPrefix) ||
		strings.HasPrefix(conf.SMTP.Password, encryptedPrefix) ||
		strings.HasPrefix(conf.WebhookURL, encryptedPrefix) ||
		strings.HasPrefix(conf.WebhookRequestBody, encryptedPrefix) ||
		strings.HasPrefix(conf.WebhookHeaders, encryptedPrefix) {
		return true
	}
	for _, dc := range conf.DnsConf {
		if strings.HasPrefix(dc.DNS.ID, encryptedPrefix) ||
			strings.HasPrefix(dc.DNS.Secret, encryptedPrefix) ||
			strings.HasPrefix(dc.DNS.ExtParam, encryptedPrefix) {
			return true
		}
	}
	return false
}

func hasPlaintextSecrets(conf *Config) bool {
	for _, s := range []string{conf.Email, conf.TOTPSecret, conf.SMTP.Password, conf.WebhookURL, conf.WebhookRequestBody, conf.WebhookHeaders} {
		if s != "" && !strings.HasPrefix(s, encryptedPrefix) {
			return true
		}
	}
	for _, dc := range conf.DnsConf {
		for _, s := range []string{dc.DNS.ID, dc.DNS.Secret, dc.DNS.ExtParam} {
			if s != "" && !strings.HasPrefix(s, encryptedPrefix) {
				return true
			}
		}
	}
	return false
}

func encryptConfigForStorage(conf *Config, key []byte) (Config, error) {
	out := *conf
	out.DnsConf = make([]DnsConfig, len(conf.DnsConf))
	copy(out.DnsConf, conf.DnsConf)

	var err error
	if out.Email, err = encryptSecretValue(out.Email, key); err != nil {
		return Config{}, err
	}
	if out.TOTPSecret, err = encryptSecretValue(out.TOTPSecret, key); err != nil {
		return Config{}, err
	}
	if out.SMTP.Password, err = encryptSecretValue(out.SMTP.Password, key); err != nil {
		return Config{}, err
	}
	if out.WebhookURL, err = encryptSecretValue(out.WebhookURL, key); err != nil {
		return Config{}, err
	}
	if out.WebhookRequestBody, err = encryptSecretValue(out.WebhookRequestBody, key); err != nil {
		return Config{}, err
	}
	if out.WebhookHeaders, err = encryptSecretValue(out.WebhookHeaders, key); err != nil {
		return Config{}, err
	}
	for i := range out.DnsConf {
		if out.DnsConf[i].DNS.ID, err = encryptSecretValue(out.DnsConf[i].DNS.ID, key); err != nil {
			return Config{}, err
		}
		if out.DnsConf[i].DNS.Secret, err = encryptSecretValue(out.DnsConf[i].DNS.Secret, key); err != nil {
			return Config{}, err
		}
		if out.DnsConf[i].DNS.ExtParam, err = encryptSecretValue(out.DnsConf[i].DNS.ExtParam, key); err != nil {
			return Config{}, err
		}
	}
	return out, nil
}

func decryptConfigFromStorage(conf *Config, key []byte) error {
	var err error
	if conf.Email, err = decryptSecretValue(conf.Email, key); err != nil {
		return err
	}
	if conf.TOTPSecret, err = decryptSecretValue(conf.TOTPSecret, key); err != nil {
		return err
	}
	if conf.SMTP.Password, err = decryptSecretValue(conf.SMTP.Password, key); err != nil {
		return err
	}
	if conf.WebhookURL, err = decryptSecretValue(conf.WebhookURL, key); err != nil {
		return err
	}
	if conf.WebhookRequestBody, err = decryptSecretValue(conf.WebhookRequestBody, key); err != nil {
		return err
	}
	if conf.WebhookHeaders, err = decryptSecretValue(conf.WebhookHeaders, key); err != nil {
		return err
	}
	for i := range conf.DnsConf {
		if conf.DnsConf[i].DNS.ID, err = decryptSecretValue(conf.DnsConf[i].DNS.ID, key); err != nil {
			return err
		}
		if conf.DnsConf[i].DNS.Secret, err = decryptSecretValue(conf.DnsConf[i].DNS.Secret, key); err != nil {
			return err
		}
		if conf.DnsConf[i].DNS.ExtParam, err = decryptSecretValue(conf.DnsConf[i].DNS.ExtParam, key); err != nil {
			return err
		}
	}
	return nil
}

// MaxPersistedSessions caps the number of concurrent encrypted sessions stored on disk.
const MaxPersistedSessions = 8

// PersistedSession represents one encrypted active web session record.
type PersistedSession struct {
	ID          string `json:"id"`
	Token       string `json:"token"`
	CSRFToken   string `json:"csrfToken"`
	Username    string `json:"username"`
	ClientIP    string `json:"clientIp,omitempty"`
	UserAgent   string `json:"userAgent,omitempty"`
	CreatedUnix int64  `json:"createdUnix,omitempty"`
	LastSeen    int64  `json:"lastSeenUnix,omitempty"`
	ExpiresUnix int64  `json:"expiresUnix"`
}

// SessionIDForToken derives a short non-reversible identifier for UI/revocation display.
func SessionIDForToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:6])
}

func sessionFilePath(configPath string) string {
	return filepath.Join(filepath.Dir(configPath), ".ddns_pro_session")
}

// SaveEncryptedSessions stores up to MaxPersistedSessions unexpired sessions encrypted alongside config.
func SaveEncryptedSessions(sessions []PersistedSession) error {
	now := time.Now()
	valid := make([]PersistedSession, 0, len(sessions))
	seen := make(map[string]struct{}, len(sessions))
	for _, s := range sessions {
		if s.Token == "" || s.CSRFToken == "" || s.Username == "" || !time.Unix(0, s.ExpiresUnix).After(now) {
			continue
		}
		if _, dup := seen[s.Token]; dup {
			continue
		}
		seen[s.Token] = struct{}{}
		if s.ID == "" {
			s.ID = SessionIDForToken(s.Token)
		}
		if s.CreatedUnix == 0 {
			s.CreatedUnix = now.UnixNano()
		}
		if s.LastSeen == 0 {
			s.LastSeen = s.CreatedUnix
		}
		valid = append(valid, s)
	}
	if len(valid) == 0 {
		return ClearEncryptedSession()
	}

	sort.SliceStable(valid, func(i, j int) bool {
		if valid[i].LastSeen != valid[j].LastSeen {
			return valid[i].LastSeen > valid[j].LastSeen
		}
		return valid[i].CreatedUnix > valid[j].CreatedUnix
	})
	if len(valid) > MaxPersistedSessions {
		valid = valid[:MaxPersistedSessions]
	}

	configPath := util.GetConfigFilePath()
	key, err := resolveConfigAESKey(configPath, true)
	if err != nil {
		return err
	}
	payload, err := json.Marshal(valid)
	if err != nil {
		return err
	}
	enc, err := encryptSecretValue(string(payload), key)
	if err != nil {
		return err
	}
	sessPath := sessionFilePath(configPath)
	if err := os.WriteFile(sessPath, []byte(enc), 0600); err != nil {
		return err
	}
	_ = os.Chmod(sessPath, 0600)
	return nil
}

// LoadEncryptedSessions reads and decrypts all unexpired persisted sessions (supporting legacy single-object files).
func LoadEncryptedSessions() ([]PersistedSession, bool) {
	configPath := util.GetConfigFilePath()
	raw, err := os.ReadFile(sessionFilePath(configPath))
	if err != nil {
		return nil, false
	}
	key, err := resolveConfigAESKey(configPath, false)
	if err != nil {
		util.Log("Không thể tải khóa giải mã phiên đăng nhập: %v", err)
		return nil, false
	}
	plain, err := decryptSecretValue(strings.TrimSpace(string(raw)), key)
	if err != nil {
		util.Log("Không thể giải mã phiên đăng nhập đã lưu: %v", err)
		return nil, false
	}

	var list []PersistedSession
	if err := json.Unmarshal([]byte(plain), &list); err != nil {
		var single PersistedSession
		if errSingle := json.Unmarshal([]byte(plain), &single); errSingle != nil {
			util.Log("Dữ liệu phiên đăng nhập đã lưu không hợp lệ: %v", err)
			return nil, false
		}
		list = []PersistedSession{single}
	}

	now := time.Now()
	out := make([]PersistedSession, 0, len(list))
	for _, s := range list {
		exp := time.Unix(0, s.ExpiresUnix)
		if s.Token == "" || s.CSRFToken == "" || s.Username == "" || !exp.After(now) {
			continue
		}
		if s.ID == "" {
			s.ID = SessionIDForToken(s.Token)
		}
		if s.CreatedUnix == 0 {
			s.CreatedUnix = now.UnixNano()
		}
		if s.LastSeen == 0 {
			s.LastSeen = s.CreatedUnix
		}
		out = append(out, s)
	}
	return out, len(out) > 0
}

// SaveEncryptedSession stores a single active login session encrypted alongside .ddns_pro_config.yaml.
func SaveEncryptedSession(token, csrfToken, username string, expires time.Time) error {
	if token == "" || csrfToken == "" || username == "" || !expires.After(time.Now()) {
		return nil
	}
	nowUnix := time.Now().UnixNano()
	return SaveEncryptedSessions([]PersistedSession{{
		ID:          SessionIDForToken(token),
		Token:       token,
		CSRFToken:   csrfToken,
		Username:    username,
		CreatedUnix: nowUnix,
		LastSeen:    nowUnix,
		ExpiresUnix: expires.UnixNano(),
	}})
}

// LoadEncryptedSession reads the newest persisted session if present and unexpired.
func LoadEncryptedSession() (token, csrfToken, username string, expires time.Time, ok bool) {
	sessions, ok := LoadEncryptedSessions()
	if !ok || len(sessions) == 0 {
		return "", "", "", time.Time{}, false
	}
	s := sessions[0]
	return s.Token, s.CSRFToken, s.Username, time.Unix(0, s.ExpiresUnix), true
}

// ClearEncryptedSession removes the persisted session file on logout or credential reset.
func ClearEncryptedSession() error {
	err := os.Remove(sessionFilePath(util.GetConfigFilePath()))
	if os.IsNotExist(err) {
		return nil
	}
	return err
}
