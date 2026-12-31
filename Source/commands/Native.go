//go:build native && !windows

package commands

import (
	"quercus/Source/color"
	"quercus/Source/native"
	"quercus/Source/system"
)

/*
	C & RUST
*/

func printContent(path string) error { //c
	return native.Cat(path)
}

type counter = native.Counter

func printLines(path string, count *counter) error { //c
	return native.CatLines(path, count)
}

func readLines(path string, print bool) (total int, err error) { //c
	return native.History(path, print, color.GREEN != "")
}

func printList(path string) error { //c
	return native.List(path, color.BLUE != "")
}

func printDate(format string) { //c
	_ = native.Date(format)
}

func makeDir(path string, parents bool) error { //c
	return native.MakeDir(path, parents)
}

func removePath(path string) error { //rust
	return native.Remove(path)
}

func isProtected(path string) bool { //rust
	return native.IsProtected(path, system.HomeDir())
}
