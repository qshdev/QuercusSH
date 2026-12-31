//go:build native && !windows

package native

/*
#cgo CFLAGS: -O3 -Wall -Wextra
#cgo LDFLAGS: -L${SRCDIR}/rust/target/release -lqsh -lm
#cgo linux LDFLAGS: -ldl

#include <stdlib.h>
#include "commands.h"
#include "rust.h"
*/
import "C"

import (
	"io/fs"
	"os"
	"strings"
	"syscall"
	"unsafe"
)

/*
	NATIVE
*/

func init() {
	C.QshStart()
}

func withText(text string, use func(*C.char)) {
	copied := C.CString(text)
	defer C.free(unsafe.Pointer(copied))
	use(copied)
}

func run(action, text string, use func(*C.char) C.int) error {
	code := syscall.EINVAL
	if !strings.Contains(text, "\x00") { //c cannot read it
		withText(text, func(p *C.char) { code = syscall.Errno(use(p)) })
	}

	switch code {
	case 0:
		return nil
	case syscall.EPIPE: //nobody is reading
		os.Exit(128 + int(syscall.SIGPIPE))
	case syscall.EISDIR: //it is a folder
		action = "read"
	}
	return &fs.PathError{Op: action, Path: text, Err: code}
}

/*
	RUST
*/

func EndsOpen(line string) (yes bool) {
	withText(line, func(l *C.char) { yes = bool(C.qsh_ends_open(l)) })
	return yes
}

func IsRun(line string) (yes bool) {
	withText(line, func(l *C.char) { yes = bool(C.qsh_is_run(l)) })
	return yes
}

func IsProtected(path, home string) (yes bool) {
	withText(path, func(p *C.char) {
		withText(home, func(h *C.char) { yes = bool(C.qsh_is_protected(p, h)) })
	})
	return yes
}

func Remove(path string) error {
	return run("remove", path, func(p *C.char) C.int { return C.int(C.qsh_remove(p)) })
}

/*
	C
*/

type Counter = C.Counter

func Cat(path string) error {
	return run("open", path, func(p *C.char) C.int { return C.QshCat(p) })
}

func CatLines(path string, counter *Counter) error {
	return run("open", path, func(p *C.char) C.int { return C.QshCatLines(p, counter) })
}

func List(path string, colors bool) error {
	return run("open", path, func(p *C.char) C.int { return C.QshList(p, C.bool(colors)) })
}

func Date(format string) error {
	return run("write", format, func(f *C.char) C.int { return C.QshDate(f) })
}

func MakeDir(path string, parents bool) error {
	return run("mkdir", path, func(p *C.char) C.int { return C.QshMakeDir(p, C.bool(parents)) })
}

func History(path string, print, colors bool) (total int, err error) {
	var count C.size_t
	err = run("open", path, func(p *C.char) C.int {
		return C.QshHistory(p, C.bool(print), C.bool(colors), &count)
	})
	return int(count), err
}

func Programs(folders, start string) []string {
	return findNames(folders, start, func(f, s *C.char, names **C.char) { C.QshPrograms(f, s, names) })
}

func Files(folder, start string) []string {
	return findNames(folder, start, func(f, s *C.char, names **C.char) { C.QshFiles(f, s, names) })
}

func findNames(where, start string, find func(where, start *C.char, names **C.char)) []string {
	var names *C.char
	withText(where, func(w *C.char) {
		withText(start, func(s *C.char) { find(w, s, &names) })
	})
	defer C.free(unsafe.Pointer(names))
	return strings.FieldsFunc(C.GoString(names), func(c rune) bool { return c == '\n' })
}
