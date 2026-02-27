package config

import (
	"encoding/json"
	"os"
)

type Config struct {
	Server   ServerConfig   `json:"server"`
	Agent    AgentConfig    `json:"agent"`
	OpenAI   ProviderConfig `json:"openai"`
	Anthropic ProviderConfig `json:"anthropic"`
}

type ServerConfig struct {
	Port int `json:"port"`
	Host string `json:"host"`
}

type AgentConfig struct {
	Name        string `json:"name"`
	Model       string `json:"model"`
	MaxAgents   int    `json:"max_agents"`
}

type ProviderConfig struct {
	APIKey     string `json:"api_key"`
	BaseURL    string `json:"base_url"`
	Model      string `json:"model"`
}

func Load() (*Config, error) {
	data, err := os.ReadFile("config.json")
	if err != nil {
		// Return default config
		return &Config{
			Server: ServerConfig{Port: 8080, Host: "0.0.0.0"},
			Agent:  AgentConfig{Name: "Conzero", Model: "gpt-4", MaxAgents: 100},
		}, nil
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}
