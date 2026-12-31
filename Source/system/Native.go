//go:build native && !windows

package system

import (
	"os"

	"quercus/Source/native"
)

/*
	C
*/

func Programs(start string) []string {
	return native.Programs(os.Getenv("PATH"), start)
}

func Files(folder, start string) []string {
	return native.Files(folder, start)
}
