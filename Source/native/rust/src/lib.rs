mod compound;
mod glob;
mod operators;
mod remove;
mod text;
mod variables;

use text::{Buffer, Text};

/*
    BRIDGE: go calls these, the names are in rust.h too
*/

#[no_mangle]
pub unsafe extern "C" fn qsh_first_step(line: Text) -> operators::Step {
    operators::first_step(line.bytes())
}

#[no_mangle]
pub unsafe extern "C" fn qsh_pipe_start(step: Text) -> usize {
    operators::pipe_start(step.bytes())
}

#[no_mangle]
pub unsafe extern "C" fn qsh_comment_start(line: Text) -> usize {
    operators::comment_start(line.bytes())
}

#[no_mangle]
pub unsafe extern "C" fn qsh_is_compound(step: Text) -> bool {
    compound::is_compound(step.bytes())
}

#[no_mangle]
pub unsafe extern "C" fn qsh_variable_size(text: Text) -> isize { //-1 = not closed
    variables::variable_size(text.bytes()).map_or(-1, |size| size as isize)
}

#[no_mangle]
pub unsafe extern "C" fn qsh_find_files(pattern: Text) -> Buffer { //names with \0 between them
    Buffer::new(glob::find(pattern.bytes()).join(&0))
}

#[no_mangle]
pub unsafe extern "C" fn qsh_free(buffer: Buffer) {
    buffer.free();
}

#[no_mangle]
pub unsafe extern "C" fn qsh_is_protected(path: Text, home: Text) -> bool {
    remove::is_protected(path.path(), home.path())
}

#[no_mangle]
pub unsafe extern "C" fn qsh_remove(path: Text) -> i32 { //0 = ok
    remove::remove(path.bytes())
}
