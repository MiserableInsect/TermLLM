package config

import (
	"encoding/json"
	"os"
	"path/filepath"
)

type AppConfig struct {
	VaultPath       string            `json:"vault_path"`
	APIKeys         map[string]string `json:"api_keys"`
	DefaultProvider string            `json:"default_provider"` // Currently not strictly used, but good for future
}

func LoadConfig() (*AppConfig, error) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return nil, err
	}

	configPath := filepath.Join(configDir, "termllm", "config.json")
	file, err := os.ReadFile(configPath)
	if err != nil {
		if os.IsNotExist(err) {
			// Return default empty config
			return &AppConfig{
				APIKeys: make(map[string]string),
			}, nil
		}
		return nil, err
	}

	var config AppConfig
	if err := json.Unmarshal(file, &config); err != nil {
		return nil, err
	}

	if config.APIKeys == nil {
		config.APIKeys = make(map[string]string)
	}

	return &config, nil
}

func SaveConfig(config *AppConfig) error {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return err
	}

	termLLMDir := filepath.Join(configDir, "termllm")
	if err := os.MkdirAll(termLLMDir, 0755); err != nil {
		return err
	}

	configPath := filepath.Join(termLLMDir, "config.json")
	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(configPath, data, 0644)
}
