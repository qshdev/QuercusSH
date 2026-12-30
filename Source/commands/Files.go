package commands

import (
	"fmt"
	"os"
	"strings"

	"quercus/Source/parser"
	"quercus/Source/shell"
	"quercus/Source/system"
)

/*
	Commands for files & directories
*/

func backdir(sh *shell.Shell, _ []string) { //Same to ".."
	changeDir(sh, "..")
}

func cd(sh *shell.Shell, args []string) { //Change Directory
	if len(args) > 1 {
		sh.PrintUsage("cd", "too many arguments.")
		return
	}

	if len(args) == 0 {
		home, err := os.UserHomeDir()
		if err != nil {
			sh.PrintError(err)
			return
		}
		changeDir(sh, home)
		return
	}

	if args[0] == "-" { //the last one
		old := os.Getenv("OLDPWD")
		if old == "" {
			sh.PrintUsage("cd", "no previous directory yet.")
			return
		}
		if changeDir(sh, old) {
			fmt.Println(old)
		}
		return
	}

	changeDir(sh, args[0])
}

func changeDir(sh *shell.Shell, dir string) bool {
	old, _ := os.Getwd()

	if err := os.Chdir(dir); err != nil {
		sh.PrintError(err)
		return false
	}

	_ = os.Setenv("OLDPWD", old)
	if now, err := os.Getwd(); err == nil {
		_ = os.Setenv("PWD", now)
	}
	return true
}

func pwd(sh *shell.Shell, _ []string) { //where am i?
	pth, err := os.Getwd()
	if err != nil {
		sh.PrintError(err)
		return
	}
	fmt.Println(pth)
}

func list(sh *shell.Shell, args []string) { //show current dir files
	flags, dirs := parser.SplitFlags(args)

	if len(flags) > 0 && system.IsInstalled("ls") { //ls -la: use the system one
		sh.RunProgram("ls", args...)
		return
	}

	if f := parser.UnknownFlag(flags, "-l", "-a", "-A", "-h", "-1"); f != "" { //windows: we show all of this
		sh.PrintUsage("ls", fmt.Sprintf("unknown flag %q.", f))
		return
	}

	if len(dirs) == 0 {
		dirs = []string{"."} //current dir .
	}

	for _, dir := range dirs {
		listOne(sh, dir, len(dirs) > 1)
	}
}

func listOne(sh *shell.Shell, dir string, title bool) {
	info, err := os.Stat(dir) //file / dir?
	if err != nil {
		sh.PrintError(err)
		return
	}

	if !info.IsDir() {
		fmt.Print(fileLine(info, dir))
		return
	}

	if title {
		fmt.Printf("%s:\n", dir)
	}

	if err := printDir(dir); err != nil {
		sh.PrintError(err)
	}
}

func fileLine(info os.FileInfo, name string) string { //3kb Dec 12:30 name
	date := system.LocalTime(info.ModTime()).Format("Jan 15:04")
	return fmt.Sprintf("%s %s %s\n", humanSize(info.Size()), date, name)
}

func cat(sh *shell.Shell, args []string) { //Show file content
	if len(args) == 0 {
		sh.PrintUsage("cat", "not enough arguments.")
		return
	}

	show := printContent

	if args[0] == "-n" && len(args) > 1 { //with numbers
		var count counter
		show = func(path string) error { return printLines(path, &count) }
		args = args[1:]
	} else if strings.HasPrefix(args[0], "-") { //cat -A, cat -
		sh.RunProgram("cat", args...)
		return
	}

	for _, path := range args {
		if err := show(path); err != nil {
			sh.PrintError(err)
			return
		}
	}
}

func mkdir(sh *shell.Shell, args []string) { //make directory
	flags, pos := parser.SplitFlags(args)
	if len(pos) == 0 {
		sh.PrintUsage("mkdir", "not enough arguments.")
		return
	}

	if f := parser.UnknownFlag(flags, "-p"); f != "" {
		sh.PrintUsage("mkdir", fmt.Sprintf("unknown flag %q.", f))
		return
	}

	mkdir := os.Mkdir
	if parser.HasFlag(flags, "-p") {
		mkdir = os.MkdirAll
	}

	for _, p := range pos {
		if err := mkdir(p, 0755); err != nil {
			sh.PrintError(err)
		}
	}
}

func humanSize(n int64) string { //b, kb, mb, gb, rounded
	switch {
	case n >= 1<<30:
		return fmt.Sprintf("%dgb", n>>30)
	case n >= 1<<20:
		return fmt.Sprintf("%dmb", n>>20)
	case n >= 1<<10:
		return fmt.Sprintf("%dkb", n>>10)
	default:
		return fmt.Sprintf("%db", n)
	}
}
