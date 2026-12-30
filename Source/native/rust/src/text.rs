use std::ffi::OsStr;
use std::os::unix::ffi::OsStrExt;
use std::path::Path;

/*
    TEXT: what go & rust send to each other
*/

#[repr(C)]
pub struct Text { //a go string, only borrowed
    start: *const u8,
    size: usize,
}

impl Text {
    //SAFETY: go keeps the string alive
    pub unsafe fn bytes<'a>(&self) -> &'a [u8] {
        if self.size == 0 { //go can send null here
            return &[];
        }
        std::slice::from_raw_parts(self.start, self.size)
    }

    pub unsafe fn path<'a>(&self) -> &'a Path {
        Path::new(OsStr::from_bytes(self.bytes()))
    }
}

#[repr(C)]
pub struct Buffer { //a rust text, go must give it back
    start: *mut u8,
    size: usize,
    space: usize,
}

impl Buffer {
    pub fn new(bytes: Vec<u8>) -> Self {
        let mut bytes = std::mem::ManuallyDrop::new(bytes); //don't free it yet
        Buffer { start: bytes.as_mut_ptr(), size: bytes.len(), space: bytes.capacity() }
    }

    //SAFETY: only one time
    pub unsafe fn free(self) {
        drop(Vec::from_raw_parts(self.start, self.size, self.space));
    }
}
