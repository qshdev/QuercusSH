package terminal

import (
	"fmt"
	"os"
	"regexp"
	"strings"
	"unicode/utf8"
)

/*
	MENU
*/

type Complete func(line string) (before string, options []string)

func (ed *Editor) pressTab(line string) string {
	if strings.TrimSpace(line) == "" {
		return line + tabSpaces
	}

	before, options := ed.complete(line)
	name := ""

	switch len(options) {
	case 0:
		return line
	case 1:
		name = options[0]
	default:
		name = ed.choose(line, options)
	}

	switch {
	case name == "":
		return line
	case isFolder(name):
		return before + name
	}
	return before + name + " "
}

func isFolder(name string) bool {
	return strings.HasSuffix(name, "/")
}

func (ed *Editor) choose(line string, options []string) string {
	width, height := screenSize()
	menu := newGrid(options, width)
	used := utf8.RuneCountInString(withoutColors(ed.prompt) + line)
	column := used % width
	room := max(2, height-2-used/width)
	chosen, top := -1, 0

	defer fmt.Fprint(os.Stdout, "\033[J") //remove the menu

	for {
		top = drawMenu(&menu, chosen, top, column, width, room)

		key, err := ed.keys.next()
		if err != nil {
			return ""
		}

		switch key {
		case keyTab, keyUp, keyDown, keyLeft, keyRight:
			chosen = menu.move(chosen, key)
			continue
		}

		if chosen < 0 {
			ed.keys.giveBack(key)
			return ""
		}

		if key == keyBackspace { //cancel
			return ""
		}

		end := " "
		if isFolder(options[chosen]) {
			end = "/"
		}
		if key != keyEnter && key != end { //keep writing
			ed.keys.giveBack(key)
		}
		return options[chosen]
	}
}

func drawMenu(menu *grid, chosen, top, column, width, room int) (newTop int) {
	visible := min(menu.rows, room)
	if menu.rows > visible {
		visible-- //space for the dots
	}

	if chosen >= 0 {
		row := chosen % menu.rows
		top = min(top, row)
		top = max(top, row-visible+1)
	}

	screen := "\033[J"
	lines := visible
	for row := top; row < top+visible; row++ {
		screen += "\r\n" + menu.row(row, chosen, width)
	}
	if menu.rows > visible {
		screen += "\r\n ... "
		lines++
	}

	screen += fmt.Sprintf("\033[%dA\033[%dG", lines, column+1) //back to the line
	fmt.Fprint(os.Stdout, screen)
	return top
}

var colors = regexp.MustCompile("\033\\[[0-9;]*m")

func withoutColors(text string) string {
	return colors.ReplaceAllString(text, "")
}
