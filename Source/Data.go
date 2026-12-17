package main

import (
	"os"
	"bufio"
	"path/filepath"
)

/*
	Ansi colors
*/

const (
	BOLD string = "\033[1m"
	RED string = "\033[31m"
	GREEN string = "\033[32m"
	YELLOW string = "\033[33m"
	BLUE string = "\033[34m"
	MAGENTA string = "\033[35m"
	BLOCKRED string = "\033[41m"
	BLOCKYELLOW string = "\033[43m"
	RESET string = "\033[0m"
	WHITE string = "\033[37m"
)

var (
	PATHCOLOR = BLUE    //-|
	USERCOLOR = GREEN   // |
	INPUTCOLOR = WHITE  // }-- edit in quercus.json
	User string		    // |
	Hostname string	    //-|

	configPath = filepath.Join(os.Getenv("HOME"), ".config", "qsh", "quercus.json") //json path
	historyPath = filepath.Join(os.Getenv("HOME"), ".qsh_history") //history file path
	comd string //for parser
	input = bufio.NewReader(os.Stdin) //reader
)

var colorMap = map[string]string {
	"RED": RED,			//--|
	"GREEN": GREEN,		//  |
	"YELLOW": YELLOW,	//  |
	"BLUE": BLUE,		//	}-- available colors in json
	"MAGENTA": MAGENTA,	//  |
	"WHITE": WHITE,		//  |
	"RESET": RESET,		//--|
}

type Config struct {
	User string `json:"user"`				//--|
	Hostname string `json:"hostname"`		//  |
	Pathcolor string `json:"path"`			//	}-- json refs
	Usercolor string `json:"userColor"`		//  |
	Inputcolor string `json:"inputColor"`	//--|
}

/*
	To helptxt
*/

type commands struct {
	Comm string
	Desc string
}

var helptxt = []commands {
    {"backdir", "change directory to the back one."},
    {"cat", "show the content of a file."},
    {"cd", "change the current directory."},
    {"clear", "clear the screen."},
    {"date", "show the actual date and time."},
    {"echo \033[0m-\033[0m\033[34m[\033[0ml = lower, u = upper\033[34m]\033[0m", "write something in the console in upper case."},
    {"exe", "run a binary file."},
    {"exit/^C", "bye bye!"},
    {"editConfig", "open your json config and set your preferences."},
    {"g++", "compile a C++ file into a binary file."},
    {"gcc", "compile a C file into a binary file."},
    {"help", "show this help."},
    {"history \033[0m-\033[34m[\033[0mt = total, p = path\033[34m]\033[0m", "show typed command status."},
    {"hi", "a greeting with your name!."},
    {"ls \033[0m-\033[34m[\033[0marguments\033[34m]\033[0m", "list the files in the current directory."},
    {"mkdir", "create a new directory."},
    {"mod/nano", "modify a file with the nano editor."},
    {"neovim", "Open a file with neovim."},
    {"openHistory", "Open the history file with nano."},
    {"pwd", "get the path of where you are."},
    {"reload", "reload and apply the currents settings."},
    {"rm \033[0m-\033[34m[\033[0my = yes \033[33m(skip confirm)\033[0m\033[34m]\033[0m", "remove a file/directory."},
    {"rnum \033[34m[\033[0mminimum number\033[34m]\033[0m \033[34m[\033[0mmaximum number\033[34m]\033[0m", "bring you a random number."},
    {"runpy", "run a python file."},
    {"resetHistory", "clear history commands."},
    {"showinfo", "show the shell info like a neofetch."},
    {"time", "show the current time."},
    {"whoami", "show your username."},
}

/*
	Calculate Enviroment
*/

func init() {
	usr := os.Getenv("USER")
	if usr == "" {
		User = "NOUSER"				//<-- get user in enviroment
	} else {
		User = usr
	}

	if hostnm, err:= os.Hostname(); err != nil {
		Hostname = "Unknown"
	} else {					// <-- also with host
		Hostname = hostnm
	}

	loadConfig()					//load json
}
