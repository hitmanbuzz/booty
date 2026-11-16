package internal

import (
	"os"

	"go.yaml.in/yaml/v4"
)

type Config struct {
	ServerIp   string `yaml:"server_ip"`
	ServerPort string `yaml:"server_port"`
	MaxMsgByte int64  `yaml:"max_msg_byte"`
	MaxMsgLen  int64  `yaml:"max_msg_len"`
}

// call this function once in the main function and passed `Config` and inject to other instance as dependency
func LoadConfig(f string) (Config, error) {
	content, err := os.ReadFile(f)
	if err != nil {
		return Config{}, err
	}

	var config Config
	if err := yaml.Load(content, &config, yaml.WithKnownFields(true)); err != nil {
		return config, err
	}

	return config, nil
}
