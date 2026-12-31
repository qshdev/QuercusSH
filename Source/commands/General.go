package commands

import (
	"fmt"
	"math/rand"
	"os"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"quercus/Source/color"
	"quercus/Source/parser"
	"quercus/Source/shell"
	"quercus/Source/system"
)

/*
	GENERAL
*/

func help(sh *shell.Shell, _ []string) {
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

func showinfo(sh *shell.Shell, _ []string) { //like a neofetch
	info := [][2]string{
		{"OS", runtime.GOOS},
		{"Host", sh.Hostname},
		{"Go version", runtime.Version()},
		{"User", sh.User},
		{"Quercus version", "v" + sh.Version},
		{"Architecture", runtime.GOARCH},
	}

	fmt.Println()
	for i, row := range info {
		fmt.Printf("%s%s: %s\n", color.Paint(color.GREEN, logo[i]), color.Paint(color.BLUE, row[0]), row[1])
	}
	fmt.Print(color.Paint(color.GREEN, logo[len(info)]), color.Paint(color.BLUE, "At"), ": ")
	printDate(today)
	fmt.Println()
}

const today = "%d-%m-%Y"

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

func date(sh *shell.Shell, args []string) { //date bruh
	switch {
	case len(args) == 0:
		printDate(today)
	case len(args) == 1 && strings.HasPrefix(args[0], "+") && !system.IsInstalled("date"):
		printDate(args[0][1:])
	default:
		sh.RunProgram("date", args...)
	}
}

func timecmd(sh *shell.Shell, _ []string) { //current time
	printDate(color.Paint(color.BLUE, "Hour") + ": %I %p " +
		color.Paint(color.GREEN, "Min") + ": %M " +
		color.Paint(color.MAGENTA, "Sec") + ": %S")
}

func echo(sh *shell.Shell, args []string) { //print & count characters
	var flags []string
	for len(args) > 0 && len(args[0]) > 1 && args[0][0] == '-' && strings.Trim(args[0][1:], "luon") == "" {
		f, _ := parser.SplitFlags(args[:1])
		flags = append(flags, f...)
		args = args[1:]
	}

	towrite := strings.Join(args, " ")

	if parser.HasFlag(flags, "-l") {
		towrite = strings.ToLower(towrite)
	} else if parser.HasFlag(flags, "-u") {
		towrite = strings.ToUpper(towrite)
	}

	if parser.HasFlag(flags, "-n") {
		fmt.Print(towrite)
		return
	}

	fmt.Println(towrite)
	if !parser.HasFlag(flags, "-o") {
		fmt.Printf("Long: %d\n", utf8.RuneCountInString(towrite))
	}
}

func rnum(sh *shell.Shell, args []string) { //random number
	if len(args) > 2 {
		sh.PrintUsage("rnum", "too many arguments")
		return
	}

	var nums []int
	for _, a := range args {
		n, err := strconv.Atoi(a)
		if err != nil {
			sh.PrintUsage("rnum", "invalid numbers")
			return
		}
		nums = append(nums, n)
	}

	low, high := 0, 100

	switch len(nums) {
	case 1:
		high = nums[0]
	case 2:
		low, high = nums[0], nums[1]
	}

	size := high - low + 1
	if size <= 0 {
		sh.PrintUsage("rnum", "max must be longer than min")
		return
	}

	fmt.Printf("%s: %d\n", color.Paint(color.YELLOW, "Number"), low+rand.Intn(size))
}

func clearScreen(sh *shell.Shell, _ []string) {
	fmt.Print("\033[2J\033[H")
}

func export(sh *shell.Shell, args []string) {
	if len(args) == 0 {
		env := os.Environ()
		slices.Sort(env)
		fmt.Println(strings.Join(env, "\n"))
		return
	}

	for _, a := range args {
		name, value, ok := parser.Assignment(a)
		if !ok {
			if parser.IsName(a) {
				continue
			}
			sh.PrintUsage("export", "use name=value")
			return
		}
		if err := os.Setenv(name, value); err != nil {
			sh.PrintError(err)
		}
	}
}

func unset(sh *shell.Shell, args []string) {
	if !hasArgs(sh, "unset", args) {
		return
	}

	for _, name := range args {
		if !parser.IsName(name) {
			sh.PrintUsage("unset", fmt.Sprintf("%q is not a name", name))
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

func exit(sh *shell.Shell, args []string) {
	if len(args) > 0 {
		status, err := strconv.Atoi(args[0])
		if err != nil {
			sh.PrintUsage("exit", "use a number")
			return
		}
		sh.Status = status & 255
	}

	sh.Done = true
}
