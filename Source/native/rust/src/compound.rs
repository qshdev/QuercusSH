use crate::operators::plain;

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
    fn finds_compound() {
        for step in ["for i in 1 2", "ls | while read x", "! if a", "f() { a", "{ a"] {
            assert!(is_compound(step.as_bytes()), "{step}");
        }
        for step in ["echo for you", "rm \"a()\"", "echo \"| while\"", "ls", ""] {
            assert!(!is_compound(step.as_bytes()), "{step}");
        }
    }
}
