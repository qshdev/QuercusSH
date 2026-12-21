package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

/*
	For Commands.go
*/

func humanSize(n int64) string { //b, kb, mb, gb, rounded --- used in func list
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

/*
	For Parser.go
*/

func sysShell(command string) *exec.Cmd {
	if runtime.GOOS == "windows" {
		if _, err := exec.LookPath("pwsh"); err == nil {
			return exec.Command("pwsh", "-NoProfile", "-Command", command) //pwsh 7
		}

		if _, err := exec.LookPath("powershell"); err == nil {
			return exec.Command("powershell", "-NoProfile", "-Command", command) //win pwsh 5.1
		}

		return exec.Command("cmd", "/C", command)
	}

	return exec.Command("sh", "-c", command) //unix, mac ...
}

func analyze(name string) string { //for ./bin (before you need to write ./ bin with a space between)
	if strings.HasPrefix(name, "./") {
		return "./"
	}

	return name
}

func tokenize(line string) []string { //for strings idk (this isn't mine)
	var args []string
	var b strings.Builder
	var quote byte

	for i := 0; i < len(line); i++ {
		c := line[i]
		if quote != 0 {
			if c == quote {
				quote = 0
			} else {
				b.WriteByte(c)
			}
			continue
		}
		switch c {
		case '\'', '"':
			quote = c
		case ' ', '\t':
			if b.Len() > 0 {
				args = append(args, b.String())
				b.Reset()
			}
		default:
			b.WriteByte(c)
		}
	}

	if b.Len() > 0 {
		args = append(args, b.String())
	}

	return args
}

/*
	For Data.go
*/

func ensureFiles() {
	if err := os.MkdirAll(filepath.Dir(configPath), 0755); err != nil {
		fmt.Printf("%sError%s: %q\n", RED, RESET, err)
		return
	}

	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		if err := os.WriteFile(configPath, []byte(defaultConfig), 0644); err != nil {
			fmt.Printf("%sError%s: %q\n", RED, RESET, err)
		}
	}

	if err := os.MkdirAll(filepath.Dir(historyPath), 0755); err != nil {
		fmt.Printf("%sError%s: %q\n", RED, RESET, err)
		return
	}

	if _, err := os.Stat(historyPath); os.IsNotExist(err) {
		f, err := os.OpenFile(historyPath, os.O_CREATE|os.O_WRONLY, 0600) //touch
		if err != nil {
			fmt.Printf("%sError%s: %q\n", RED, RESET, err)
			return
		}
		f.Close()
	}
}
