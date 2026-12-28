//! Turns an answer about masked code back into the user's own names.
//!
//! web/src/lib/restore.ts does the same in the browser. Both are checked against
//! tests/fixtures/restore.json; change them together.

use crate::names::NameMapping;
use crate::words::PLACEHOLDER;
use regex::{Captures, Regex};
use std::collections::HashMap;
use std::sync::LazyLock;

#[derive(Debug, PartialEq)]
pub struct Restored {
    pub text: String,
    /// Placeholders that stand for nothing: the AI may have made them up.
    pub unknown: Vec<String>,
}

static NAME: LazyLock<Regex> = LazyLock::new(|| Regex::new(r"[\p{L}\p{N}_]+").unwrap());
static MADE_UP: LazyLock<Regex> = LazyLock::new(|| {
    Regex::new(r"^_*(?:[Ff]unc|[Tt]ype|[Vv]ar|[Aa]rg|[Ff]ield|[Vv]ariant|[Pp]kg|[Pp]ath|[Hh]idden|CONST)_[0-9]+$").unwrap()
});

pub fn restore(text: &str, names: &[NameMapping]) -> Restored {
    let originals: HashMap<&str, &str> =
        names.iter().map(|m| (m.anonymized.as_str(), m.original.as_str())).collect();
    let mut unknown: Vec<String> = Vec::new();

    let text = NAME.replace_all(text, |found: &Captures| {
        let name = &found[0];
        if let Some(original) = originals.get(name) {
            return original.to_string();
        }
        if MADE_UP.is_match(name) {
            if !unknown.iter().any(|u| u == name) {
                unknown.push(name.to_string());
            }
            return name.to_string();
        }
        restore_words(name, &originals)
    });
    Restored { text: text.into_owned(), unknown }
}

/// `validateOrg1Refund` becomes `validateAcmeRefund`, also when the AI came up with
/// that name or spells the word in a way the code did not (`ORG1_LIMIT`).
fn restore_words(name: &str, originals: &HashMap<&str, &str>) -> String {
    PLACEHOLDER
        .replace_all(name, |found: &Captures| {
            let start = found.get(0).expect("the whole match").start();
            let previous = name[..start].chars().next_back();
            let inside_word = match &found[1] {
                "org" => previous.is_some_and(char::is_alphabetic), // Borg1
                "ORG" => previous.is_some_and(char::is_uppercase),
                _ => false,
            };
            if inside_word {
                return found[0].to_string();
            }
            if let Some(original) = originals.get(&found[0]) {
                return original.to_string();
            }
            let other = ["org", "Org", "ORG"].iter().find_map(|p| originals.get(format!("{p}{}", &found[2]).as_str()));
            match (other, &found[1]) {
                (None, _) => found[0].to_string(),
                (Some(word), "org") => word.to_lowercase(),
                (Some(word), "ORG") => word.to_uppercase(),
                (Some(word), _) => {
                    let lower = word.to_lowercase();
                    let mut chars = lower.chars();
                    chars.next().map(|c| c.to_uppercase().chain(chars).collect()).unwrap_or_default()
                }
            }
        })
        .into_owned()
}

#[cfg(test)]
mod tests {
    use super::*;

    #[derive(serde::Deserialize)]
    struct Case {
        names: Vec<NameMapping>,
        text: String,
        restored: String,
        unknown: Vec<String>,
    }

    #[test]
    fn shared_cases() {
        let cases: Vec<Case> = serde_json::from_str(include_str!("../tests/fixtures/restore.json")).unwrap();
        for case in cases {
            let expected = Restored { text: case.restored, unknown: case.unknown };
            assert_eq!(restore(&case.text, &case.names), expected, "input: {}", case.text);
        }
    }
}
