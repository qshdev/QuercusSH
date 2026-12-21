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
	BOLD        string = "\033[1m"
	RED         string = "\033[31m"
	GREEN       string = "\033[32m"
	YELLOW      string = "\033[33m"
	BLUE        string = "\033[34m"
	MAGENTA     string = "\033[35m"
	BLOCKRED    string = "\033[41m"
	BLOCKYELLOW string = "\033[43m"
	RESET       string = "\033[0m"
	WHITE       string = "\033[37m"
)

var (
	PATHCOLOR  = BLUE  //-|
	USERCOLOR  = GREEN // |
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
	"hostname": ""
	"path_color": "GREEN",
	"user_color": "BLUE",
	"input_color": "WHITE"
}
`

type Config struct {
	User       string `json:"user"`        //--|
	Hostname   string `json:"hostname"`    //  |
	Pathcolor  string `json:"path"`        //	}-- json refs
	Usercolor  string `json:"user_color"`  //  |
	Inputcolor string `json:"input_color"` //--|
}

/*
	To helptxt
*/

type commands struct {
	Comm string
	Desc string
}

var helptxt = []commands{
	{"backdir", "Change directory to the back one."},
	{"cat", "Show the content of a file."},
	{"cd", "Change the current directory."},
	{"clear", "Clear the screen."},
	{"date", "Show the actual date and time."},
	{"echo \033[0m-\033[0m\033[34m[\033[0ml = lower, u = upper\033[34m]\033[0m", "Write & count a line."},
	{"exe", "Run a binary file."},
	{"exit/^C", "Bye bye!"},
	{"editconfig", "Open your json config and set your preferences."},
	{"g++", "Compile a C++ file into a binary file."},
	{"gcc", "Compile a C file into a binary file."},
	{"help", "Show this help."},
	{"history \033[0m-\033[34m[\033[0mt = total, p = path\033[34m]\033[0m", "Show typed command status."},
	{"hi", "A greeting with your name!"},
	{"ls \033[0m-\033[34m[\033[0marguments\033[34m]\033[0m", "List the files in the current directory."},
	{"mkdir", "Create a new directory."},
	{"mod/nano", "Modify a file with the nano editor."},
	{"neovim", "Open a file with neovim."},
	{"openhistory", "Open the history file with nano."},
	{"pwd", "Get the path of where you are."},
	{"reload", "Reload and apply the currents settings."},
	{"rm \033[0m-\033[34m[\033[0my = yes \033[33m(skip confirm)\033[0m\033[34m]\033[0m", "Remove a file/directory."},
	{"rnum \033[34m[\033[0mminimum number\033[34m]\033[0m \033[34m[\033[0mmaximum number\033[34m]\033[0m", "Bring you a random number."},
	{"runpy", "Run a python file."},
	{"resethistory", "Clear history commands."},
	{"showinfo", "Show the shell info like a neofetch."},
	{"time", "Show the current time."},
	{"whoami", "Show your username."},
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
	historyPath = filepath.Join(home, ".qsh_history")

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
