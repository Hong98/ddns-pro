package config

// User 登录用户
type User struct {
	Username    string
	Password    string
	TOTPEnabled bool   `yaml:"totpEnabled,omitempty"`
	TOTPSecret  string `yaml:"totpSecret,omitempty"`
}
