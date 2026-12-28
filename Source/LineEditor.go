package main

import (
	"io"
	"os"
	"strings"
	"sync"
	"unicode/utf8"

	"golang.org/x/term"
)

/*
	LINE EDITOR: only arrows, backspace & enter
*/

type lineEditor struct {
	term  *term.Terminal
	keys  *keyReader
	mu    sync.Mutex
	saved *term.State //normal terminal, to restore it
}

type terminalIO struct {
	io.Reader
	io.Writer
}

func newLineEditor(sh *Shell) *lineEditor { //nil if no terminal
	in := term.IsTerminal(int(os.Stdin.Fd()))
	out := term.IsTerminal(int(os.Stdout.Fd()))

	if !in || !out || os.Getenv("TERM") == "dumb" {
		return nil
	}

	keys := &keyReader{in: os.Stdin}
	t := term.NewTerminal(terminalIO{keys, os.Stdout}, "")
	t.History = &sh.recent

	return &lineEditor{term: t, keys: keys}
}

func (ed *lineEditor) read(prompt string) (line string, interrupted bool, err error) {
	if err := ed.setRaw(); err != nil {
		return "", false, err
	}
	defer ed.restore()

	ed.term.SetPrompt("") //don't repaint the old one
	if width, height, err := term.GetSize(int(os.Stdout.Fd())); err == nil && width > 0 {
		_ = ed.term.SetSize(width, height)
	}
	ed.term.SetPrompt(prompt)

	ed.keys.interrupted = false
	line, err = ed.term.ReadLine()
	return line, ed.keys.interrupted, err
}

func (ed *lineEditor) setRaw() error { //read key by key
	state, err := term.MakeRaw(int(os.Stdin.Fd()))
	if err != nil {
		return err
	}

	ed.mu.Lock()
	ed.saved = state
	ed.mu.Unlock()
	return nil
}

func (ed *lineEditor) restore() { //back to normal
	ed.mu.Lock()
	defer ed.mu.Unlock()

	if ed.saved != nil {
		_ = term.Restore(int(os.Stdin.Fd()), ed.saved)
		ed.saved = nil
	}
}

/*
	KEYS: if it isn't here, it does nothing
*/

const esc = '\x1b'

var allowedKeys = map[string]string{
	"\x1b[A": "\x1b[A", "\x1bOA": "\x1b[A", //up
	"\x1b[B": "\x1b[B", "\x1bOB": "\x1b[B", //down
	"\x1b[C": "\x1b[C", "\x1bOC": "\x1b[C", //right
	"\x1b[D": "\x1b[D", "\x1bOD": "\x1b[D", //left

	"\r": "\r", "\n": "\r", //enter
	"\x7f": "\x7f", "\b": "\x7f", //backspace
	"\x03": "\x05\x15\r", //^C: clean the line
	"\x04": "\x04",       //^D
}

type keyReader struct {
	in          io.Reader
	pending     string
	interrupted bool //^C
}

func (k *keyReader) Read(p []byte) (int, error) {
	for k.pending == "" {
		buf := make([]byte, 256)
		n, err := k.in.Read(buf)
		if n == 0 {
			return 0, err
		}

		typed := string(buf[:n])
		if strings.Contains(typed, "\x03") {
			k.interrupted = true
		}
		k.pending = cleanKeys(typed)
	}

	n := copy(p, k.pending)
	k.pending = k.pending[n:]
	return n, nil
}

func cleanKeys(typed string) string { //remove special keys
	typed = strings.ReplaceAll(typed, "\r\n", "\r")
	clean := ""

	for typed != "" {
		size := keySize(typed)
		key := typed[:size]
		typed = typed[size:]

		if size == 1 && key[0] >= ' ' && key != "\x7f" {
			clean += key //normal letter
		} else {
			clean += allowedKeys[key]
		}
	}

	return clean
}

func keySize(s string) int { //bytes of the first key
	if s[0] != esc || len(s) == 1 || s[1] == esc {
		return 1
	}

	switch s[1] {
	case 'O': //F1, F2 ...
		return min(3, len(s))

	case '[': //arrows, delete, home ...
		for i := 2; i < len(s); i++ {
			first := i == 2 && s[i] == '['
			if s[i] >= '@' && s[i] <= '~' && !first {
				return i + 1
			}
		}
		return len(s)
	}

	_, size := utf8.DecodeRuneInString(s[1:]) //alt + letter
	return 1 + size
}

/*
	HISTORY for up & down
*/

type recentLines []string

func (r *recentLines) Add(string)      {} //execute() does it
func (r *recentLines) Len() int        { return len(*r) }
func (r *recentLines) At(i int) string { return (*r)[len(*r)-1-i] } //0 = last
