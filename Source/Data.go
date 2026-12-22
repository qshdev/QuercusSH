package main

import (
	"bufio"
	"os"
	"path/filepath"
	"runtime"
)

/*
	Ansi colors
*/

const (
	RED     string = "\033[31m"
	GREEN   string = "\033[32m"
	YELLOW  string = "\033[33m"
	BLUE    string = "\033[34m"
	MAGENTA string = "\033[35m"
	RESET   string = "\033[0m"
	WHITE   string = "\033[37m"
)

var (
	USERCOLOR  = GREEN //-|
	PATHCOLOR  = BLUE  // |
	INPUTCOLOR = WHITE // }-- edit in quercus.json
	User       string  // |
	Hostname   string  //-|

	configPath  string
	historyPath string
	comd        string                      //for parser
	input       = bufio.NewReader(os.Stdin) //reader
)

var colorMap = map[string]string{
	"RED":     RED,     //--|
	"GREEN":   GREEN,   //  |
	"YELLOW":  YELLOW,  //  |
	"BLUE":    BLUE,    //	}-- available colors in json
	"MAGENTA": MAGENTA, //  |
	"WHITE":   WHITE,   //  |
	"RESET":   RESET,   //--|
}

const defaultConfig = `{
	"user": "",
	"hostname": "",
	"user_color": "GREEN",
	"path_color": "BLUE",
	"input_color": "WHITE"
}
`

type Config struct {
	User       string `json:"user"`        //--|
	Hostname   string `json:"hostname"`    //  |
	Usercolor  string `json:"user_color"`  //  }-- json refs
	Pathcolor  string `json:"path_color"`  //  |
	Inputcolor string `json:"input_color"` //--|
}

/*
	Calculate Enviroment
*/

func init() {
	home, err := os.UserHomeDir()
	if err != nil {
		home = os.TempDir() //temporal dir as fallbk
	}

	cfgdir, err := os.UserConfigDir()
	if err != nil {
		cfgdir = filepath.Join(home, ".config") //fallbk
	}

	configPath = filepath.Join(cfgdir, "qsh", "quercus.json")

	if runtime.GOOS == "windows" {
		historyPath = filepath.Join(cfgdir, "qsh", "history")
	} else {
		historyPath = filepath.Join(home, ".qsh_history")
	}

	ensureFiles()

	usr := os.Getenv("USER")
	if usr == "" {
		User = "NOUSER" //<-- get user in enviroment
	} else {
		User = usr
	}

	if hostnm, err := os.Hostname(); err != nil {
		Hostname = "Unknown"
	} else { // <-- also with host
		Hostname = hostnm
	}

	loadConfig() //load json
}
