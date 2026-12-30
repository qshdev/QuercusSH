package config

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"quercus/Source/color"
	"quercus/Source/system"
)

//go:embed quercus.json
var defaultConfig []byte //written on first start

type Config struct {
	User       string `json:"user"`        //--|
	Hostname   string `json:"hostname"`    //  |
	Usercolor  string `json:"user_color"`  //  }-- json refs
	Pathcolor  string `json:"path_color"`  //  |
	Inputcolor string `json:"input_color"` //--|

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

	if _, err := os.Stat(path); !os.IsNotExist(err) {
		return nil
	}

	return os.WriteFile(path, content, perm)
}

func Load(path string) (cfg Config, ok bool) { //false = don't change anything
	data, err := os.ReadFile(path)

	if err != nil {
		if !os.IsNotExist(err) {
			fmt.Fprintf(os.Stderr, "%s: something went wrong while reading config:\n\"%v\"\n", color.Paint(color.YELLOW, "Warn"), err)
		}
		return cfg, false
	}

	if err := json.Unmarshal(data, &cfg); err != nil {
		fmt.Fprintf(os.Stderr, "%s: json corrupted: %v\n", color.Paint(color.YELLOW, "Warn"), err)
		return cfg, false
	}

	return cfg, true
}
