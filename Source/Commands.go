package main

import (
	"fmt"
	"math/rand"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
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
		fmt.Printf("%scat%s: not enough arguments.\n", YELLOW, RESET)
		return
	}

	for _, path := range args {
		data, err := os.ReadFile(path)
		if err != nil {
			fmt.Printf("%sError%s: %q\n", RED, RESET, err)
			return
		}

		content := string(data) //from byte to string
		fmt.Print(content)      //with no \n
	}
}

func compilec(args []string) { //Turn file.c to binary
	if len(args) == 0 {
		fmt.Printf("%sgcc%s: not enough arguments.\n", YELLOW, RESET)
		return
	}

	cmd := exec.Command("gcc", args...) //Powered with gcc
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

	cmd := exec.Command("g++", args...) //Powered with g++
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		fmt.Printf("%sError%s: %q\n", RED, RESET, err)
	}
}

func cd(args []string) { //Change Directory
	if len(args) == 0 {
		home, err := os.UserHomeDir()
		if err != nil {
			fmt.Printf("%sError%s: %q\n", RED, RESET, err)
			return
		}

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
	if runtime.GOOS == "windows" {
		cmd := exec.Command("cmd", "/C", "cls")
		cmd.Stdout = os.Stdout
		_ = cmd.Run()
		return
	}

	fmt.Print("\033[2J\033[H")
}

//D

func date() { //Date bruh
	fmt.Println(time.Now().Format("02-01-2006"))
}

//E

func echo(args []string) { //Print & count characters
	flags, pos := splitFlags(args)
	towrite := strings.Join(pos, " ")

	switch {
	case hasFlag(flags, "-l"):
		towrite = strings.ToLower(towrite)

	case hasFlag(flags, "-u"):
		towrite = strings.ToUpper(towrite)

	case hasFlag(flags, "-o"):
		fmt.Println(towrite)
		return
	}

	fmt.Println(towrite)
	fmt.Printf("Long: %d\n", utf8.RuneCountInString(towrite))
}

func editConfig() { //open json config & apply changes
	if !openEditor(configPath) {
		fmt.Printf("%sError%s: no editor found in path.\n", RED, RESET)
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
	fmt.Printf("           ⠤⢤⠀⠀⠰⣿⣿⣿⣿⣋⠁     %s%sQuercus version%s: v0.2.3%s\n", RESET, BLUE, RESET, GREEN)
	fmt.Printf("            ⡼⢳⡀⠀⠉⠻⠿⠿⠋      %s%sArchitecture%s: %v%s\n", RESET, BLUE, RESET, runtime.GOARCH, GREEN)
	fmt.Printf("           ⠚⠀⠀⠑⠀⠒⠒⠒        %s%sAt%s: %v\n\n", RESET, BLUE, RESET, time.Now().Format("02-01-2006"))
}

//H

func help() { //Help text
	fmt.Printf("The available %scommands%s are:\n\n", BLUE, RESET)
	for _, c := range registry {
		fmt.Printf(" %s%s%s", GREEN, c.Name, RESET)
		if c.Usage != "" {
			fmt.Printf(" %s[%s%s%s]%s", BLUE, RESET, c.Usage, BLUE, RESET)
		}
		fmt.Printf("  ->  %s\n", c.Desc)
	}
	fmt.Println("")
}

func hi() {
	if User != "NOUSER" {
		clrs := []string{RED, GREEN, YELLOW, BLUE, MAGENTA}
		cl := clrs[rand.Intn(len(clrs))] //like bye func
		fmt.Printf("Hello from Quercus, %s%s%s!\n", cl, User, RESET)
	} else {
		fmt.Printf("Hello from Quercus!\n")
	}
}

func history(args []string) { //Show recent history & total typed commands
	flags, pos := splitFlags(args)

	if len(pos) > 0 {
		fmt.Printf("%shistory%s: too many arguments.\n", YELLOW, RESET)
		return
	}

	for _, f := range flags {
		if f != "-t" && f != "-p" {
			fmt.Printf("%shistory%s: unknown flag %q.\n", YELLOW, RESET, f)
			return
		}
	}

	showTotal := hasFlag(flags, "-t")
	showPath := hasFlag(flags, "-p")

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

	if len(lines) == 0 {
		fmt.Printf("%shistory%s: no history yet.\n", YELLOW, RESET)
		return
	}

	if showPath {
		fmt.Printf("%spath%s: %s\n", BLUE, RESET, historyPath)
	}
	if showTotal {
		fmt.Printf("%stotal%s typed: %d\n", BLUE, RESET, len(lines))
	}
	if showPath || showTotal {
		if showPath && !showTotal {
			for i, line := range lines {
				fmt.Printf("%s%d%s> %s\n", GREEN, i+1, RESET, line)
			}
		}
		return
	}

	for i, line := range lines {
		fmt.Printf("%s%d%s> %s\n", GREEN, i+1, RESET, line)
	}
	fmt.Printf("%stotal%s typed: %d\n", BLUE, RESET, len(lines))
}

//L

func list(args []string) { //show current dir files
	if len(args) > 1 {
		fmt.Printf("%sls%s: too many arguments.\n", YELLOW, RESET)
		return
	}

	dir := "." //current dir .

	if len(args) > 0 { //example: ls folder/
		dir = args[0]
	}

	info, err := os.Stat(dir) //file / dir?
	if err != nil {
		fmt.Printf("%sError%s: %q\n", RED, RESET, err)
		return
	}

	if !info.IsDir() {
		size := humanSize(info.Size())
		date := info.ModTime().Format("Jan 15:04")
		fmt.Printf("%s %s %s\n", size, date, dir)
		return
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		fmt.Printf("%sError%s: %q\n", RED, RESET, err)
		return
	}

	for _, e := range entries {
		name := e.Name()

		info, err := e.Info()
		if err != nil {
			continue //skip now
		}

		size := humanSize(info.Size())
		date := info.ModTime().Format("Jan 15:04")

		if e.IsDir() {
			fmt.Printf("%s %s %s%s/%s\n", size, date, BLUE, name, RESET) //folder -- blue
		} else {
			fmt.Printf("%s %s %s\n", size, date, name) //file -- no color
		}
	}
}

//M

func mkdir(args []string) { //make directory
	flags, pos := splitFlags(args)
	if len(pos) == 0 {
		fmt.Printf("%smkdir%s: not enough arguments.\n", YELLOW, RESET)
		return
	}

	mkdir := os.Mkdir
	if hasFlag(flags, "-p") {
		mkdir = os.MkdirAll
	}

	for _, p := range pos {
		if err := mkdir(p, 0755); err != nil {
			fmt.Printf("%sError%s: %q\n", RED, RESET, err)
		}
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

//O

func openHistory() { //open historyPath with available editor
	if !openEditor(historyPath) {
		fmt.Printf("%sError%s: no editor found in path.\n", RED, RESET)
	}
}

func openFile(args []string) {
	flags, pos := splitFlags(args)

	if len(pos) == 0 {
		fmt.Printf("%sopenfile%s: not enough arguments.\n", YELLOW, RESET)
		return
	}

	var forcedFlag string
	var forcedSpec editorSpec

	for _, f := range flags {
		spec, ok := editorFlags[f]
		if !ok {
			fmt.Printf("%sopenfile%s: unknown flag.\n", YELLOW, RESET)
			return
		}

		if forcedFlag != "" && forcedFlag != f {
			fmt.Printf("%sopenfile%s: too many arguments.\n", YELLOW, RESET)
			return
		}

		forcedFlag = f
		forcedSpec = spec
	}

	if forcedFlag != "" {
		if !runEditor(forcedSpec, pos) {
			fmt.Printf("%sError%s: editor not found in path.\n", RED, RESET)
		}

		return
	}

	if !openEditor(pos...) {
		fmt.Printf("%sError%s: no editor found in path.\n", RED, RESET)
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

	fmt.Printf("%sDone%s.\n", GREEN, RESET)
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

func runbin2(comd string) { //only for ./ or .\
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
	flags, pos := splitFlags(args)

	if len(pos) == 0 {
		fmt.Printf("%srm%s: not enough arguments.\n", YELLOW, RESET)
		return
	} else if len(pos) > 1 {
		fmt.Printf("%srm%s: too many arguments.\n", YELLOW, RESET)
		return
	}

	path := pos[0]
	yes := hasFlag(flags, "-y")

	info, err := os.Lstat(path)
	if err != nil {
		fmt.Printf("%sError%s: %q\n", RED, RESET, err)
		return
	}

	var confirm string

	if !yes {
		for {
			fmt.Print("Are you sure? y|n: ")
			ask, _ := input.ReadString('\n')
			confirm = strings.TrimSpace(strings.ToLower(ask))

			if confirm == "y" {
				break
			} else if confirm == "n" {
				fmt.Println("Abort.")
				return
			}

			fmt.Printf("%sInvalid option%s, try again.\n", YELLOW, RESET)
		}
	}

	if info.IsDir() {
		err = os.RemoveAll(path) //dir
	} else {
		err = os.Remove(path) //file
	}

	if err != nil {
		fmt.Printf("%sError%s: %q\n", RED, RESET, err)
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
		}

		max = n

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

	fmt.Printf("%sNumber%s: %d\n", YELLOW, RESET, min+rand.Intn(max-min))
}

func runpy(args []string) { //Execute a file.py with python3
	if len(args) == 0 {
		cmd := exec.Command("python3")
		cmd.Stdin = os.Stdin
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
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

//W

func whoami() {
	fmt.Println(User)
}
