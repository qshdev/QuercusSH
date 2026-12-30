//go:build !windows

package system

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"time"
)

/*
	PROFILE: sh reads your profile, then qsh takes the variables
*/

const (
	profileWait = 10 * time.Second //a broken profile can't close the door
	askVar      = "QSH_PROFILE"    //with it, qsh only answers

	readProfiles = `for file; do [ -r "$file" ] && . "$file"; done; exec "$QSH_PROFILE"`
)

func LoadProfile() {
	if err := loadProfile(); err != nil {
		fmt.Fprintf(os.Stderr, "Warn: your profile wasn't loaded: %v\n", err)
	}
}

func loadProfile() error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}

	answer, write, err := os.Pipe()
	if err != nil {
		return err
	}
	defer answer.Close()

	clicks := make(chan os.Signal, 1) //^C stops the profile, not qsh
	signal.Notify(clicks, os.Interrupt)
	defer signal.Stop(clicks)

	cmd := exec.Command("sh", append([]string{"-c", readProfiles, "sh"}, profiles()...)...)
	cmd.Env = append(os.Environ(), askVar+"="+exe)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	cmd.ExtraFiles = []*os.File{write} //number 3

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
	if prefix := os.Getenv("PREFIX"); os.Getenv("TERMUX_VERSION") != "" && prefix != "" { //android
		files = append(files, filepath.Join(prefix, "etc", "profile"))
	}
	return append(files, filepath.Join(HomeDir(), ".profile"))
}

func readVars(answer io.Reader) ([]string, error) { //"" = the end
	in := bufio.NewReader(answer)
	var vars []string

	for {
		text, err := in.ReadString(0)
		if err != nil {
			return nil, err
		}
		if text == "\x00" { //empty = the last one
			return vars, nil
		}
		vars = append(vars, strings.TrimSuffix(text, "\x00"))
	}
}

func useVars(vars []string) {
	for _, v := range vars {
		name, value, _ := strings.Cut(v, "=")

		switch name {
		case "", "_", "PWD", "OLDPWD", "SHLVL", askVar: //only for that sh
		default:
			_ = os.Setenv(name, value)
		}
	}
}

func AnswerProfile() { //we are the second qsh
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
