package config

// User 登录用户
type User struct {
	Username        string
	Password        string
	Email           string   `yaml:"email,omitempty"`
	TOTPEnabled     bool     `yaml:"totpEnabled,omitempty"`
	TOTPSecret      string   `yaml:"totpSecret,omitempty"`
	TOTPBackupCodes []string `yaml:"totpBackupCodes,omitempty"`
}

// SMTPConfig holds outbound SMTP mail configuration for 2FA recovery.
type SMTPConfig struct {
	Host     string `yaml:"host,omitempty"`
	Port     int    `yaml:"port,omitempty"`
	Username string `yaml:"username,omitempty"`
	Password string `yaml:"password,omitempty"`
	From     string `yaml:"from,omitempty"`
	TLSMode  string `yaml:"tlsMode,omitempty"`
}
