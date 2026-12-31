package commands

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"quercus/Source/parser"
	"quercus/Source/shell"
)

func remove(sh *shell.Shell, args []string) { //remove files & folders
	flags, pos := parser.SplitFlags(args)

	if !knowsFlags(sh, "rm", flags, "-y", "-r", "-R", "-f") {
		return
	}

	if !hasArgs(sh, "rm", pos) {
		return
	}

	var paths []string
	for _, path := range pos {
		if isProtected(path) {
			sh.PrintUsage("rm", fmt.Sprintf("%q is protected", path))
			return
		}

		if _, err := os.Lstat(path); err != nil {
			if errors.Is(err, os.ErrNotExist) && parser.HasFlag(flags, "-f") {
				continue
			}
			sh.PrintError(err)
			return
		}
		paths = append(paths, path)
	}

	if len(paths) == 0 {
		return
	}

	if !parser.HasFlag(flags, "-y") {
		if len(paths) > 1 {
			fmt.Printf("%d files: %s\n", len(paths), joinNames(paths))
		}
		if !sh.Confirm() {
			sh.Status = 1
			return
		}
	}

	for _, path := range paths {
		if err := removePath(path); err != nil {
			sh.PrintError(err)
		}
	}
}

func joinNames(names []string) string {
	if len(names) > 20 {
		return fmt.Sprintf("%s ... +%d", strings.Join(names[:20], "  "), len(names)-20)
	}
	return strings.Join(names, "  ")
}
