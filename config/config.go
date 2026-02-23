package config

import (
	"encoding/json"
	"fmt"
	"os"
)

// Config holds the values defining how Yapper Mattermost messages are sent.
type Config struct {
	ChannelName string `json:"channel_name"`
	TeamName    string `json:"team_name"`
	ServerURL   string `json:"server_url"`
	BotUsername string `json:"bot_username"`
	Token       string `json:"token"`
	ChannelType string `json:"channel_type"` // "" (default) or "direct"
}

// NewConfigFromFile reads the config from a JSON file and unmarshals into Config.
func NewConfigFromFile(path string) (*Config, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("error opening config file: %s, %w", path, err)
	}
	defer file.Close()

	decoder := json.NewDecoder(file)
	var cfg Config
	if err := decoder.Decode(&cfg); err != nil {
		return nil, fmt.Errorf("error decoding config file: %s, %w", path, err)
	}

	return &cfg, nil
}
