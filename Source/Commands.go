package main

import (
	"fmt"
	"os/exec"
	"os"
	"strings"
	"math/rand"
	"time"
	"unicode/utf8"
	"runtime"
	"strconv"
)

/*

	COMMANDS FUNCTIONS

*/

//B

func backdir() { //Same to ".."
	if err := os.Chdir(".."); err != nil {
		fmt.Printf("%sError%s: %q\n", RED, RESET, err)
	}
}

//C

func cat(args []string) { //Show file content
	if len(args) == 0 {
		fmt.Printf("%scat%s: missing path.\n", YELLOW, RESET)
		return
	}

	cmd := exec.Command("cat", args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		fmt.Printf("%sError%s: %q\n", RED, RESET, err)
	}
}

func compilec(args []string) { //Turn file.c to binary
	if len(args) == 0 {
		fmt.Printf("%sgcc%s: not enough arguments.\n", YELLOW, RESET)
		return
	}

	cmd := exec.Command("gcc", args...)	//Powered with gcc
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		fmt.Printf("%sError%s: %q\n", RED, RESET, err)
	}
}

func compilecpp(args []string) { //Turn file.cpp to binary
	if len(args) == 0 {
		fmt.Printf("%sg++%s: not enough arguments.\n", YELLOW, RESET)
		return
	}

	cmd := exec.Command("g++", args...)	//Powered with g++
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		fmt.Printf("%sError%s: %q\n", RED, RESET, err)
	}
}

func cd(args []string) { //Change Directory
	if len(args) == 0 {
		home := os.Getenv("HOME")

		if err := os.Chdir(home); err != nil {
			fmt.Printf("%sError%s: %q\n", RED, RESET, err)
			return
		}
		return
	} else if len(args) > 1 {
		fmt.Printf("%scd%s: too many arguments.\n", YELLOW, RESET)
		return
	}

	if err := os.Chdir(args[0]); err != nil {
		fmt.Printf("%sError%s: %q\n", RED, RESET, err)
	}
}

func clear() { //clear terminal/screen
	cmd := exec.Command("clear")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		fmt.Printf("%sError%s:  %q\n", RED, RESET, err)
	}
}

//D

func date() { //Date bruh
	fmt.Println(time.Now().Format("02-01-2006"))
}

//E

func echo(args []string) { //Print & count characters
	if len(args) == 0 {
		fmt.Println("Long: 0")
	} else if args[0] == "-l" {
		towrite := strings.Join(args[1:], " ")
		fmt.Println(strings.ToLower(towrite))
		fmt.Printf("Long: %d\n",utf8.RuneCountInString(towrite))
	} else if args[0] == "-u" {
		towrite := strings.Join(args[1:], " ")
		fmt.Println(strings.ToUpper(towrite))
		fmt.Printf("Long: %d\n",utf8.RuneCountInString(towrite))
	} else if args[0] == "-d" {
		towrite := strings.Join(args[1:], " ")
		fmt.Println(towrite)
		fmt.Printf("Long: %d\n",utf8.RuneCountInString(towrite))
	} else {
		towrite := strings.Join(args, " ")
		fmt.Println(towrite)
		fmt.Printf("Long: %d\n",utf8.RuneCountInString(towrite))
	}
}

func editConfig() { //open json config & apply changes
	cmd := exec.Command("nano", configPath)
	cmd.Stdout = os.Stdout
	cmd.Stdin = os.Stdin
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		fmt.Printf("%sError%s: %q\n", RED, RESET, err)
		return
	}
	loadConfig()
}

//S

func showinfo() { //Like a neofetch
	fmt.Printf("\n%s                   ⣀⣀⡀     %s%sOS%s: %v%s\n", GREEN, RESET, BLUE, RESET, runtime.GOOS, GREEN)
	fmt.Printf("               ⣀⡀⣠⣾⣿⣿⣷     %s%sHost%s: %s%s\n", RESET, BLUE, RESET, Hostname, GREEN)
	fmt.Printf("             ⢠⣿⣿⣿⣿⣿⣿⣿⣏⢀    %s%sGo version%s: %v%s\n", RESET, BLUE, RESET, runtime.Version(), GREEN)
	fmt.Printf("          ⢀⣤⠶⢾⣿⡿⠟⣩⣿⣿⣿⣿⠟    %s%sUser%s: %s%s\n", RESET, BLUE, RESET, User, GREEN)
	fmt.Printf("           ⠤⢤⠀⠀⠰⣿⣿⣿⣿⣋⠁     %s%sQuercus version%s: v0.2.1%s\n", RESET, BLUE, RESET, GREEN)
	fmt.Printf("            ⡼⢳⡀⠀⠉⠻⠿⠿⠋      %s%sArchitecture%s: %v%s\n", RESET, BLUE, RESET, runtime.GOARCH, GREEN)
	fmt.Printf("           ⠚⠀⠀⠑⠀⠒⠒⠒        %s%sAt%s: %v\n\n", RESET, BLUE, RESET, time.Now().Format("01-02-2006"))
}

//H

func help() { //Help text
	fmt.Printf("The available %scommands%s are:\n\n", BLUE, RESET)
	for _, s := range helptxt {			//Show desc per comm
		fmt.Printf(" %s%s%s  ->  %s\n", GREEN, s.Comm, RESET, s.Desc)
	}
	fmt.Println("")
}

func history(args []string) { //Show recent history & total typed commands
	if len(args) > 1 {
		fmt.Printf("%shistory%s: too many arguments.\n", YELLOW, RESET)
		return
	}

	flag := ""

	if len(args) == 1 {
		if args[0] != "-t" && args[0] != "-p" {
			fmt.Printf("%shistory%s: unknown flag.\n", YELLOW, RESET)
			return
		}
		flag = args[0]
	}

	var lines []string

	data, err := os.ReadFile(historyPath)
	if err != nil {
		if !os.IsNotExist(err) {
			fmt.Printf("%sError%s: %q\n", RED, RESET, err)
			return
		}
	} else {
		content := strings.TrimRight(string(data), "\n")
		if content != "" {
			lines = strings.Split(content, "\n")
		}
	}

	switch flag {
		case "-t":
			fmt.Printf("%stotal%s typed: %d\n", BLUE, RESET, len(lines))

		case "-p":
			fmt.Printf("%spath%s: %s\n", BLUE, RESET, historyPath)
			for i, line := range lines {
				fmt.Printf("%s%d%s> %s\n", GREEN, i + 1, RESET, line)
			}

		default:
			if len(lines) == 0 {
				fmt.Printf("%shistory%s: no history yet.\n", YELLOW, RESET)
				return
			}
			for i, line := range lines {
				fmt.Printf("%s%d%s> %s\n", GREEN, i + 1, RESET, line)
			}
			fmt.Printf("%stotal%s typed: %d\n", BLUE, RESET, len(lines))
	}
}

//L

func list(args []string) { //show current dir files
	cmd := exec.Command("ls", args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		fmt.Printf("%sError%s: %q\n", RED, RESET, err)
		return
	}
}

//M

func mkdir(args []string) { //make directory
	if len(args) == 0 {
		fmt.Printf("%smkdir%s: missing name.\n", YELLOW, RESET)
		return
	}

	if err := os.Mkdir(args[0], 0755); err != nil {
		fmt.Printf("%sError%s: %q\n", RED, RESET, err)
	}
}

//N

func nano(args []string) { //Nano editor
	if len(args) > 0 {
		cmd := exec.Command("nano", args...)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		cmd.Stdin = os.Stdin

		if err := cmd.Run(); err != nil {
			fmt.Printf("%sError%s: %q\n", RED, RESET, err)
			return
		}
	} else {
		cmd := exec.Command("nano")
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		cmd.Stdin = os.Stdin

		if err := cmd.Run(); err != nil {
			fmt.Printf("%sError%s: %q\n", RED, RESET, err)
			return
		}
	}
}

func nvim(args []string) { //Nvim editor
	if len(args) > 0 {
		cmd := exec.Command("nvim", args...)
		cmd.Stdout = os.Stdout
		cmd.Stdin = os.Stdin
		cmd.Stderr = os.Stderr

		if err := cmd.Run(); err != nil {
			fmt.Printf("%sError%s: %q\n", RED, RESET, err)
			return
		}
	} else {
		cmd := exec.Command("nvim")
		cmd.Stdout = os.Stdout
		cmd.Stdin = os.Stdin
		cmd.Stderr = os.Stderr

		if err := cmd.Run(); err != nil {
			fmt.Printf("%sError%s: %q\n", RED, RESET, err)
		}
	}
}

func openHistory() { //open with nano the history file
	cmd := exec.Command("nano", historyPath)
	cmd.Stdout = os.Stdout
	cmd.Stdin = os.Stdin
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		fmt.Printf("%sError%s: %q\n", RED, RESET, err)
	}
}

//P

func pwd() { //where am i?
	pth, _ := os.Getwd()
	fmt.Println(pth)
}

//R

func resetHistory() { //clear history commands
	if err := os.Remove(historyPath); err != nil && !os.IsNotExist(err) {
		fmt.Printf("%sError%s: %q\n", RED, RESET, err)
		return
	}

	if err := os.WriteFile(historyPath, nil, 0644); err != nil {
		fmt.Printf("%sError%s: %q\n", RED, RESET, err)
		return
	}

	fmt.Printf("%sDone%s.", GREEN, RESET)
}

func runbin1(args []string) { //example: runbin binary
	if len(args) == 0 {
		fmt.Printf("%srunbin%s: missing file.\n", YELLOW, RESET)
		return
	}

	if len(args) > 1 {
		fmt.Printf("%srunbin%s: too many arguments.\n", YELLOW, RESET)
		return
	}

	cmd := exec.Command("./" + args[0])
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin

	if err := cmd.Run(); err != nil {
		fmt.Printf("%sError%s: %q\n", RED, RESET, err)
	}
}

func runbin2(comd string) { //only for ./bin
	parts := strings.Fields(comd)
	if len(parts) == 0 {
		return
	}

	cmd := exec.Command(parts[0], parts[1:]...)
	cmd.Stdout = os.Stdout
	cmd.Stdin = os.Stdin
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		fmt.Printf("%sError%s: %q\n", RED, RESET, err)
	}
}

func remove(args []string) { //Remove dir/file
	if len(args) == 0 {
		fmt.Printf("%srm%s: not anough arguments.\n", YELLOW, RESET)
		return
	} else if len(args) == 2 {
		if args[1] == "-y" {
			if err := os.RemoveAll(args[0]); err != nil {
				fmt.Printf("%sError%s: %q\n", RED, RESET, err)
			}
		} else {
			fmt.Printf("%sError%s: invalid argument.\n", RED, RESET)
		}
		return
	} else if len(args) > 2 {
		fmt.Printf("%srm%s: too many arguments.\n", YELLOW, RESET)
		return
	}

	var confirm string

	for {
		fmt.Print("Are you sure? y|n: ")
		ask, _ := input.ReadString('\n')
		cut := strings.TrimSpace(ask)
		confirm = strings.ToLower(cut)

		if confirm == "y" || confirm == "n" {
			break
		}
		fmt.Printf("%sInvalid option%s, try again.\n", YELLOW, RESET)
	}
	switch confirm {
		case "y":
			if err := os.RemoveAll(args[0]); err != nil {
				fmt.Printf("%sError%s: %q\n", RED, RESET, err)
			}
		case "n":
			fmt.Print("Abort.\n")
			return
	}
}

func rnum(args []string) { //Random number
	min := 0
	max := 100
	switch len(args) {
		case 0:
			//default 0-100
		case 1:
			n, err := strconv.Atoi(args[0]) //to int

			if err != nil {
				fmt.Printf("%srnum%s: invalid numbers.\n", YELLOW, RESET)
				return
			max = n
			}
		case 2:
			n1, e1 := strconv.Atoi(args[0])
			n2, e2 := strconv.Atoi(args[1])

			if e1 != nil || e2 != nil {
				fmt.Printf("%srnum%s: invalid numbers\n", YELLOW, RESET)
				return
			}

			min = n1
			max = n2
		default:
			fmt.Printf("%srnum%s: too many arguments.\n", YELLOW, RESET)
			return
	}

	if max <= min {
		fmt.Printf("%srnum%s: max must be longer than min.\n", YELLOW, RESET)
		return
	}

	fmt.Printf("%sNumber%s: %d\n", YELLOW, RESET, min + rand.Intn(max - min))
}

func runpy(args []string) { //Execute a file.py with python3
	if len(args) == 0 {
		if err := exec.Command("python").Run(); err != nil {
			fmt.Printf("%sError%s: %q\n", RED, RESET, err)
			return
		}
	} else {
		cmd := exec.Command("python3", args...)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		cmd.Stdin = os.Stdin

		if err := cmd.Run(); err != nil {
			fmt.Printf("%sError%s: %q\n", RED, RESET, err)
		}
	}
}

//T

func timecmd() { //Current time
	hours := time.Now().Format("03 PM")
	minutes := time.Now().Format("04")
	seconds := time.Now().Format("05")
	fmt.Printf("%sHour%s: %s %sMin%s: %s %sSec%s: %s\n", BLUE, RESET, hours, GREEN, RESET, minutes, MAGENTA, RESET, seconds)
}
