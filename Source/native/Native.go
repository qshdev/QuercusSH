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
	NATIVE: go -> rust & c
*/

func text(s string) C.Text { //rust only looks at it
	return C.Text{
		start: (*C.char)(unsafe.Pointer(unsafe.StringData(s))),
		size:  C.size_t(len(s)),
	}
}

func pathError(action, path string, code int) error { //0 = ok
	if code == 0 {
		return nil
	}
	return &fs.PathError{Op: action, Path: path, Err: syscall.Errno(code)}
}

/*
	RUST
*/

func FirstStep(line string) (end, rest int) {
	step := C.qsh_first_step(text(line))
	return int(step.end), int(step.rest)
}

func PipeStart(step string) int {
	return int(C.qsh_pipe_start(text(step)))
}

func CommentStart(line string) int {
	return int(C.qsh_comment_start(text(line)))
}

func IsCompound(step string) bool {
	return bool(C.qsh_is_compound(text(step)))
}

func VariableSize(s string) int {
	return int(C.qsh_variable_size(text(s)))
}

func FindFiles(pattern string) []string {
	found := C.qsh_find_files(text(pattern))
	defer C.qsh_free(found)

	if found.size == 0 {
		return nil
	}
	return strings.Split(C.GoStringN(found.start, C.int(found.size)), "\x00")
}

func IsProtected(path, home string) bool {
	return bool(C.qsh_is_protected(text(path), text(home)))
}

func Remove(path string) error {
	return pathError("remove", path, int(C.qsh_remove(text(path))))
}

/*
	C
*/

type Counter = C.Counter //for cat -n

func Cat(path string) error {
	return withPath(path, func(p *C.char) C.Result { return C.QshCat(p) })
}

func CatLines(path string, counter *Counter) error {
	return withPath(path, func(p *C.char) C.Result { return C.QshCatLines(p, counter) })
}

func List(path string, colors bool) error {
	return withPath(path, func(p *C.char) C.Result { return C.QshList(p, C.bool(colors)) })
}

func History(path string, print, colors bool) (total int, err error) {
	var count C.size_t
	err = withPath(path, func(p *C.char) C.Result {
		return C.QshHistory(p, C.bool(print), C.bool(colors), &count)
	})
	return int(count), err
}

func withPath(path string, run func(*C.char) C.Result) error {
	if strings.IndexByte(path, 0) >= 0 { //in c the text ends there
		return pathError("open", path, int(syscall.EINVAL))
	}

	cpath := C.CString(path)
	defer C.free(unsafe.Pointer(cpath))

	result := run(cpath)
	if syscall.Errno(result.error) == syscall.EPIPE { //history | head: nobody reads
		os.Exit(128 + int(syscall.SIGPIPE))
	}
	return pathError(C.GoString(result.action), path, int(result.error))
}
