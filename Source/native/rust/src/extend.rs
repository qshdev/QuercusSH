/*
    EXTEND
*/

pub fn ends_open(line: &[u8]) -> bool { //ends with a slash
    let slashes = line.iter().rev().take_while(|&&c| c == b'\\').count();
    slashes % 2 == 1
}

pub fn is_run(line: &[u8]) -> bool {
    line.trim_ascii().eq_ignore_ascii_case(b"run")
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn opens_with_a_slash() {
        for line in ["\\", "ls \\", "ls\\", "a\\\\\\"] {
            assert!(ends_open(line.as_bytes()), "{line}");
        }
        for line in ["", "ls", "ls \\\\", "\\ ls"] {
            assert!(!ends_open(line.as_bytes()), "{line}");
        }
    }

    #[test]
    fn finds_run() {
        assert!(is_run(b" run ") && is_run(b"RUN"));
        assert!(!is_run(b"run it") && !is_run(b""));
    }
}
