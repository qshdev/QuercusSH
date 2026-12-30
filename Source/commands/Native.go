//go:build native && !windows

package commands

import (
	"os"

	"quercus/Source/color"
	"quercus/Source/native"
)

/*
	C & RUST version of PureGo.go
*/

func printContent(path string) error { //c
	return native.Cat(path)
}

func printDir(dir string) error { //c
	return native.List(dir, color.BLUE != "")
}

func removePath(path string) error { //rust
	return native.Remove(path)
}

func isProtected(path string) bool { //rust
	home, _ := os.UserHomeDir()
	return native.IsProtected(path, home)
}
