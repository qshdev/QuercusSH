//go:build !windows

package system

import (
	"bufio"
	"errors"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"time"
)

/*
	PROFILE
*/

const (
	profileWait = 10 * time.Second
	askVar      = "QSH_PROFILE"

	readProfiles = `for file; do [ -r "$file" ] && . "$file"; done; exec "$QSH_PROFILE"`
)

func LoadProfile() error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}

	answer, write, err := os.Pipe()
	if err != nil {
		return err
	}
	defer answer.Close()

	clicks := make(chan os.Signal, 1) //stopped by you
	signal.Notify(clicks, os.Interrupt)
	defer signal.Stop(clicks)

	cmd := exec.Command("sh", append([]string{"-c", readProfiles, "sh"}, profiles()...)...)
	cmd.Env = append(os.Environ(), askVar+"="+exe)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	cmd.ExtraFiles = []*os.File{write} //for the answer

	err = cmd.Start()
	write.Close()
	if err != nil {
		return err
	}

	_ = answer.SetReadDeadline(time.Now().Add(profileWait))
	vars, err := readVars(answer)
	if err != nil {
		_ = cmd.Process.Kill()
	}
	_ = cmd.Wait()

	if errors.Is(err, os.ErrDeadlineExceeded) {
		return errors.New("it took too long")
	}
	if err != nil {
		return errors.New("something in it failed")
	}

	useVars(vars)
	return nil
}

func profiles() []string {
	files := []string{"/etc/profile"}
	if prefix := termuxPrefix(); prefix != "" {
		files = append(files, filepath.Join(prefix, "etc", "profile"))
	}
	return append(files, filepath.Join(HomeDir(), ".profile"))
}

func readVars(answer io.Reader) ([]string, error) {
	in := bufio.NewReader(answer)
	var vars []string

	for {
		text, err := in.ReadString(0)
		if err != nil {
			return nil, err
		}
		if text == "\x00" { //the end
			return vars, nil
		}
		vars = append(vars, strings.TrimSuffix(text, "\x00"))
	}
}

func useVars(vars []string) {
	for _, v := range vars {
		name, value, _ := strings.Cut(v, "=")

		switch name {
		case "", "_", "PWD", "OLDPWD", "SHLVL", askVar:
		default:
			_ = os.Setenv(name, value)
		}
	}
}

func AnswerProfile() {
	if os.Getenv(askVar) == "" {
		return
	}

	out := bufio.NewWriter(os.NewFile(3, "answer"))
	for _, v := range os.Environ() {
		_, _ = out.WriteString(v + "\x00")
	}
	_ = out.WriteByte(0)
	_ = out.Flush()
	os.Exit(0)
}
