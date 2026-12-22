package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

/*

	PARSER & STRIP

*/

func valuate() string {
	comd = lineinput()
	parts := tokenize(comd)

	if len(parts) == 0 {
		return ""
	}

	recordHistory(comd) //record typed command

	name := strings.ToLower(parts[0])
	args := parts[1:]

	if name == "exit" || name == "quit" {
		return name
	}

	if strings.HasPrefix(name, "./") || strings.HasPrefix(name, ".\\") {
		runbin2(comd)
		return name
	}

	if c, ok := commandMap[name]; ok {
		c.Run(args)
		return name
	}

	cmd := sysShell(comd)
	cmd.Stdout = os.Stdout
	cmd.Stdin = os.Stdin
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		var exitErr *exec.ExitError
		if !errors.As(err, &exitErr) {
			fmt.Printf("%sError%s: %q\n", RED, RESET, err)
		}
	}

	return name
}
