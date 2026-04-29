package config

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

type Config struct {
	ServerAddress string `json:"serverAddress"`
	ServerPort    int    `json:"serverPort"`
	Network       string `json:"network"`
	Password      string `json:"password"`
	Username      string `json:"username"`
	ClientAddress string `json:"clientAddress"`
	ClientPort    int    `json:"clientPort"`
	AppAddress    string `json:"appAddress"`
	AppPort       int    `json:"appPort"`
}

func Load(path string) (*Config, error) {
	if path == "" {
		path = "config.json"
	}

	absPath, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}

	data, err := os.ReadFile(absPath)
	if err != nil {
		return nil, err
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}

	if cfg.Username == "" {
		cfg.Username = "bridge"
	}

	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	return &cfg, nil
}

func (c *Config) Validate() error {
	if c.ServerAddress == "" {
		return errors.New("serverAddress is required")
	}
	if c.ServerPort <= 0 {
		return errors.New("serverPort must be greater than 0")
	}
	if c.Network == "" {
		return errors.New("network is required")
	}
	if c.AppAddress == "" {
		return errors.New("appAddress is required")
	}
	if c.AppPort <= 0 {
		return errors.New("appPort must be greater than 0")
	}
	return nil
}
