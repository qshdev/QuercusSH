package terminal

import (
	"strings"
	"unicode/utf8"
)

/*
	GRID
*/

const (
	between  = " / "
	selected = "\033[7m" //white & black
	normal   = "\033[0m"
)

type grid struct {
	names  []string
	rows   int
	widths []int
}

func newGrid(names []string, width int) grid {
	columns := min(len(names), width/len(between)+1)

	for ; ; columns-- { //as many columns as fit
		rows := (len(names) + columns - 1) / columns
		widths := columnWidths(names, rows)

		total := len("  ") + len(between)*(len(widths)-1)
		for _, w := range widths {
			total += w
		}
		if total < width || columns == 1 {
			return grid{names: names, rows: rows, widths: widths}
		}
	}
}

func columnWidths(names []string, rows int) []int {
	widths := make([]int, (len(names)+rows-1)/rows)
	for i, name := range names {
		widths[i/rows] = max(widths[i/rows], utf8.RuneCountInString(name))
	}
	return widths
}

func (g *grid) row(row, chosen, width int) string {
	line := " "

	for column, size := range g.widths {
		i := column*g.rows + row
		if i >= len(g.names) {
			break
		}
		if column > 0 {
			line += between
		}

		name := g.names[i]
		if long := []rune(name); len(long) > width-3 { //tiny screen
			name = string(long[:max(1, width-3)])
		}
		space := strings.Repeat(" ", max(0, size-utf8.RuneCountInString(name)))
		if len(g.widths) == 1 {
			space = ""
		}

		if i == chosen {
			name = selected + name + normal
		}
		line += name + space
	}

	return line + " "
}

func (g *grid) move(chosen int, key string) int {
	if chosen < 0 {
		return 0
	}

	last := len(g.names) - 1
	switch key {
	case keyTab, keyDown: //next column at the end
		chosen++
	case keyUp:
		chosen--
	case keyRight:
		if chosen+g.rows <= last {
			chosen += g.rows
		}
	case keyLeft:
		if chosen-g.rows >= 0 {
			chosen -= g.rows
		}
	}

	if chosen > last {
		return 0
	}
	if chosen < 0 {
		return last
	}
	return chosen
}
