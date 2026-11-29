package internal

import (
	"log/slog"

	"go.yaml.in/yaml/v4"
)

type ServerConfig struct {
	Ip   string `yaml:"ip"`
	Port string `yaml:"port"`
}

type AuthConfig struct {
	MinUserLen int `yaml:"min_user_len"`
	MaxUserLen int `yaml:"max_user_len"`
	MinPassLen int `yaml:"min_pass_len"`
	MaxPassLen int `yaml:"max_pass_len"`
}

type CookieConfig struct {
	UserIdKey   string `yaml:"user_id_key"`
	UserNameKey string `yaml:"user_name_key"`
	Domain      string `yaml:"domain"`
	Age         int    `yaml:"age"`
	Secure      bool   `yaml:"secure"`
}

type MessageConfig struct {
	MaxSize int64 `yaml:"max_size"`
	MaxLen  int64 `yaml:"max_len"`
}

type DatabaseConfig struct {
	HealthCheckAttempts int `yaml:"health_check_attempts"`
	Interval            int `yaml:"interval"`
	IntervalEachAttempt int `yaml:"interval_each_attempt"`
	MessageQueryLimit   int `yaml:"msg_query_limit"`
}

type GroupConfig struct {
	MinLen int `yaml:"min_len"`
	MaxLen int `yaml:"max_len"`
}

type Config struct {
	Server   ServerConfig   `yaml:"server"`
	Auth     AuthConfig     `yaml:"auth"`
	Cookie   CookieConfig   `yaml:"cookie"`
	Message  MessageConfig  `yaml:"message"`
	Database DatabaseConfig `yaml:"database"`
	Group    GroupConfig    `yaml:"group"`
}

// call this function once in the main function and passed `Config` and inject to other instance as dependency
func LoadConfig(content []byte) (Config, error) {
	var config Config
	if err := yaml.Load(content, &config, yaml.WithKnownFields(true)); err != nil {
		return config, err
	}

	return config, nil
}

func LogConfig(cfg Config, logger *slog.Logger) {
	logger.Info("config server", "ip", cfg.Server.Ip)
	logger.Info("config server", "port", cfg.Server.Port)

	logger.Info("config database", "health_check_attempts", cfg.Database.HealthCheckAttempts)
	logger.Info("config database", "interval", cfg.Database.Interval)
	logger.Info("config database", "interval_each_attempt", cfg.Database.IntervalEachAttempt)

	logger.Info("config message", "max_size", cfg.Message.MaxSize)
	logger.Info("config message", "max_len", cfg.Message.MaxLen)
}
