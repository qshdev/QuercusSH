package parser

import (
	"path/filepath"
	"strings"
)

/*
	FILES: *.txt
*/

func (w *word) files() []string {
	files := findFiles(w.pattern)
	if len(files) == 0 {
		return []string{w.text} //nothing found
	}

	for i, file := range files {
		if strings.HasPrefix(file, "-") { //file, not a flag
			files[i] = "." + string(filepath.Separator) + file
		}
	}
	return files
}
