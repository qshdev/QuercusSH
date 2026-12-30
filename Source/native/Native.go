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

func IsProtected(path, home string) bool {
	return bool(C.qsh_is_protected(text(path), text(home)))
}

func Remove(path string) error {
	return pathError("remove", path, int(C.qsh_remove(text(path))))
}

type Script struct {
	rust *C.Script
}

func OpenScript(line string) *Script { //nil = it doesn't end in \
	script := C.qsh_script_open(text(line))
	if script == nil {
		return nil
	}
	return &Script{script}
}

func (s *Script) Add(line string) (run bool) {
	return bool(C.qsh_script_add(s.rust, text(line)))
}

func (s *Script) Text() string {
	t := C.qsh_script_text(s.rust)
	return C.GoStringN(t.start, C.int(t.size))
}

func (s *Script) Close() { //only one time
	C.qsh_script_close(s.rust)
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
