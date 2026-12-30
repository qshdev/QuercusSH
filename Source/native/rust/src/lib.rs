mod extend;
mod remove;
mod text;

use extend::Script;
use text::Text;

/*
    BRIDGE: go calls these, the names are in rust.h too
*/

#[no_mangle]
pub unsafe extern "C" fn qsh_is_protected(path: Text, home: Text) -> bool {
    remove::is_protected(path.path(), home.path())
}

#[no_mangle]
pub unsafe extern "C" fn qsh_remove(path: Text) -> i32 { //0 = ok
    remove::remove(path.bytes())
}

/*
    EXTEND: go keeps the script until qsh_script_close
*/

#[no_mangle]
pub unsafe extern "C" fn qsh_script_open(line: Text) -> Option<Box<Script>> { //null = no script
    Script::open(line.bytes()).map(Box::new)
}

#[no_mangle]
pub unsafe extern "C" fn qsh_script_add(script: &mut Script, line: Text) -> bool { //true = run it
    script.add(line.bytes())
}

#[no_mangle]
pub extern "C" fn qsh_script_text(script: &Script) -> Text {
    Text::new(script.text())
}

#[no_mangle]
pub extern "C" fn qsh_script_close(script: Box<Script>) {
    drop(script);
}
