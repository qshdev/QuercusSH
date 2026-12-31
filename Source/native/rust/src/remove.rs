use std::ffi::OsStr;
use std::os::unix::ffi::OsStrExt;
use std::os::unix::fs::MetadataExt;
use std::path::{Path, PathBuf};
use std::{fs, io};

const INVALID: i32 = 22; //invalid argument

fn as_path(bytes: &[u8]) -> &Path {
    Path::new(OsStr::from_bytes(bytes))
}

pub fn remove(path: &[u8]) -> i32 {
    let path = without_slashes(path);
    if path.ends_with(b"/.") || path.ends_with(b"/..") {
        return INVALID;
    }

    match remove_one(as_path(path)) {
        Ok(()) => 0,
        Err(error) if error.kind() == io::ErrorKind::NotFound => 0, //already removed
        Err(error) => error.raw_os_error().unwrap_or(INVALID),
    }
}

fn remove_one(path: &Path) -> io::Result<()> {
    if fs::symlink_metadata(path)?.is_dir() {
        fs::remove_dir_all(path)
    } else {
        fs::remove_file(path)
    }
}

fn without_slashes(mut path: &[u8]) -> &[u8] { //without the last slash
    while let [start @ .., b'/'] = path {
        if start.is_empty() {
            break;
        }
        path = start;
    }
    path
}

/*
    PROTECTED
*/

type Id = (u64, u64);

pub fn is_protected(path: &[u8], home: &[u8]) -> bool {
    let short = without_slashes(path);
    if short.is_empty() {
        return true;
    }

    let Ok(info) = fs::symlink_metadata(as_path(short)) else {
        return false;
    };

    let target = (info.dev(), info.ino());
    [Path::new("/"), as_path(home), Path::new(".")].iter().any(|dir| is_inside(dir, target))
}

fn is_inside(dir: &Path, target: Id) -> bool {
    let mut path = PathBuf::from(dir);
    let mut last = None;

    while let Ok(info) = fs::metadata(&path) {
        let now = (info.dev(), info.ino());
        if now == target {
            return true;
        }
        if last == Some(now) { //the root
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
    fn protects_important_folders() {
        let home = std::env::temp_dir();
        let protected = |path: &str| is_protected(path.as_bytes(), home.as_os_str().as_bytes());
        for path in ["/", "//", "", ".", "./", "..", "../..", "src/..", home.to_str().unwrap()] {
            assert!(protected(path), "{path}");
        }
        assert!(!protected("Cargo.toml") && !protected("src") && !protected("nope"));
    }
}
