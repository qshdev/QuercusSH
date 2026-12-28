package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
)

/*
	WORDS: "cat ~/*.txt" -> cat, /home/me/a.txt, /home/me/b.txt
*/

const escapes = runtime.GOOS != "windows" //in windows \ is for paths

var (
	errQuote = errors.New("missing closing quote")
	errClose = errors.New("missing closing ) } or `")
)

type lexer struct {
	sh    *Shell //nil = don't expand
	line  string
	pos   int
	quote byte //open quote, 0 = none
	word  word
	out   []string
}

type word struct {
	text    string
	pattern string //for * ? [
	started bool   //to keep ""
	glob    bool
}

func rawWords(line string) ([]string, error) { //don't expand
	return readWords(nil, line)
}

func (sh *Shell) words(line string) ([]string, error) { //expand
	return readWords(sh, line)
}

func readWords(sh *Shell, line string) ([]string, error) {
	l := &lexer{sh: sh, line: line}

	for l.pos < len(line) {
		if err := l.next(); err != nil {
			return nil, err
		}
	}

	if l.quote != 0 {
		return nil, errQuote
	}

	l.finish()
	return l.out, nil
}

func (l *lexer) next() error { //read one character
	c := l.line[l.pos]
	char := l.line[l.pos : l.pos+1]

	if (c == '$' || c == '`') && l.quote != '\'' {
		return l.variable()
	}

	switch {
	case l.isEscape():
		l.pos++ //take the next one
		l.word.add(l.line[l.pos:l.pos+1], true)

	case l.quote != 0 && c == l.quote: //close
		l.quote = 0

	case l.quote != 0:
		l.word.add(char, true)

	case c == '\'' || c == '"': //open
		l.quote = c
		l.word.started = true

	case c == ' ' || c == '\t':
		l.finish()

	case l.isHome():
		l.word.add(homeDir(), true)

	default:
		l.word.add(char, false)
	}

	l.pos++
	return nil
}

func (l *lexer) isEscape() bool { //my\ file
	if !escapes || l.line[l.pos] != '\\' || l.pos+1 >= len(l.line) {
		return false
	}

	if l.quote == '"' { //only these inside ""
		return strings.IndexByte("\"\\$`", l.line[l.pos+1]) >= 0
	}

	return l.quote == 0
}

func (l *lexer) isHome() bool { //~ or ~/folder
	if l.sh == nil || l.line[l.pos] != '~' || l.word.started {
		return false
	}

	rest := l.line[l.pos+1:]
	return rest == "" || strings.IndexByte("/\\ \t", rest[0]) >= 0
}

func (l *lexer) variable() error { //$VAR, $(command)
	size := variableSize(l.line[l.pos:])
	if size < 0 {
		return errClose
	}

	raw := l.line[l.pos : l.pos+size]
	l.pos += size

	if l.sh == nil || raw == "$" {
		l.word.add(raw, true)
		return nil
	}

	value := l.sh.valueOf(raw)

	if l.quote == 0 && isCommand(raw) { //one word or many
		for i, part := range strings.Fields(value) {
			if i > 0 {
				l.finish()
			}
			l.word.add(part, true)
		}
		return nil
	}

	if value != "" {
		l.word.add(value, true)
	}
	return nil
}

func (l *lexer) finish() { //save the word
	if l.word.started {
		if l.sh != nil && l.word.glob {
			l.out = append(l.out, l.word.files()...)
		} else {
			l.out = append(l.out, l.word.text)
		}
	}

	l.word = word{}
}

func (w *word) add(s string, quoted bool) {
	w.started = true
	w.text += s

	if quoted && escapes { //"*" is only a *
		s = strings.NewReplacer(`*`, `\*`, `?`, `\?`, `[`, `\[`, `\`, `\\`).Replace(s)
	} else if !quoted && strings.ContainsAny(s, "*?[") {
		w.glob = true
	}

	w.pattern += s
}

/*
	FILES: *.txt
*/

func (w *word) files() []string {
	matches, _ := filepath.Glob(w.pattern)
	var out []string

	for _, m := range matches {
		if findsHidden(w.pattern, m) { //* isn't for .git
			continue
		}

		if strings.HasPrefix(m, "-") { //file, not a flag
			m = "." + string(filepath.Separator) + m
		}
		out = append(out, m)
	}

	if len(out) == 0 {
		return []string{w.text} //nothing found
	}
	return out
}

func findsHidden(pattern, file string) bool {
	p := strings.Split(filepath.ToSlash(pattern), "/")
	f := strings.Split(filepath.ToSlash(file), "/")

	for len(p) > 0 && len(f) > 0 { //from the end, folder by folder
		lastP, lastF := p[len(p)-1], f[len(f)-1]
		if strings.HasPrefix(lastF, ".") && !strings.HasPrefix(lastP, ".") {
			return true
		}
		p, f = p[:len(p)-1], f[:len(f)-1]
	}

	return false
}

/*
	VARIABLES: $VAR ${VAR} $? $(command) `command`
*/

func isCommand(raw string) bool {
	return raw[0] == '`' || strings.HasPrefix(raw, "$(")
}

func variableSize(s string) int { //-1 = not closed
	if s[0] == '`' {
		return closeAt(s, 1, '`')
	}

	if len(s) == 1 {
		return 1 //only $
	}

	switch s[1] {
	case '?':
		return 2
	case '{':
		return closeAt(s, 2, '}')
	case '(':
		return closeParen(s)
	}

	size := 1
	for size < len(s) && isNameChar(s[size], size == 1) {
		size++
	}
	return size
}

func closeAt(s string, from int, end byte) int {
	i := strings.IndexByte(s[from:], end)
	if i < 0 {
		return -1
	}
	return from + i + 1
}

func closeParen(s string) int { //$(a (b) c)
	depth := 0
	var quote byte

	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case escapes && c == '\\' && quote != '\'':
			i++
		case quote != 0:
			if c == quote {
				quote = 0
			}
		case c == '\'' || c == '"':
			quote = c
		case c == '(':
			depth++
		case c == ')':
			depth--
			if depth == 0 {
				return i + 1
			}
		}
	}

	return -1
}

func (sh *Shell) valueOf(raw string) string {
	switch {
	case raw == "$?":
		return strconv.Itoa(sh.status)
	case raw[0] == '`':
		return sh.capture(raw[1 : len(raw)-1])
	case strings.HasPrefix(raw, "$((") && escapes: //math
		return sh.capture("echo " + raw)
	case strings.HasPrefix(raw, "$("):
		return sh.capture(raw[2 : len(raw)-1])
	}

	name := strings.Trim(raw[1:], "{}")
	if !isName(name) { //${VAR:-other}
		return sh.capture(`echo "` + raw + `"`)
	}

	if name == "HOME" {
		return homeDir()
	}
	return os.Getenv(name)
}

func (sh *Shell) capture(command string) string { //get the output
	var out bytes.Buffer
	cmd := systemShell(command)
	cmd.Stdout = &out
	_ = sh.runQuiet(cmd)
	return strings.TrimRight(out.String(), "\r\n")
}

func isName(s string) bool {
	for i := 0; i < len(s); i++ {
		if !isNameChar(s[i], i == 0) {
			return false
		}
	}
	return s != ""
}

func isNameChar(c byte, first bool) bool { //a-z A-Z _ 0-9
	letter := c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c == '_'
	number := c >= '0' && c <= '9'
	return letter || number && !first
}

func homeDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return "~"
	}
	return home
}
