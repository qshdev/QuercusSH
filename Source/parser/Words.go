package parser

import (
	"errors"
	"strings"

	"quercus/Source/system"
)

/*
	WORDS: "cat ~/*.txt" -> cat, /home/me/a.txt, /home/me/b.txt
*/

const escapes = !system.IsWindows //in windows \ is for paths

var (
	errQuote = errors.New("missing closing quote")
	errClose = errors.New("missing closing ) } or `")
)

type ValueOf func(raw string) string //"$HOME" -> "/home/me", the shell knows it

type lexer struct {
	valueOf ValueOf //nil = don't expand
	special bool    //"\n" is a new line
	line    string
	pos     int
	quote   byte //open quote, 0 = none
	word    word
	out     []string
}

type word struct {
	text    string
	pattern string //for * ? [
	started bool   //to keep ""
	glob    bool
}

func RawWords(line string) ([]string, error) { //don't expand
	return readWords(&lexer{line: line})
}

func Words(line string, valueOf ValueOf, special bool) ([]string, error) { //expand
	return readWords(&lexer{line: line, valueOf: valueOf, special: special})
}

func readWords(l *lexer) ([]string, error) {
	for l.pos < len(l.line) {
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

	case l.isSpecial():
		text, size := specialChar(l.line[l.pos:])
		l.word.add(text, true)
		l.pos += size - 1

	case l.quote != 0 && c == l.quote: //close
		l.quote = 0

	case l.quote != 0:
		l.word.add(char, true)

	case c == '\'' || c == '"': //open
		l.quote = c
		l.word.started = true

	case isSpace(c):
		l.finish()

	case l.isHome():
		l.word.add(system.HomeDir(), true)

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

func (l *lexer) isSpecial() bool { //only in quotes
	if !l.special || l.quote == 0 || l.line[l.pos] != '\\' {
		return false
	}

	_, size := specialChar(l.line[l.pos:])
	return size > 0
}

func (l *lexer) isHome() bool { //~ or ~/folder
	if l.valueOf == nil || l.line[l.pos] != '~' || l.word.started {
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

	if l.valueOf == nil || raw == "$" {
		l.word.add(raw, true)
		return nil
	}

	value := l.valueOf(raw)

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

func isCommand(raw string) bool {
	return raw[0] == '`' || strings.HasPrefix(raw, "$(")
}

func (l *lexer) finish() { //save the word
	if l.word.started {
		if l.valueOf != nil && l.word.glob {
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
