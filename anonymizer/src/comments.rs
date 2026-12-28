use crate::language::{Language, TooComplex};
use tree_sitter::{Node, Tree};

/// Strip comments and Python docstrings, returning the new source and how many
/// were removed. Line breaks are kept, so line numbers stay the same.
pub fn strip_comments(source: &str, lang: Language) -> Result<(String, usize), TooComplex> {
    let tree = lang.parse(source)?;
    let comments = comments(&tree, lang);

    let mut result = String::with_capacity(source.len());
    let mut end = 0;
    for comment in &comments {
        result.push_str(&source[end..comment.start_byte()]);
        result.extend(source[comment.byte_range()].chars().filter(|&c| c == '\n'));
        end = comment.end_byte();
    }
    result.push_str(&source[end..]);
    Ok((result, comments.len()))
}

fn comments(tree: &Tree, lang: Language) -> Vec<Node<'_>> {
    let mut comments = Vec::new();
    let mut cursor = tree.walk();
    loop {
        let node = cursor.node();
        // A docstring is a string that is a statement of its own.
        let docstring = (lang == Language::Python && node.kind() == "expression_statement" && node.named_child_count() == 1)
            .then(|| node.named_child(0))
            .flatten()
            .filter(|child| child.kind() == "string");
        if node.kind().ends_with("comment") || docstring.is_some() {
            comments.push(docstring.unwrap_or(node));
        } else if cursor.goto_first_child() {
            continue;
        }
        while !cursor.goto_next_sibling() {
            if !cursor.goto_parent() {
                return comments;
            }
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn strips_comments_but_keeps_line_numbers() {
        let code = "// secret comment\nfn main() {\n    let x = 42; // inline secret\n    /* multi\n       line */\n}\n";
        let (stripped, count) = strip_comments(code, Language::Rust).unwrap();
        assert_eq!(count, 3);
        assert_eq!(stripped, "\nfn main() {\n    let x = 42; \n    \n\n}\n");
    }

    #[test]
    fn comment_markers_inside_strings_are_kept() {
        for (code, lang) in [
            (r#"u := "https://acme.dev/x""#, Language::Go),
            (r#"let c = '"'; let u = "a//b";"#, Language::Rust),
            ("fn f<'a>(x: &'a str) {}", Language::Rust),
            ("color = '#ff0000'", Language::Python),
            (r##"sql = """select 1 # not a comment""""##, Language::Python),
            ("const re = /[/*]/;", Language::JavaScript),
        ] {
            assert_eq!(strip_comments(code, lang), Ok((code.to_string(), 0)), "{code}");
        }
    }

    #[test]
    fn strips_python_comments_and_docstrings() {
        let code = "def f():\n    \"\"\"internal\n    notes\"\"\"\n    return 1  # why\n";
        let (stripped, count) = strip_comments(code, Language::Python).unwrap();
        assert_eq!(count, 2);
        assert_eq!(stripped, "def f():\n    \n\n    return 1  \n");
    }
}
