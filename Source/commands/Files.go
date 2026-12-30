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
	switch {
	case len(args) > 1:
		sh.PrintUsage("cd", "too many arguments.")
	case len(args) == 0:
		changeDir(sh, system.HomeDir())
	case args[0] == "-":
		lastDir(sh)
	default:
		changeDir(sh, args[0])
	}
}

func lastDir(sh *shell.Shell) { //cd -
	old := os.Getenv("OLDPWD")
	if old == "" {
		sh.PrintUsage("cd", "no previous directory yet.")
	} else if changeDir(sh, old) {
		fmt.Println(old)
	}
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

	if !knowsFlags(sh, "ls", flags, "-l", "-a", "-A", "-h", "-1") { //windows: we show all of this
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
	if !hasArgs(sh, "cat", args) {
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
	if !hasArgs(sh, "mkdir", pos) {
		return
	}

	if !knowsFlags(sh, "mkdir", flags, "-p") {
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

func humanSize(size int64) string { //b, kb, mb, gb, rounded
	units := []string{"b", "kb", "mb", "gb"}
	unit := 0
	for size >= 1024 && unit < 3 {
		size /= 1024
		unit++
	}
	return fmt.Sprint(size, units[unit])
}
