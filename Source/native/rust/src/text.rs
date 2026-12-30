use std::ffi::OsStr;
use std::os::unix::ffi::OsStrExt;
use std::path::Path;

/*
    TEXT: what go & rust send to each other
*/

#[repr(C)]
pub struct Text { //borrowed, nobody frees it
    start: *const u8,
    size: usize,
}

impl Text {
    pub fn new(bytes: &[u8]) -> Self {
        Text { start: bytes.as_ptr(), size: bytes.len() }
    }

    //SAFETY: go keeps the string alive
    pub unsafe fn bytes<'a>(&self) -> &'a [u8] {
        if self.size == 0 { //go can send null here
            return &[];
        }
        std::slice::from_raw_parts(self.start, self.size)
    }

    pub unsafe fn path<'a>(&self) -> &'a Path {
        as_path(self.bytes())
    }
}

pub fn as_path(bytes: &[u8]) -> &Path {
    Path::new(OsStr::from_bytes(bytes))
}
