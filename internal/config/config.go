package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type Config struct {
	OperationsBoardID string            `json:"operations_board_id"`
	Lists             map[string]string `json:"lists"`
	ProjectBoards     map[string]string `json:"project_boards"`
}

type Auth struct {
	Key   string
	Token string
}

func LoadAuth() (*Auth, error) {
	key := os.Getenv("TRELLO_API_KEY")
	token := os.Getenv("TRELLO_TOKEN")
	if key == "" || token == "" {
		return nil, fmt.Errorf("TRELLO_API_KEY and TRELLO_TOKEN must be set")
	}
	return &Auth{Key: key, Token: token}, nil
}

// ConfigDir returns the directory that holds trellocli config (trellocli.json).
// Priority:
//  1. $TRELLOCLI_CONFIG_DIR (explicit override)
//  2. $XDG_CONFIG_HOME/trellocli
//  3. ~/.config/trellocli
func ConfigDir() string {
	if v := os.Getenv("TRELLOCLI_CONFIG_DIR"); v != "" {
		return v
	}
	if v := os.Getenv("XDG_CONFIG_HOME"); v != "" {
		return filepath.Join(v, "trellocli")
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".config", "trellocli")
}

func ConfigPath() string {
	return filepath.Join(ConfigDir(), "trellocli.json")
}

func Load() (*Config, error) {
	path := ConfigPath()
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return &Config{Lists: map[string]string{}, ProjectBoards: map[string]string{}}, nil
		}
		return nil, fmt.Errorf("read config %s: %w", path, err)
	}
	var c Config
	if err := json.Unmarshal(data, &c); err != nil {
		return nil, fmt.Errorf("parse config %s: %w", path, err)
	}
	return &c, nil
}
