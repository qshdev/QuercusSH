//go:build native && !windows

package native

/*
#cgo CFLAGS: -O3 -Wall -Wextra
#cgo LDFLAGS: -L${SRCDIR}/rust/target/release -lqsh -lm
#cgo linux LDFLAGS: -ldl

#include <stdlib.h>
#include "Files.h"
#include "Rust.h"
*/
import "C"

import (
	"io/fs"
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

func IsProtected(path, home string) bool {
	return bool(C.qsh_is_protected(text(path), text(home)))
}

func Remove(path string) error {
	return pathError("remove", path, int(C.qsh_remove(text(path))))
}

/*
	C
*/

func Cat(path string) error {
	return withPath(path, func(p *C.char) C.Result { return C.qsh_cat(p) })
}

func List(path string, colors bool) error {
	return withPath(path, func(p *C.char) C.Result { return C.qsh_list(p, C.bool(colors)) })
}

func withPath(path string, run func(*C.char) C.Result) error {
	if strings.IndexByte(path, 0) >= 0 { //in c the text ends there
		return pathError("open", path, int(syscall.EINVAL))
	}

	cpath := C.CString(path)
	defer C.free(unsafe.Pointer(cpath))

	result := run(cpath)
	return pathError(C.GoString(result.action), path, int(result.error))
}
