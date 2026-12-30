/*
    EXTEND: the lines of a script, only in the RAM
*/

pub struct Script {
    text: Vec<u8>,
}

impl Script {
    pub fn open(line: &[u8]) -> Option<Self> { //None = it doesn't end in \
        if line == b"\\" {
            return Some(Script { text: Vec::new() });
        }
        ends_open(line).then(|| Script { text: [line, b"\n"].concat() })
    }

    pub fn add(&mut self, line: &[u8]) -> bool { //true = run it
        if line.trim_ascii().eq_ignore_ascii_case(b"run") {
            return true;
        }

        self.text.extend_from_slice(line);
        self.text.push(b'\n');
        false
    }

    pub fn text(&self) -> &[u8] {
        &self.text
    }
}

fn ends_open(line: &[u8]) -> bool { //ls \ yes, ls \\ no
    let slashes = line.iter().rev().take_while(|&&c| c == b'\\').count();
    slashes % 2 == 1
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn opens_with_a_slash() {
        for line in ["\\", "ls \\", "ls\\", "a\\\\\\"] {
            assert!(Script::open(line.as_bytes()).is_some(), "{line}");
        }
        for line in ["", "ls", "ls \\\\", "\\ ls"] {
            assert!(Script::open(line.as_bytes()).is_none(), "{line}");
        }
    }

    #[test]
    fn saves_until_run() {
        let mut script = Script::open(b"\\").unwrap();
        assert!(!script.add(b"cd repo"));
        assert!(!script.add(b"  run it"));
        assert!(script.add(b" run "));
        assert_eq!(script.text(), b"cd repo\n  run it\n");
    }
}
