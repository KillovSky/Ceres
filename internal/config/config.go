// Package config lê settings/config.json.
package config

import (
	"bytes"
	"cmp"
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

type Config struct {
	Iris struct {
		URL       string `json:"url"`
		Username  string `json:"username"`
		Password  string `json:"password"`
		VerifyTLS bool   `json:"verifyTls"`
	} `json:"iris"`
	Commands struct {
		Prefixes     []string `json:"prefixes"`
		Owners       []string `json:"owners"`
		UnknownReply bool     `json:"unknownReply"`
		FromMe       bool     `json:"fromMe"`
	} `json:"commands"`
	Permissions map[string]bool `json:"permissions"`
	Updates     struct {
		IntervalSeconds int `json:"intervalSeconds"`
	} `json:"updates"`
}

// Load lê o arquivo e aplica as variáveis de ambiente IRIS_*.
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var cfg Config
	if err := json.Unmarshal(bytes.TrimPrefix(data, []byte("\ufeff")), &cfg); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	cfg.Iris.URL = strings.TrimRight(cmp.Or(os.Getenv("IRIS_URL"), cfg.Iris.URL), "/")
	cfg.Iris.Username = cmp.Or(os.Getenv("IRIS_USERNAME"), cfg.Iris.Username)
	cfg.Iris.Password = cmp.Or(os.Getenv("IRIS_PASSWORD"), cfg.Iris.Password)
	return &cfg, nil
}

// Allows informa se uma permissão está ligada.
func (c *Config) Allows(permission string) bool { return c.Permissions[permission] }
