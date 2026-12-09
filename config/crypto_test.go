package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Hong98/ddns-pro/util"
)

func TestConfigTokenEncryptionAtRest(t *testing.T) {
	dir := t.TempDir()
	confPath := filepath.Join(dir, "conf.yaml")
	t.Setenv(util.ConfigFilePathENV, confPath)
	t.Setenv(ConfigKeyENV, "")

	cache.Lock.Lock()
	cache.ConfigSingle = nil
	cache.Err = nil
	cache.Lock.Unlock()

	orig := Config{
		User: User{
			Username:    "admin",
			Password:    "$2a$10$abcdefghijklmnopqrstuvABCDEFGHIJKLMNOPQRSTUVWXYZ01234",
			Email:       "recovery@cui.vn",
			TOTPEnabled: true,
			TOTPSecret:  "JBSWY3DPEHPK3PXP",
		},
		SMTP: SMTPConfig{
			Host:     "smtp.example.com",
			Port:     587,
			Username: "noreply@cui.vn",
			Password: "smtp-secret-password",
			From:     "noreply@cui.vn",
			TLSMode:  "starttls",
		},
		Webhook: Webhook{
			WebhookURL:     "https://api.telegram.org/bot123456:SECRET_BOT_TOKEN/sendMessage",
			WebhookHeaders: "Authorization: Bearer super-secret-header",
		},
		DnsConf: []DnsConfig{
			{
				Name: "CF",
				DNS: DNS{
					Name:     "cloudflare",
					ID:       "cf-zone-id-secret",
					Secret:   "cf-api-token-secret",
					ExtParam: "team-secret",
				},
			},
		},
		NotAllowWanAccess: true,
		Lang:              "vi",
	}

	if err := orig.SaveConfig(); err != nil {
		t.Fatalf("SaveConfig: %v", err)
	}

	rawBytes, err := os.ReadFile(confPath)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	raw := string(rawBytes)
	for _, secret := range []string{
		"cf-zone-id-secret",
		"cf-api-token-secret",
		"team-secret",
		"SECRET_BOT_TOKEN",
		"super-secret-header",
		"JBSWY3DPEHPK3PXP",
		"recovery@cui.vn",
		"smtp-secret-password",
	} {
		if strings.Contains(raw, secret) {
			t.Fatalf("expected %q to be encrypted in YAML, got:\n%s", secret, raw)
		}
	}
	if !strings.Contains(raw, encryptedPrefix) {
		t.Fatalf("expected encryptedPrefix %q in YAML", encryptedPrefix)
	}

	loaded, err := GetConfigCached()
	if err != nil {
		t.Fatalf("GetConfigCached: %v", err)
	}
	if loaded.DnsConf[0].DNS.Secret != "cf-api-token-secret" ||
		loaded.DnsConf[0].DNS.ID != "cf-zone-id-secret" ||
		loaded.WebhookURL != orig.WebhookURL ||
		loaded.WebhookHeaders != orig.WebhookHeaders ||
		loaded.Email != "recovery@cui.vn" ||
		loaded.SMTP.Password != "smtp-secret-password" ||
		loaded.TOTPSecret != "JBSWY3DPEHPK3PXP" {
		t.Fatalf("decrypted config mismatch: %+v", loaded)
	}
}

func TestConfigEncryptionWithEnvMasterKeyAndTamperDetection(t *testing.T) {
	dir := t.TempDir()
	confPath := filepath.Join(dir, "conf.yaml")
	t.Setenv(util.ConfigFilePathENV, confPath)
	t.Setenv(ConfigKeyENV, "my-strong-master-passphrase")

	cache.Lock.Lock()
	cache.ConfigSingle = nil
	cache.Err = nil
	cache.Lock.Unlock()

	cfg := Config{
		DnsConf: []DnsConfig{{DNS: DNS{Name: "alidns", ID: "ak-id", Secret: "ak-secret"}}},
	}
	if err := cfg.SaveConfig(); err != nil {
		t.Fatalf("SaveConfig: %v", err)
	}
	if _, err := os.Stat(configKeyFilePath(confPath)); !os.IsNotExist(err) {
		t.Fatalf("expected no .ddns_pro_key file when %s is set", ConfigKeyENV)
	}

	// Wrong master key must fail decryption and fail closed to LAN-only
	t.Setenv(ConfigKeyENV, "wrong-master-passphrase")
	cache.Lock.Lock()
	cache.ConfigSingle = nil
	cache.Lock.Unlock()
	failedConf, err := GetConfigCached()
	if err == nil {
		t.Fatal("expected GetConfigCached to fail with wrong DDNS_CONFIG_KEY")
	}
	if !failedConf.NotAllowWanAccess {
		t.Fatal("expected GetConfigCached to fail closed with NotAllowWanAccess=true")
	}
}
