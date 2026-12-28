package main

import (
	"fmt"
	"math/rand"
	"os"
	"os/exec"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

/*
	Info, session & utility commands
*/

func help(sh *Shell, _ []string) { //Help text
	fmt.Printf("The available %scommands%s are:\n\n", BLUE, RESET)
	for _, c := range sh.commands {
		fmt.Printf(" %s%s%s", GREEN, c.Name, RESET)
		if c.Usage != "" {
			fmt.Printf(" %s[%s%s%s]%s", BLUE, RESET, c.Usage, BLUE, RESET)
		}
		fmt.Printf("  ->  %s\n", c.Desc)
	}
	fmt.Println("")
}

func showinfo(sh *Shell, _ []string) { //Like a neofetch
	fmt.Printf("\n%s                   ⣀⣀⡀     %s%sOS%s: %v%s\n", GREEN, RESET, BLUE, RESET, runtime.GOOS, GREEN)
	fmt.Printf("               ⣀⡀⣠⣾⣿⣿⣷     %s%sHost%s: %s%s\n", RESET, BLUE, RESET, sh.Hostname, GREEN)
	fmt.Printf("             ⢠⣿⣿⣿⣿⣿⣿⣿⣏⢀    %s%sGo version%s: %v%s\n", RESET, BLUE, RESET, runtime.Version(), GREEN)
	fmt.Printf("          ⢀⣤⠶⢾⣿⡿⠟⣩⣿⣿⣿⣿⠟    %s%sUser%s: %s%s\n", RESET, BLUE, RESET, sh.User, GREEN)
	fmt.Printf("           ⠤⢤⠀⠀⠰⣿⣿⣿⣿⣋⠁     %s%sQuercus version%s: v%s%s\n", RESET, BLUE, RESET, version, GREEN)
	fmt.Printf("            ⡼⢳⡀⠀⠉⠻⠿⠿⠋      %s%sArchitecture%s: %v%s\n", RESET, BLUE, RESET, runtime.GOARCH, GREEN)
	fmt.Printf("           ⠚⠀⠀⠑⠀⠒⠒⠒        %s%sAt%s: %v\n\n", RESET, BLUE, RESET, time.Now().Format("02-01-2006"))
}

func hi(sh *Shell, _ []string) {
	if sh.User == noUser {
		fmt.Println("Hello from Quercus!")
		return
	}

	fmt.Printf("Hello from Quercus, %s!\n", paint(randomColor(), sh.User))
}

func whoami(sh *Shell, _ []string) {
	fmt.Println(sh.User)
}

func date(sh *Shell, args []string) { //Date bruh
	if len(args) > 0 { //date +%Y
		sh.runProgram("date", args...)
		return
	}

	fmt.Println(time.Now().Format("02-01-2006"))
}

func timecmd(sh *Shell, _ []string) { //Current time
	now := time.Now()
	hours := now.Format("03 PM")
	minutes := now.Format("04")
	seconds := now.Format("05")
	fmt.Printf("%sHour%s: %s %sMin%s: %s %sSec%s: %s\n", BLUE, RESET, hours, GREEN, RESET, minutes, MAGENTA, RESET, seconds)
}

func echo(sh *Shell, args []string) { //Print & count characters
	var flags []string
	for len(args) > 0 && len(args[0]) > 1 && args[0][0] == '-' && strings.Trim(args[0][1:], "luon") == "" {
		f, _ := splitFlags(args[:1]) //only the first ones
		flags = append(flags, f...)
		args = args[1:]
	}

	towrite := strings.Join(args, " ")

	if hasFlag(flags, "-l") {
		towrite = strings.ToLower(towrite)
	} else if hasFlag(flags, "-u") {
		towrite = strings.ToUpper(towrite)
	}

	if hasFlag(flags, "-n") { //no \n, no count
		fmt.Print(towrite)
		return
	}

	fmt.Println(towrite)
	if !hasFlag(flags, "-o") {
		fmt.Printf("Long: %d\n", utf8.RuneCountInString(towrite))
	}
}

func rnum(sh *Shell, args []string) { //Random number
	if len(args) > 2 {
		sh.printUsage("rnum", "too many arguments.")
		return
	}

	var nums []int
	for _, a := range args {
		n, err := strconv.Atoi(a) //to int
		if err != nil {
			sh.printUsage("rnum", "invalid numbers.")
			return
		}
		nums = append(nums, n)
	}

	min, max := 0, 100 //default

	switch len(nums) {
	case 1:
		max = nums[0]
	case 2:
		min, max = nums[0], nums[1]
	}

	size := max - min + 1 //max is included
	if size <= 0 {
		sh.printUsage("rnum", "max must be longer than min.")
		return
	}

	fmt.Printf("%sNumber%s: %d\n", YELLOW, RESET, min+rand.Intn(size))
}

func clearScreen(sh *Shell, _ []string) { //clear terminal/screen
	if runtime.GOOS == "windows" {
		cmd := exec.Command("cmd", "/C", "cls")
		cmd.Stdout = os.Stdout
		_ = cmd.Run()
		return
	}

	fmt.Print("\033[2J\033[H")
}

func export(sh *Shell, args []string) { //export NAME=value
	if len(args) == 0 {
		env := os.Environ()
		sort.Strings(env)
		fmt.Println(strings.Join(env, "\n"))
		return
	}

	for _, a := range args {
		name, value, ok := assignment(a)
		if !ok {
			if isName(a) {
				continue //export NAME
			}
			sh.printUsage("export", "use NAME=value.")
			return
		}
		if err := os.Setenv(name, value); err != nil {
			sh.printError(err)
		}
	}
}

func unset(sh *Shell, args []string) { //unset NAME
	if len(args) == 0 {
		sh.printUsage("unset", "not enough arguments.")
		return
	}

	for _, name := range args {
		if err := os.Unsetenv(name); err != nil {
			sh.printError(err)
		}
	}
}

func reload(sh *Shell, _ []string) {
	sh.loadConfig()
}

func exit(sh *Shell, _ []string) {
	sh.done = true
}
