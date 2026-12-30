use std::ffi::OsStr;
use std::fs;
use std::os::unix::ffi::{OsStrExt, OsStringExt};
use std::path::Path;

/*
    GLOB: *.txt -> a.txt, b.txt. In the pattern \* is only a *
*/

pub fn find(pattern: &[u8]) -> Vec<Vec<u8>> { //empty = nothing found
    let mut found = vec![Vec::new()];

    for part in pattern.split_inclusive(|&c| c == b'/') { //folder by folder
        let (name, slash) = match part.strip_suffix(b"/") {
            Some(name) => (name, true),
            None => (part, false),
        };

        let Some(tokens) = parse(name) else {
            return Vec::new(); //bad pattern
        };
        found = found.iter().flat_map(|base| find_part(base, name, &tokens, slash)).collect();
    }

    found.retain(|path| as_path(path).symlink_metadata().is_ok());
    found
}

fn as_path(bytes: &[u8]) -> &Path {
    Path::new(OsStr::from_bytes(bytes))
}

fn find_part(base: &[u8], part: &[u8], tokens: &[Token], slash: bool) -> Vec<Vec<u8>> {
    let end: &[u8] = if slash { b"/" } else { b"" };

    if let Some(name) = only_text(tokens) {
        return vec![[base, &name, end].concat()];
    }

    let dir = if base.is_empty() { Path::new(".") } else { as_path(base) };
    let names = fs::read_dir(dir).into_iter().flatten().flatten().map(|e| e.file_name().into_vec());

    let mut names: Vec<_> = names
        .filter(|name| part[0] == b'.' || name[0] != b'.') //* isn't for .git
        .filter(|name| matches(tokens, name))
        .collect();
    names.sort();
    names.iter().map(|name| [base, name, end].concat()).collect()
}

/*
    PATTERN: *.[ch] -> Star, Char(.), Set(c, h)
*/

enum Token<'a> {
    Star,
    Any,
    Char(&'a [u8]),
    Set { negative: bool, ranges: Vec<(u32, u32)> },
}

fn only_text(tokens: &[Token]) -> Option<Vec<u8>> { //None = it has * ? [
    let mut text = Vec::new();
    for token in tokens {
        let Token::Char(c) = token else {
            return None;
        };
        text.extend_from_slice(c);
    }
    Some(text)
}

fn parse(mut text: &[u8]) -> Option<Vec<Token<'_>>> { //None = bad pattern
    let mut tokens = Vec::new();

    while !text.is_empty() {
        let (token, rest) = match text[0] {
            b'*' => (Token::Star, &text[1..]),
            b'?' => (Token::Any, &text[1..]),
            b'[' => parse_set(&text[1..])?,
            _ => {
                let (c, rest) = first_char(text)?;
                (Token::Char(c), rest)
            }
        };
        tokens.push(token);
        text = rest;
    }

    Some(tokens)
}

fn parse_set(mut text: &[u8]) -> Option<(Token<'_>, &[u8])> { //a-z] or !a-z]
    let negative = matches!(text.first(), Some(b'!' | b'^'));
    if negative {
        text = &text[1..];
    }

    let mut ranges = Vec::new();
    while text.first() != Some(&b']') || ranges.is_empty() {
        let (first, rest) = set_char(text)?;
        let (last, rest) = match rest.strip_prefix(b"-") {
            Some(rest) => set_char(rest)?,
            None => (first, rest),
        };
        ranges.push((first, last));
        text = rest;
    }

    Some((Token::Set { negative, ranges }, &text[1..]))
}

fn set_char(text: &[u8]) -> Option<(u32, &[u8])> {
    if matches!(text.first(), None | Some(b'-' | b']')) {
        return None;
    }
    let (c, rest) = first_char(text)?;
    Some((code(c)?, rest)) //broken letters can't be here
}

fn first_char(text: &[u8]) -> Option<(&[u8], &[u8])> { //\* -> *
    let text = text.strip_prefix(b"\\").unwrap_or(text);
    if text.is_empty() {
        return None;
    }
    Some(text.split_at(char_size(text)))
}

fn char_size(text: &[u8]) -> usize { //ñ has 2 bytes
    let size = match text[0] {
        0xf0..=0xf7 => 4,
        0xe0..=0xef => 3,
        0xc0..=0xdf => 2,
        _ => 1,
    };
    match text.get(..size) {
        Some(c) if std::str::from_utf8(c).is_ok() => size,
        _ => 1, //broken letter
    }
}

fn code(c: &[u8]) -> Option<u32> { //None = broken letter
    std::str::from_utf8(c).ok()?.chars().next().map(u32::from)
}

fn matches(tokens: &[Token], name: &[u8]) -> bool {
    let (mut t, mut n) = (0, 0);
    let mut star = None; //the last * and where it ends

    while n < name.len() {
        let size = char_size(&name[n..]);
        let c = &name[n..n + size];

        let equal = match tokens.get(t) {
            Some(Token::Star) => {
                star = Some((t, n));
                t += 1;
                continue;
            }
            Some(Token::Any) => true,
            Some(Token::Char(want)) => *want == c,
            Some(Token::Set { negative, ranges }) => {
                let c = code(c).unwrap_or(char::REPLACEMENT_CHARACTER.into());
                ranges.iter().any(|&(first, last)| (first..=last).contains(&c)) != *negative
            }
            None => false,
        };

        if equal {
            t += 1;
            n += size;
        } else if let Some((star_t, star_n)) = star { //the * takes one more
            n = star_n + char_size(&name[star_n..]);
            star = Some((star_t, n));
            t = star_t + 1;
        } else {
            return false;
        }
    }

    tokens[t..].iter().all(|t| matches!(t, Token::Star))
}

#[cfg(test)]
mod tests {
    use super::*;

    fn check(pattern: &str, name: &str) -> bool {
        parse(pattern.as_bytes()).is_some_and(|tokens| matches(&tokens, name.as_bytes()))
    }

    #[test]
    fn matches_names() {
        for (pattern, name) in [
            ("*", "a"), ("*.txt", "a.b.txt"), ("a*b*c", "axxbyybc"), ("?ñ", "ññ"), ("[a-c]x", "bx"),
            ("[!a-c]x", "dx"), ("[^a]", "b"), ("a**", "a"), ("\\*", "*"), ("[ñ]", "ñ"),
        ] {
            assert!(check(pattern, name), "{pattern} {name}");
        }
        for (pattern, name) in [
            ("*.txt", "a.txt2"), ("?", ""), ("?", "ab"), ("[a-c]", "d"), ("[!a]", "a"), ("a*b", "acd"),
            ("\\*", "a"), ("[a", "[a"), ("[]", "]"),
        ] {
            assert!(!check(pattern, name), "{pattern} {name}");
        }
    }
}
