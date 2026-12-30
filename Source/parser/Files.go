package parser

import (
	"path/filepath"
	"strings"
)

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
