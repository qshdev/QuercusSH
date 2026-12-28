package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

/*
	Commands for files & directories
*/

func backdir(sh *Shell, _ []string) { //Same to ".."
	sh.changeDir("..")
}

func cd(sh *Shell, args []string) { //Change Directory
	if len(args) > 1 {
		sh.printUsage("cd", "too many arguments.")
		return
	}

	if len(args) == 0 {
		home, err := os.UserHomeDir()
		if err != nil {
			sh.printError(err)
			return
		}
		sh.changeDir(home)
		return
	}

	if args[0] == "-" { //the last one
		old := os.Getenv("OLDPWD")
		if old == "" {
			sh.printUsage("cd", "no previous directory yet.")
			return
		}
		if sh.changeDir(old) {
			fmt.Println(old)
		}
		return
	}

	sh.changeDir(args[0])
}

func (sh *Shell) changeDir(dir string) bool {
	old, _ := os.Getwd()

	if err := os.Chdir(dir); err != nil {
		sh.printError(err)
		return false
	}

	_ = os.Setenv("OLDPWD", old)
	if now, err := os.Getwd(); err == nil {
		_ = os.Setenv("PWD", now)
	}
	return true
}

func pwd(sh *Shell, _ []string) { //where am i?
	pth, err := os.Getwd()
	if err != nil {
		sh.printError(err)
		return
	}
	fmt.Println(pth)
}

func list(sh *Shell, args []string) { //show current dir files
	flags, dirs := splitFlags(args)

	if len(flags) > 0 { //ls -la: use the system one
		sh.runProgram("ls", args...)
		return
	}

	if len(dirs) == 0 {
		dirs = []string{"."} //current dir .
	}

	for _, dir := range dirs {
		if info, err := os.Stat(dir); len(dirs) > 1 && err == nil && info.IsDir() {
			fmt.Printf("%s:\n", dir)
		}
		sh.listOne(dir)
	}
}

func (sh *Shell) listOne(dir string) {
	info, err := os.Stat(dir) //file / dir?
	if err != nil {
		sh.printError(err)
		return
	}

	if !info.IsDir() {
		printFile(info, dir)
		return
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		sh.printError(err)
		return
	}

	for _, e := range entries {
		info, err := e.Info()
		if err != nil {
			continue //skip now
		}

		if e.IsDir() {
			printFile(info, paint(BLUE, e.Name()+"/")) //folder -- blue
		} else {
			printFile(info, e.Name()) //file -- no color
		}
	}
}

func printFile(info os.FileInfo, name string) {
	date := info.ModTime().Format("Jan 15:04")
	fmt.Printf("%s %s %s\n", humanSize(info.Size()), date, name)
}

func cat(sh *Shell, args []string) { //Show file content
	if len(args) == 0 {
		sh.printUsage("cat", "not enough arguments.")
		return
	}

	if strings.HasPrefix(args[0], "-") && len(args[0]) > 1 { //cat -n
		sh.runProgram("cat", args...)
		return
	}

	for _, path := range args {
		data, err := os.ReadFile(path)
		if err != nil {
			sh.printError(err)
			return
		}

		content := string(data) //from byte to string
		fmt.Print(content)      //with no \n
	}
}

func mkdir(sh *Shell, args []string) { //make directory
	flags, pos := splitFlags(args)
	if len(pos) == 0 {
		sh.printUsage("mkdir", "not enough arguments.")
		return
	}

	if f := unknownFlag(flags, "-p"); f != "" {
		sh.printUsage("mkdir", fmt.Sprintf("unknown flag %q.", f))
		return
	}

	mkdir := os.Mkdir
	if hasFlag(flags, "-p") {
		mkdir = os.MkdirAll
	}

	for _, p := range pos {
		if err := mkdir(p, 0755); err != nil {
			sh.printError(err)
		}
	}
}

func remove(sh *Shell, args []string) { //Remove dirs/files
	flags, pos := splitFlags(args)

	if f := unknownFlag(flags, "-y", "-r", "-R", "-f"); f != "" { //-r does nothing
		sh.printUsage("rm", fmt.Sprintf("unknown flag %q.", f))
		return
	}

	if len(pos) == 0 {
		sh.printUsage("rm", "not enough arguments.")
		return
	}

	var paths []string
	for _, path := range pos { //check first
		if isProtected(path) {
			sh.printUsage("rm", fmt.Sprintf("%q is protected.", path))
			return
		}

		if _, err := os.Lstat(path); err != nil {
			if os.IsNotExist(err) && hasFlag(flags, "-f") {
				continue
			}
			sh.printError(err)
			return
		}
		paths = append(paths, path)
	}

	if len(paths) == 0 {
		return
	}

	if !hasFlag(flags, "-y") {
		if len(paths) > 1 {
			fmt.Printf("%d files: %s\n", len(paths), joinNames(paths))
		}
		if !sh.confirm() {
			sh.status = 1
			return
		}
	}

	for _, path := range paths {
		if err := os.RemoveAll(path); err != nil {
			sh.printError(err)
		}
	}
}

func isProtected(path string) bool { //root, home & current dir
	target, err := filepath.Abs(path)
	if err != nil || path == "" {
		return true
	}

	home, _ := os.UserHomeDir()
	wd, _ := os.Getwd()
	root := filepath.Dir(target) == target

	return root || isInside(home, target) || isInside(wd, target)
}

func isInside(path, dir string) bool { //or the same
	rel, err := filepath.Rel(dir, path)
	if err != nil || path == "" {
		return false
	}

	return rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

func joinNames(names []string) string { //max 20
	if len(names) > 20 {
		return fmt.Sprintf("%s ... +%d", strings.Join(names[:20], "  "), len(names)-20)
	}
	return strings.Join(names, "  ")
}
