package commands

import (
	"fmt"
	"math/rand"
	"os"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"quercus/Source/color"
	"quercus/Source/parser"
	"quercus/Source/shell"
	"quercus/Source/system"
)

/*
	Info, session & utility commands
*/

func help(sh *shell.Shell, _ []string) { //Help text
	sh.PrintHelp()
}

var logo = []string{
	"                   ⣀⣀⡀     ",
	"               ⣀⡀⣠⣾⣿⣿⣷     ",
	"             ⢠⣿⣿⣿⣿⣿⣿⣿⣏⢀    ",
	"          ⢀⣤⠶⢾⣿⡿⠟⣩⣿⣿⣿⣿⠟    ",
	"           ⠤⢤⠀⠀⠰⣿⣿⣿⣿⣋⠁     ",
	"            ⡼⢳⡀⠀⠉⠻⠿⠿⠋      ",
	"           ⠚⠀⠀⠑⠀⠒⠒⠒        ",
}

func showinfo(sh *shell.Shell, _ []string) { //Like a neofetch
	info := [][2]string{ //one for every line of the logo
		{"OS", runtime.GOOS},
		{"Host", sh.Hostname},
		{"Go version", runtime.Version()},
		{"User", sh.User},
		{"Quercus version", "v" + sh.Version},
		{"Architecture", runtime.GOARCH},
		{"At", today()},
	}

	fmt.Println()
	for i, line := range logo {
		fmt.Printf("%s%s: %s\n", color.Paint(color.GREEN, line), color.Paint(color.BLUE, info[i][0]), info[i][1])
	}
	fmt.Println()
}

func today() string {
	return system.LocalTime(time.Now()).Format("02-01-2006")
}

func hi(sh *shell.Shell, _ []string) {
	if sh.User == shell.NoUser {
		fmt.Println("Hello from Quercus!")
		return
	}

	fmt.Printf("Hello from Quercus, %s!\n", color.Paint(color.Random(), sh.User))
}

func whoami(sh *shell.Shell, _ []string) {
	fmt.Println(sh.User)
}

func date(sh *shell.Shell, args []string) { //Date bruh
	if len(args) == 1 && strings.HasPrefix(args[0], "+") && !system.IsInstalled("date") { //windows
		fmt.Println(formatDate(args[0][1:], system.LocalTime(time.Now())))
		return
	}

	if len(args) > 0 { //date +%Y
		sh.RunProgram("date", args...)
		return
	}

	fmt.Println(today())
}

func timecmd(sh *shell.Shell, _ []string) { //Current time
	now := system.LocalTime(time.Now())
	hours := now.Format("03 PM")
	minutes := now.Format("04")
	seconds := now.Format("05")
	fmt.Printf("%sHour%s: %s %sMin%s: %s %sSec%s: %s\n", color.BLUE, color.RESET, hours, color.GREEN, color.RESET, minutes, color.MAGENTA, color.RESET, seconds)
}

func echo(sh *shell.Shell, args []string) { //Print & count characters
	var flags []string
	for len(args) > 0 && len(args[0]) > 1 && args[0][0] == '-' && strings.Trim(args[0][1:], "luon") == "" {
		f, _ := parser.SplitFlags(args[:1]) //only the first ones
		flags = append(flags, f...)
		args = args[1:]
	}

	towrite := strings.Join(args, " ")

	if parser.HasFlag(flags, "-l") {
		towrite = strings.ToLower(towrite)
	} else if parser.HasFlag(flags, "-u") {
		towrite = strings.ToUpper(towrite)
	}

	if parser.HasFlag(flags, "-n") { //no \n, no count
		fmt.Print(towrite)
		return
	}

	fmt.Println(towrite)
	if !parser.HasFlag(flags, "-o") {
		fmt.Printf("Long: %d\n", utf8.RuneCountInString(towrite))
	}
}

func rnum(sh *shell.Shell, args []string) { //Random number
	if len(args) > 2 {
		sh.PrintUsage("rnum", "too many arguments.")
		return
	}

	var nums []int
	for _, a := range args {
		n, err := strconv.Atoi(a) //to int
		if err != nil {
			sh.PrintUsage("rnum", "invalid numbers.")
			return
		}
		nums = append(nums, n)
	}

	low, high := 0, 100 //default

	switch len(nums) {
	case 1:
		high = nums[0]
	case 2:
		low, high = nums[0], nums[1]
	}

	size := high - low + 1 //max is included
	if size <= 0 {
		sh.PrintUsage("rnum", "max must be longer than min.")
		return
	}

	fmt.Printf("%sNumber%s: %d\n", color.YELLOW, color.RESET, low+rand.Intn(size))
}

func clearScreen(sh *shell.Shell, _ []string) { //clear terminal/screen
	fmt.Print("\033[2J\033[H")
}

func export(sh *shell.Shell, args []string) { //export NAME=value
	if len(args) == 0 {
		env := os.Environ()
		sort.Strings(env)
		fmt.Println(strings.Join(env, "\n"))
		return
	}

	for _, a := range args {
		name, value, ok := parser.Assignment(a)
		if !ok {
			if parser.IsName(a) {
				continue //export NAME
			}
			sh.PrintUsage("export", "use NAME=value.")
			return
		}
		if err := os.Setenv(name, value); err != nil {
			sh.PrintError(err)
		}
	}
}

func unset(sh *shell.Shell, args []string) { //unset NAME
	if len(args) == 0 {
		sh.PrintUsage("unset", "not enough arguments.")
		return
	}

	for _, name := range args {
		if !parser.IsName(name) {
			sh.PrintUsage("unset", fmt.Sprintf("%q isn't a name.", name))
			continue
		}
		if err := os.Unsetenv(name); err != nil {
			sh.PrintError(err)
		}
	}
}

func reload(sh *shell.Shell, _ []string) {
	sh.LoadConfig()
}

func exit(sh *shell.Shell, args []string) { //exit 3
	if len(args) > 0 {
		status, err := strconv.Atoi(args[0])
		if err != nil {
			sh.PrintUsage("exit", "use a number.")
			return
		}
		sh.Status = status & 255
	}

	sh.Done = true
}
