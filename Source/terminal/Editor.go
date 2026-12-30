package terminal

import (
	"io"
	"os"
	"sync"

	"golang.org/x/term"
)

/*
	LINE EDITOR: only arrows, backspace & enter
*/

type Editor struct {
	term    *term.Terminal
	keys    *keyReader
	history *History
	mu      sync.Mutex
	saved   *term.State //normal terminal, to restore it
}

type terminalIO struct {
	io.Reader
	io.Writer
}

func NewEditor(history *History) *Editor { //nil if no terminal
	if !IsInput() || !IsOutput() || os.Getenv("TERM") == "dumb" {
		return nil
	}

	ed := &Editor{keys: &keyReader{in: os.Stdin}, history: history}
	ed.reset()
	return ed
}

func (ed *Editor) reset() {
	ed.term = term.NewTerminal(terminalIO{ed.keys, os.Stdout}, "")
	ed.term.History = ed.history
}

func IsInput() bool { //false in echo ls | qsh
	return term.IsTerminal(int(os.Stdin.Fd()))
}

func IsOutput() bool { //false in help > file
	return term.IsTerminal(int(os.Stdout.Fd()))
}

func (ed *Editor) Read(prompt string) (line string, interrupted bool, err error) {
	if err := ed.setRaw(); err != nil {
		return "", false, err
	}
	defer ed.Restore()

	ed.term.SetPrompt("") //don't repaint the old one
	if width, height, err := term.GetSize(int(os.Stdout.Fd())); err == nil && width > 0 {
		_ = ed.term.SetSize(width, height)
	}
	ed.term.SetPrompt(prompt)

	ed.keys.interrupted = false
	line, err = ed.term.ReadLine()
	if err == io.EOF { //or it reads the same ^D again
		ed.reset()
	}
	return line, ed.keys.interrupted, err
}

func (ed *Editor) setRaw() error { //read key by key
	state, err := term.MakeRaw(int(os.Stdin.Fd()))
	if err != nil {
		return err
	}

	ed.mu.Lock()
	ed.saved = state
	ed.mu.Unlock()
	return nil
}

func (ed *Editor) Restore() { //back to normal
	ed.mu.Lock()
	defer ed.mu.Unlock()

	if ed.saved != nil {
		_ = term.Restore(int(os.Stdin.Fd()), ed.saved)
		ed.saved = nil
	}
}

/*
	HISTORY for up & down
*/

type History []string

func (r *History) Add(string)      {} //the shell does it
func (r *History) Len() int        { return len(*r) }
func (r *History) At(i int) string { return (*r)[len(*r)-1-i] } //0 = last
