package config

import (
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Database DatabaseConfig `yaml:"database"`
}

type DatabaseConfig struct {
	Database string `yaml:"database"`
	Host     string `yaml:"host"`
	Username string `yaml:"username"`
	Password string `yaml:"password"`
	Port     string `yaml:"port"`
}

// Read config считать из конфига.ямл, зануть в структуру
func ReadConfig(path string) (*Config, error) {
	var config Config

	file, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	expanded_yaml := os.ExpandEnv(string(file))

	err = yaml.Unmarshal([]byte(expanded_yaml), &config)
	if err != nil {
		return nil, err
	}

	return &config, nil
}
