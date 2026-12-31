package config

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"quercus/Source/system"
)

//go:embed quercus.json
var defaultConfig []byte

type Config struct {
	User       string `json:"user"` //colors from your json
	Hostname   string `json:"hostname"`
	Usercolor  string `json:"user_color"`
	Pathcolor  string `json:"path_color"`
	Inputcolor string `json:"input_color"` //colors from your json

	Aliases map[string]string `json:"aliases"`
}

func Paths() (config, history string) {
	home, err := os.UserHomeDir()
	if err != nil {
		home = os.TempDir() //temporal dir as fallbk
	}

	cfgdir, err := os.UserConfigDir()
	if err != nil {
		cfgdir = filepath.Join(home, ".config") //fallbk
	}

	config = filepath.Join(cfgdir, "qsh", "quercus.json")
	history = filepath.Join(home, ".qsh_history")

	if system.IsWindows {
		history = filepath.Join(cfgdir, "qsh", "history")
	}

	return config, history
}

func CreateConfig(path string) error {
	return createIfMissing(path, defaultConfig, 0644)
}

func createIfMissing(path string, content []byte, perm os.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}

	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		return nil
	}

	return os.WriteFile(path, content, perm)
}

func Load(path string) (cfg Config, err error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return cfg, err
	}

	if err := json.Unmarshal(data, &cfg); err != nil {
		return cfg, fmt.Errorf("json corrupted: %w", err)
	}
	return cfg, nil
}
