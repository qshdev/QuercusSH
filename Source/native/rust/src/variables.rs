/*
    VARIABLES: how long is $VAR ${VAR} $? $(command) `command`
*/

pub fn variable_size(text: &[u8]) -> Option<usize> { //None = not closed
    if text[0] == b'`' {
        return close_at(text, b'`');
    }

    match text.get(1) {
        None => Some(1), //only $
        Some(b'?') => Some(2),
        Some(b'{') => close_at(text, b'}'),
        Some(b'(') => close_paren(text),
        Some(_) => Some(1 + name_size(&text[1..])),
    }
}

fn name_size(text: &[u8]) -> usize { //a-z A-Z _ 0-9
    if text[0].is_ascii_digit() {
        return 0;
    }
    text.iter().take_while(|c| c.is_ascii_alphanumeric() || **c == b'_').count()
}

fn close_at(text: &[u8], end: u8) -> Option<usize> {
    text[1..].iter().position(|&c| c == end).map(|i| i + 2)
}

fn close_paren(text: &[u8]) -> Option<usize> { //$(a (b) c)
    let mut depth = 0;
    let mut quote = None;
    let mut i = 0;

    while let Some(&c) = text.get(i) {
        match c {
            b'\\' if quote != Some(b'\'') => i += 1, //skip the escaped one
            _ if quote == Some(c) => quote = None,
            _ if quote.is_some() => {}
            b'\'' | b'"' => quote = Some(c),
            b'(' => depth += 1,
            b')' => {
                depth -= 1;
                if depth == 0 {
                    return Some(i + 1);
                }
            }
            _ => {}
        }
        i += 1;
    }
    None
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn finds_the_end() {
        for (text, size) in [
            ("$", 1), ("$ a", 1), ("$HOME/x", 5), ("$a1-", 3), ("$1a", 1), ("$?x", 2),
            ("${a}b", 4), ("$(a (b) \")\") c", 12), ("$((1+2)) 3", 8), ("`ls` a", 4),
        ] {
            assert_eq!(variable_size(text.as_bytes()), Some(size), "{text}");
        }
        for text in ["${a", "$(a", "`a", "$(a \")"] {
            assert_eq!(variable_size(text.as_bytes()), None, "{text}");
        }
    }
}
