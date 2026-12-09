package config

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"strings"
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
