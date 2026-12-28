package main

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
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

func envUser() string {
	name := "USER"
	if runtime.GOOS == "windows" {
		name = "USERNAME"
	}

	if usr := os.Getenv(name); usr != "" {
		return usr
	}

	return noUser
}

func defaultPaths() (config, history string) {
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

	if runtime.GOOS == "windows" {
		history = filepath.Join(cfgdir, "qsh", "history")
	}

	return config, history
}

func (sh *Shell) ensureFiles() { //create config & history if missing
	if err := createIfMissing(sh.configPath, defaultConfig, 0644); err != nil {
		sh.printError(err)
	}

	if err := createIfMissing(sh.historyPath, nil, 0600); err != nil {
		sh.printError(err)
	}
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

func (sh *Shell) loadConfig() {
	data, err := os.ReadFile(sh.configPath)

	if err != nil {
		if os.IsNotExist(err) {
			return
		}

		fmt.Printf("%sWarn%s: something went wrong while reading config:\n\"%v\"\n", YELLOW, RESET, err)
		return
	}

	var cfg Config

	if err := json.Unmarshal(data, &cfg); err != nil {
		fmt.Printf("%sWarn%s: json corrupted: %v\n", YELLOW, RESET, err)
		return
	}

	if cfg.User != "" {
		sh.User = cfg.User
	}
	if cfg.Hostname != "" {
		sh.Hostname = cfg.Hostname
	}

	sh.aliases = cfg.Aliases

	setColor(&sh.pathColor, cfg.Pathcolor)
	setColor(&sh.userColor, cfg.Usercolor)
	setColor(&sh.inputColor, cfg.Inputcolor)
}

func setColor(dst *string, name string) { //bad name = no change
	if c, ok := colorMap[strings.ToUpper(name)]; ok {
		*dst = c
	}
}
