mod parser;
mod remove;

use std::ffi::OsStr;
use std::os::unix::ffi::OsStrExt;
use std::path::Path;

/*
    BRIDGE: go calls these, the names are in Rust.h too
*/

#[repr(C)]
pub struct Text { //a go string, only borrowed
    start: *const u8,
    size: usize,
}

impl Text {
    //SAFETY: go keeps the string alive until we return
    unsafe fn bytes<'a>(&self) -> &'a [u8] {
        if self.size == 0 { //go can send null here
            return &[];
        }
        std::slice::from_raw_parts(self.start, self.size)
    }

    unsafe fn path<'a>(&self) -> &'a Path {
        Path::new(OsStr::from_bytes(self.bytes()))
    }
}

#[no_mangle]
pub unsafe extern "C" fn qsh_first_step(line: Text) -> parser::Step {
    parser::first_step(line.bytes())
}

#[no_mangle]
pub unsafe extern "C" fn qsh_pipe_start(step: Text) -> usize {
    parser::pipe_start(step.bytes())
}

#[no_mangle]
pub unsafe extern "C" fn qsh_comment_start(line: Text) -> usize {
    parser::comment_start(line.bytes())
}

#[no_mangle]
pub unsafe extern "C" fn qsh_is_compound(step: Text) -> bool {
    parser::is_compound(step.bytes())
}

#[no_mangle]
pub unsafe extern "C" fn qsh_is_protected(path: Text, home: Text) -> bool {
    remove::is_protected(path.path(), home.path())
}

#[no_mangle]
pub unsafe extern "C" fn qsh_remove(path: Text) -> i32 { //0 = ok
    remove::remove(path.bytes())
}
