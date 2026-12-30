/*
    OPERATORS: && || ; | < > &
*/

#[repr(C)]
#[derive(Debug, PartialEq)]
pub struct Step {
    pub end: usize,  //where the step ends
    pub rest: usize, //where the next one starts
}

struct Plain<'a> { //positions out of quotes, \ and ( )
    line: &'a [u8],
    pos: usize,
    quote: Option<u8>,
    depth: usize,
}

fn plain(line: &[u8]) -> Plain<'_> {
    Plain { line, pos: 0, quote: None, depth: 0 }
}

impl Iterator for Plain<'_> {
    type Item = usize;

    fn next(&mut self) -> Option<usize> {
        while let Some(&c) = self.line.get(self.pos) {
            let i = self.pos;
            self.pos += 1;

            match c {
                b'\\' if self.quote != Some(b'\'') => self.pos += 1, //skip the escaped one
                _ if self.quote == Some(c) => self.quote = None,
                _ if self.quote.is_some() => {}
                b'\'' | b'"' | b'`' => self.quote = Some(c),
                b'(' => self.depth += 1,
                b')' => self.depth = self.depth.saturating_sub(1),
                _ if self.depth == 0 => return Some(i),
                _ => {}
            }
        }
        None
    }
}

pub fn first_step(line: &[u8]) -> Step { //cut in the first && || ;
    for i in plain(line) {
        if line[i] == b';' {
            return Step { end: i, rest: i + 1 };
        }
        if line[i..].starts_with(b"&&") || line[i..].starts_with(b"||") {
            return Step { end: i, rest: i + 2 };
        }
    }
    Step { end: line.len(), rest: line.len() }
}

pub fn pipe_start(step: &[u8]) -> usize { //first | < > &
    plain(step).find(|&i| b"|<>&".contains(&step[i])).unwrap_or(step.len())
}

pub fn comment_start(line: &[u8]) -> usize { //ls #this part
    let starts_word = |i: usize| i == 0 || b" \t;|&".contains(&line[i - 1]);
    plain(line).find(|&i| line[i] == b'#' && starts_word(i)).unwrap_or(line.len())
}

/*
    COMPOUND: for, if ... they use ; inside, don't cut them
*/

const COMPOUND_WORDS: &[&str] = &[
    "for", "while", "until", "if", "case", "select", "function", "{", "[[", //
    "set", "source", ".", "eval", "trap", "exec", "shopt", "umask", "ulimit", //they change sh
    "readonly", "local", "read", "shift",
];

pub fn is_compound(step: &[u8]) -> bool {
    let after_pipe = |i: usize| b"|&".contains(&step[i]) && starts_compound(&step[i + 1..]); //ls | while ...
    starts_function(step) || starts_compound(step) || plain(step).any(after_pipe)
}

fn starts_compound(text: &[u8]) -> bool { //look at the first word
    let text = String::from_utf8_lossy(text);
    let first = text.split_whitespace().find(|w| !matches!(*w, "!" | "time"));
    first.is_some_and(|w| COMPOUND_WORDS.contains(&w))
}

fn starts_function(text: &[u8]) -> bool { //hello() {
    let Some(open) = text.iter().position(|&c| c == b'(') else {
        return false;
    };

    let name = text[..open].trim_ascii();
    let is_word = !name.is_empty() && name.iter().all(|c| c.is_ascii_alphanumeric() || *c == b'_');
    is_word && text[open + 1..].trim_ascii_start().starts_with(b")")
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn cuts_steps() {
        let cases: [(&str, usize, usize); 5] = [
            ("ls", 2, 2),
            ("cd a && ls; pwd", 5, 7),
            ("echo \"a && b\" || ls", 14, 16),
            ("echo $(a; b)", 12, 12),
            ("a\\;b; c", 4, 5),
        ];
        for (line, end, rest) in cases {
            assert_eq!(first_step(line.as_bytes()), Step { end, rest }, "{line}");
        }
    }

    #[test]
    fn finds_compound() {
        for step in ["for i in 1 2", "ls | while read x", "! if a", "f() { a", "{ a"] {
            assert!(is_compound(step.as_bytes()), "{step}");
        }
        for step in ["echo for you", "rm \"a()\"", "echo \"| while\"", "ls", ""] {
            assert!(!is_compound(step.as_bytes()), "{step}");
        }
    }

    #[test]
    fn finds_pipes_and_comments() {
        assert_eq!(pipe_start(b"ls | wc"), 3);
        assert_eq!(pipe_start(b"echo \"a > b\""), 12);
        assert_eq!(comment_start(b"ls #x"), 3);
        assert_eq!(comment_start(b"echo a#b"), 8);
    }
}
