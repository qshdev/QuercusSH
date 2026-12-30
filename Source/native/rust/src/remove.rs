use std::ffi::OsStr;
use std::os::unix::ffi::OsStrExt;
use std::os::unix::fs::MetadataExt;
use std::path::{Path, PathBuf};
use std::{fs, io};

const INVALID: i32 = 22; //EINVAL

pub fn remove(path: &[u8]) -> i32 {
    let path = without_slashes(path);
    if path.ends_with(b"/.") || path.ends_with(b"/..") { //too strange
        return INVALID;
    }

    match remove_one(Path::new(OsStr::from_bytes(path))) {
        Ok(()) => 0,
        Err(error) if error.kind() == io::ErrorKind::NotFound => 0, //someone was faster
        Err(error) => error.raw_os_error().unwrap_or(INVALID),
    }
}

fn remove_one(path: &Path) -> io::Result<()> {
    if fs::symlink_metadata(path)?.is_dir() {
        fs::remove_dir_all(path) //it never follows links
    } else {
        fs::remove_file(path)
    }
}

fn without_slashes(path: &[u8]) -> &[u8] { //link/ is the link
    let mut short = path;
    while short.len() > 1 && short.ends_with(b"/") {
        short = &short[..short.len() - 1];
    }
    short
}

/*
    PROTECTED: root, home & current dir. We compare the real folder, so links can't trick us
*/

type Id = (u64, u64); //every file has its own

pub fn is_protected(path: &Path, home: &Path) -> bool {
    let short = without_slashes(path.as_os_str().as_bytes());
    if short.is_empty() {
        return true;
    }

    let Ok(info) = fs::symlink_metadata(OsStr::from_bytes(short)) else {
        return false; //it doesn't exist
    };

    let target = (info.dev(), info.ino());
    [Path::new("/"), home, Path::new(".")].iter().any(|dir| is_inside(dir, target))
}

fn is_inside(dir: &Path, target: Id) -> bool { //look at dir & its parents
    let mut path = PathBuf::from(dir);
    let mut last = None;

    while let Ok(info) = fs::metadata(&path) {
        let now = (info.dev(), info.ino());
        if now == target {
            return true;
        }
        if last == Some(now) { //the root is its own parent
            return false;
        }
        last = Some(now);
        path.push("..");
    }
    false
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn protects_important_folders() { //only asks, never removes
        let home = std::env::temp_dir();
        let protected = |path: &str| is_protected(Path::new(path), &home);
        for path in ["/", "//", "", ".", "./", "..", "../..", "src/..", home.to_str().unwrap()] {
            assert!(protected(path), "{path}");
        }
        assert!(!protected("Cargo.toml") && !protected("src") && !protected("nope"));
    }
}
