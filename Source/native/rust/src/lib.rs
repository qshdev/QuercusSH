mod extend;
mod remove;

use std::ffi::{c_char, CStr};

/*
    BRIDGE
*/

unsafe fn bytes<'a>(text: *const c_char) -> &'a [u8] {
    CStr::from_ptr(text).to_bytes()
}

#[no_mangle]
pub unsafe extern "C" fn qsh_ends_open(line: *const c_char) -> bool {
    extend::ends_open(bytes(line))
}

#[no_mangle]
pub unsafe extern "C" fn qsh_is_run(line: *const c_char) -> bool {
    extend::is_run(bytes(line))
}

#[no_mangle]
pub unsafe extern "C" fn qsh_is_protected(path: *const c_char, home: *const c_char) -> bool {
    remove::is_protected(bytes(path), bytes(home))
}

#[no_mangle]
pub unsafe extern "C" fn qsh_remove(path: *const c_char) -> i32 {
    remove::remove(bytes(path))
}
