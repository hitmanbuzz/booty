package internal

import (
	"log/slog"

	"go.yaml.in/yaml/v4"
)

type ServerConfig struct {
	Ip   string `yaml:"ip"`
	Port string `yaml:"port"`
}

type MessageConfig struct {
	MaxSize int64 `yaml:"max_size"`
	MaxLen  int64 `yaml:"max_len"`
}

type DatabaseConfig struct {
	HealthCheckAttempts int `yaml:"health_check_attempts"`
	Interval            int `yaml:"interval"`
	IntervalEachAttempt int `yaml:"interval_each_attempt"`
}

type Config struct {
	Server   ServerConfig   `yaml:"server"`
	Message  MessageConfig  `yaml:"message"`
	Database DatabaseConfig `yaml:"database"`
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
