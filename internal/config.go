package internal

import (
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
	HealthCheckAttempts uint8 `yaml:"health_check_attempts"`
	Interval            uint8 `yaml:"interval"`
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
