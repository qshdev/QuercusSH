package terminal

import (
	"bytes"
	"errors"
	"io"
	"os"
	"sync"

	"golang.org/x/term"
)

/*
	LINE EDITOR
*/

type Editor struct {
	term     *term.Terminal
	keys     *keyReader
	prompt   string
	complete Complete
	history  *History
	mu       sync.Mutex
	saved    *term.State
}

type terminalIO struct {
	io.Reader
	io.Writer
}

func (ed *Editor) Write(text []byte) (int, error) {
	painted := bytes.Replace(text, []byte(withoutColors(ed.prompt)), []byte(ed.prompt), 1)
	_, err := os.Stdout.Write(painted)
	return len(text), err
}

func NewEditor(history *History) *Editor {
	if !IsInput() || !IsOutput() || os.Getenv("TERM") == "dumb" {
		return nil
	}

	ed := &Editor{keys: &keyReader{in: os.Stdin}, history: history}
	ed.reset()
	return ed
}

func (ed *Editor) reset() {
	ed.term = term.NewTerminal(terminalIO{ed.keys, ed}, "")
	ed.term.History = ed.history
	ed.term.AutoCompleteCallback = func(line string, pos int, key rune) (string, int, bool) {
		if key != '\t' || pos != len(line) || ed.complete == nil {
			return "", 0, false
		}
		line = ed.pressTab(line)
		return line, len(line), true
	}
}

func IsInput() bool {
	return term.IsTerminal(int(os.Stdin.Fd()))
}

func IsOutput() bool {
	return term.IsTerminal(int(os.Stdout.Fd()))
}

func screenSize() (width, height int) {
	width, height, err := term.GetSize(int(os.Stdout.Fd()))
	if err != nil || width <= 0 || height <= 0 {
		return 80, 24
	}
	return width, height
}

func (ed *Editor) Read(prompt string, complete Complete) (line string, interrupted bool, err error) {
	if err := ed.setRaw(); err != nil {
		return "", false, err
	}
	defer ed.Restore()

	ed.prompt, ed.complete = prompt, complete

	ed.term.SetPrompt("")
	_ = ed.term.SetSize(screenSize())
	ed.term.SetPrompt(withoutColors(prompt))

	ed.keys.interrupted = false
	line, err = ed.term.ReadLine()
	if errors.Is(err, io.EOF) { //closed
		ed.reset()
	}
	return line, ed.keys.interrupted, err
}

func (ed *Editor) setRaw() error {
	state, err := term.MakeRaw(int(os.Stdin.Fd()))
	if err != nil {
		return err
	}

	ed.mu.Lock()
	ed.saved = state
	ed.mu.Unlock()
	return nil
}

func (ed *Editor) Restore() {
	ed.mu.Lock()
	defer ed.mu.Unlock()

	if ed.saved != nil {
		_ = term.Restore(int(os.Stdin.Fd()), ed.saved)
		ed.saved = nil
	}
}

/*
	HISTORY
*/

type History []string

func (r *History) Add(string)      {}
func (r *History) Len() int        { return len(*r) }
func (r *History) At(i int) string { return (*r)[len(*r)-1-i] }
