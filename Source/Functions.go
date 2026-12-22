package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"os"
	"strings"
)

/*

	Source Functions

*/

func PromptStyle() string {
	var prompt string

	currentPath, err := os.Getwd() //--|
	if err != nil {                //  |
		currentPath = "Unknown" //	}- get dir
	} else { //	|
		currentPath = cut(currentPath) //--|
	}

	/*
		Get exported user
	*/

	if User == "NOUSER" {
		prompt = fmt.Sprintf("%s%s%s [%s%s%s] %sλ%s ", USERCOLOR, Hostname, RESET, PATHCOLOR, currentPath, RESET, INPUTCOLOR, RESET)
	} else {
		prompt = fmt.Sprintf("%s%s%s@%s%s%s [%s%s%s] %sλ%s ", USERCOLOR, User, RESET, USERCOLOR, Hostname, RESET, PATHCOLOR, currentPath, RESET, INPUTCOLOR, RESET)
	}

	return prompt
}

func loadConfig() {
	data, err := os.ReadFile(configPath)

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
		User = cfg.User
	}
	if cfg.Hostname != "" {
		Hostname = cfg.Hostname
	}
	if c, ok := colorMap[cfg.Pathcolor]; ok {
		PATHCOLOR = c
	}

	if c, ok := colorMap[cfg.Usercolor]; ok {
		USERCOLOR = c
	}

	if c, ok := colorMap[cfg.Inputcolor]; ok {
		INPUTCOLOR = c
	}
}

func cut(p string) string {
	home, err := os.UserHomeDir()

	if err == nil {
		if p == home {
			return "~"
		}

		if strings.HasPrefix(p, home+"/") {
			p = "~" + p[len(home):]
		}
	}

	parts := strings.Split(p, "/")

	if len(parts) > 5 {
		return parts[0] + "/" + parts[1] + "/.../" +
			parts[len(parts)-2] + "/" + parts[len(parts)-1]
	}

	return p
}

func lineinput() string {
	prompt := PromptStyle()
	fmt.Print(prompt)
	linecmd, err := input.ReadString('\n')

	if err != nil {
		if errors.Is(err, io.EOF) {
			fmt.Println()
			return "exit"
		}
		fmt.Printf("%sError%s: Something went wrong.\n Exiting . . .\n", RED, RESET)
		return "exit"
	}

	return strings.TrimSpace(linecmd)
}

func recordHistory(comd string) { //take comd from console & write in history file
	f, err := os.OpenFile(historyPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0600)

	if err != nil {
		return //shh
	}

	defer f.Close()
	_, _ = f.WriteString(comd + "\n")
}

/*

	For break in main bucle:

*/

func bye1() { //for ^C
	if User == "NOUSER" {
		fmt.Println("\nGoodbye!\n") //start with \n
		return
	}

	clrs := []string{RED, GREEN, YELLOW, BLUE, MAGENTA}
	cl := clrs[rand.Intn(len(clrs))] //random color
	fmt.Printf("\nGoodbye %s%s%s!\n", cl, User, RESET)
}

func bye2() { //for typed
	if User == "NOUSER" {
		fmt.Println("Goodbye!\n") //no \n in start
		return
	}

	clrs := []string{RED, GREEN, YELLOW, BLUE, MAGENTA}
	cl := clrs[rand.Intn(len(clrs))] //random color again
	fmt.Printf("Goodbye %s%s%s!\n", cl, User, RESET)
}
