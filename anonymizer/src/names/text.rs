//! Names inside strings, comments and prose.
//!
//! Prose is full of ordinary words, so `order` stays in "the order is late" even if
//! a variable has that name. Compound names such as `riskScore`, and strings that
//! consist of just the name (`row["order"]`), are always replaced.

use super::naming::{is_name_char, Category, Namer};
use super::{known, Choices};
use regex::{Regex, RegexBuilder};
use std::sync::LazyLock;
use tree_sitter::Node;

#[derive(Debug, Clone, Copy, PartialEq)]
pub enum Place {
    String,
    Prose,
    /// Code that the parser does not look into: the body of a C macro.
    Code,
}

/// What kind of text a node holds, if it is text.
pub fn place(node: Node) -> Option<Place> {
    let kind = node.kind();
    if kind.ends_with("comment") {
        return Some(Place::Prose);
    }
    let leaf = node.child_count() == 0 && node.is_named();
    match kind {
        "string_start" | "string_end" => None,
        "preproc_arg" if leaf => Some(Place::Code),
        "jsx_text" if leaf => Some(Place::Prose),
        _ if leaf && kind.contains("string") => Some(Place::String),
        _ => None,
    }
}

static HOST: LazyLock<Regex> = LazyLock::new(|| Regex::new(r"[a-z][a-z0-9+]*://([A-Za-z0-9.-]+\.[A-Za-z]{2,})").unwrap());

const PUBLIC_HOSTS: [&str; 18] = [
    "example.com", "example.org", "example.net", "github.com", "gitlab.com", "google.com", "googleapis.com", "stripe.com",
    "amazonaws.com", "azure.com", "microsoft.com", "npmjs.org", "pypi.org", "crates.io", "w3.org", "openai.com",
    "anthropic.com", "slack.com",
];

pub struct TextMasker<'m> {
    namer: &'m mut Namer,
    /// Text to hide that is not a single name, such as `api.acme.com`.
    phrases: Option<Regex>,
    choices: &'m Choices,
    visible: &'m mut Vec<String>,
}

impl<'m> TextMasker<'m> {
    pub fn new(namer: &'m mut Namer, choices: &'m Choices, visible: &'m mut Vec<String>) -> Self {
        let phrases: Vec<String> = choices
            .hide
            .iter()
            .filter(|h| !h.trim().is_empty() && !h.chars().all(is_name_char))
            .map(|h| regex::escape(h.trim()))
            .collect();
        let phrases = (!phrases.is_empty())
            .then(|| RegexBuilder::new(&phrases.join("|")).case_insensitive(true).build().ok())
            .flatten();
        Self { namer, phrases, choices, visible }
    }

    pub fn mask(&mut self, text: &str, place: Place) -> String {
        let mut result = String::with_capacity(text.len());
        let mut end = 0;
        for phrase in self.phrases.clone().iter().flat_map(|p| p.find_iter(text)) {
            result.push_str(&self.mask_words(&text[end..phrase.start()], place));
            result.push_str(&self.namer.rename(phrase.as_str(), Category::Text));
            end = phrase.end();
        }
        result.push_str(&self.mask_words(&text[end..], place));

        for host in HOST.captures_iter(&result).map(|c| c[1].to_lowercase()) {
            let public = PUBLIC_HOSTS.iter().any(|p| host.strip_suffix(p).is_some_and(|sub| sub.is_empty() || sub.ends_with('.')));
            if !public && !self.choices.keeps(&host) {
                self.visible.push(host);
            }
        }
        result
    }

    fn mask_words(&mut self, text: &str, place: Place) -> String {
        let mut result = String::with_capacity(text.len());
        let mut rest = text;
        while let Some(c) = rest.chars().next() {
            let len = if c == '\\' {
                // Keep escapes whole, so that \n in "\ntotal" is not read as "ntotal".
                1 + rest[1..].chars().next().map_or(0, char::len_utf8)
            } else if is_name_char(c) {
                let len = rest.find(|c| !is_name_char(c)).unwrap_or(rest.len());
                let quoted = is_quoted(result.chars().next_back(), rest[len..].chars().next(), place);
                let word = &rest[..len];
                match self.replacement(word, quoted || place == Place::Code) {
                    Some(replacement) => result.push_str(&replacement),
                    None => result.push_str(word),
                }
                rest = &rest[len..];
                continue;
            } else {
                c.len_utf8()
            };
            result.push_str(&rest[..len]);
            rest = &rest[len..];
        }
        result
    }

    fn replacement(&mut self, word: &str, quoted: bool) -> Option<String> {
        if self.choices.hides(word) {
            return Some(self.namer.rename(word, Category::Text));
        }
        let placeholder = word.contains("REDACTED"); // left by the secret rules
        if placeholder || self.choices.keeps(word) || known::is_generic(word) {
            return None;
        }
        let compound = is_compound(word);
        if quoted || compound {
            if let Some(replacement) = self.namer.rename_variant(word) {
                return Some(replacement);
            }
        }
        // A table name in a query, or the name of something in another file.
        if compound || self.namer.get(word).is_some() {
            self.visible.push(word.to_string());
        }
        None
    }
}

/// `riskScore`, `risk_score` or `RISK_SCORE`, but not `Risk`.
fn is_compound(word: &str) -> bool {
    let stem = word.trim_matches('_');
    stem.contains('_') || stem.chars().zip(stem.chars().skip(1)).any(|(a, b)| a.is_lowercase() && b.is_uppercase())
}

/// Whether a word stands alone between quotes or in the braces of a format string.
fn is_quoted(before: Option<char>, after: Option<char>, place: Place) -> bool {
    let at_edge = place == Place::String;
    match before {
        None => at_edge && after.is_none(),
        Some('{') => matches!(after, Some('}' | ':')),
        Some('"' | '\'' | '`') => matches!(after, Some('"' | '\'' | '`' | ',')),
        _ => false,
    }
}
