//! Hides single words, such as a company or product name, wherever they appear.
//!
//! `acme` turns `refundAcmeOrder` into `refundOrg1Order`. The rest of the name stays
//! readable, which helps an AI understand the code. Every occurrence changes in the
//! same way, so the code keeps working.

use crate::names::NameMapping;
use regex::{Regex, RegexBuilder};
use std::collections::{HashMap, HashSet};
use std::sync::LazyLock;

/// `org1`, `Org1` or `ORG1`: the spelling follows the word it replaces.
pub(crate) static PLACEHOLDER: LazyLock<Regex> = LazyLock::new(|| Regex::new(r"(org|Org|ORG)([0-9]+)").unwrap());

pub struct WordMasker {
    pattern: Option<Regex>,
    /// Exact spelling -> placeholder.
    names: HashMap<String, String>,
    /// Lowercase spelling -> number, so that `acme` and `Acme` share one.
    numbers: HashMap<String, usize>,
    used: HashSet<String>,
    /// Numbers that already mean something in the source.
    taken: HashSet<usize>,
    mappings: Vec<NameMapping>,
    leftover: Vec<String>,
}

impl WordMasker {
    /// `known` are replacements from earlier files, which are used again.
    pub fn new(words: &[String], known: &[NameMapping], source: &str) -> Self {
        let mut words: Vec<&str> = words.iter().map(|w| w.trim()).filter(|w| !w.is_empty()).collect();
        words.sort_by_key(|w| std::cmp::Reverse(w.len()));
        let pattern = words.iter().map(|w| regex::escape(w)).collect::<Vec<_>>().join("|");
        let pattern = (!words.is_empty())
            // Digits belong to the word: `acme2` must not become `org12`.
            .then(|| RegexBuilder::new(&format!("(?:{pattern})[0-9]*")).case_insensitive(true).build().ok())
            .flatten();

        let mut masker = Self {
            pattern,
            names: HashMap::new(),
            numbers: HashMap::new(),
            used: HashSet::new(),
            taken: PLACEHOLDER.captures_iter(source).filter_map(|c| c[2].parse().ok()).collect(),
            mappings: Vec::new(),
            leftover: Vec::new(),
        };
        for NameMapping { original, anonymized } in known {
            let Some(number) = placeholder_number(anonymized) else { continue };
            masker.names.insert(original.clone(), anonymized.clone());
            masker.numbers.entry(original.to_lowercase()).or_insert(number);
            masker.taken.insert(number);
        }
        masker
    }

    pub fn mask(&mut self, text: &str) -> String {
        let Some(pattern) = self.pattern.clone() else { return text.to_string() };
        let mut result = String::with_capacity(text.len());
        let mut end = 0;
        for found in pattern.find_iter(text) {
            if !stands_alone(text, found.start(), found.end()) {
                self.leftover.push(surrounding_name(text, found.start(), found.end()).to_string());
                continue;
            }
            result.push_str(&text[end..found.start()]);
            result.push_str(&self.replacement(found.as_str()));
            end = found.end();
        }
        result.push_str(&text[end..]);
        result
    }

    fn replacement(&mut self, spelling: &str) -> String {
        let placeholder = match self.names.get(spelling) {
            Some(placeholder) => placeholder.clone(),
            None => {
                let style = Style::of(spelling);
                let same_word = self.numbers.get(&spelling.to_lowercase()).map(|n| style.apply(*n));
                // `AcmePay` and `Acmepay` look alike in lowercase but need different numbers.
                let placeholder = same_word
                    .filter(|p| !self.names.values().any(|used| used == p))
                    .unwrap_or_else(|| style.apply(self.next_number()));
                let number = placeholder_number(&placeholder).expect("a placeholder has a number");
                self.numbers.entry(spelling.to_lowercase()).or_insert(number);
                self.names.insert(spelling.to_string(), placeholder.clone());
                placeholder
            }
        };
        if self.used.insert(spelling.to_string()) {
            self.mappings.push(NameMapping { original: spelling.to_string(), anonymized: placeholder.clone() });
        }
        placeholder
    }

    fn next_number(&mut self) -> usize {
        let number = (1..).find(|n| !self.taken.contains(n)).expect("there is always a free number");
        self.taken.insert(number);
        number
    }

    /// The replacements made, and names that still contain a word because it is not
    /// set apart in them, such as `acmepay`. Replacing it there could also break
    /// library names: `meta` is part of `metadata`.
    pub fn finish(self) -> (Vec<NameMapping>, Vec<String>) {
        (self.mappings, self.leftover)
    }
}

#[derive(Clone, Copy, PartialEq)]
pub(crate) enum Style {
    Lower,
    Capital,
    Upper,
}

impl Style {
    fn of(spelling: &str) -> Self {
        let letters = || spelling.chars().filter(|c| c.is_alphabetic());
        if !letters().next().is_some_and(char::is_uppercase) {
            Self::Lower
        } else if letters().count() > 1 && letters().all(char::is_uppercase) {
            Self::Upper
        } else {
            Self::Capital
        }
    }

    fn apply(self, number: usize) -> String {
        let prefix = match self {
            Self::Lower => "org",
            Self::Capital => "Org",
            Self::Upper => "ORG",
        };
        format!("{prefix}{number}")
    }
}

fn placeholder_number(text: &str) -> Option<usize> {
    let found = PLACEHOLDER.captures(text)?;
    (found[0].len() == text.len()).then(|| found[2].parse().ok()).flatten()
}

/// Whether the word is a part of its own: `acme` in `acme_pay`, `refundAcmeOrder` and
/// `ACMEOrder`, but not in `acmepay`.
fn stands_alone(text: &str, start: usize, end: usize) -> bool {
    let word = &text[start..end];
    let mut after = text[end..].chars();
    let (previous, next, following) = (text[..start].chars().next_back(), after.next(), after.next());

    let starts = previous.is_none_or(|p| {
        let capitalized = word.starts_with(char::is_uppercase);
        !p.is_alphabetic() || (capitalized && (p.is_lowercase() || word.chars().nth(1).is_some_and(char::is_lowercase)))
    });
    let ends = next.is_none_or(|n| {
        let new_word = n.is_uppercase() && (!word.ends_with(char::is_uppercase) || following.is_some_and(char::is_lowercase));
        !n.is_alphanumeric() || new_word || word.ends_with(|c: char| c.is_ascii_digit())
    });
    starts && ends
}

fn surrounding_name(text: &str, start: usize, end: usize) -> &str {
    let is_name = |c: char| c.is_alphanumeric() || c == '_';
    let from = text[..start].rfind(|c| !is_name(c)).map_or(0, |i| i + text[i..].chars().next().map_or(1, char::len_utf8));
    let to = text[end..].find(|c| !is_name(c)).map_or(text.len(), |i| end + i);
    &text[from..to]
}

#[cfg(test)]
mod tests {
    use super::*;

    fn mask(words: &[&str], text: &str) -> (String, Vec<String>) {
        let words: Vec<String> = words.iter().map(|w| w.to_string()).collect();
        let mut masker = WordMasker::new(&words, &[], text);
        let masked = masker.mask(text);
        (masked, masker.finish().1)
    }

    #[test]
    fn words_are_replaced_inside_names_in_every_spelling() {
        for (input, expected) in [
            ("refundAcmeOrder(acme_id, ACME_LIMIT)", "refundOrg1Order(org1_id, ORG1_LIMIT)"),
            ("AcmeClient.acme.ACMEOrder", "Org1Client.org1.ORG1Order"),
            ("https://api.acme.com/v1", "https://api.org1.com/v1"),
            ("XMLAcme", "XMLOrg1"),
        ] {
            assert_eq!(mask(&["acme"], input).0, expected, "input: {input}");
        }
    }

    #[test]
    fn words_inside_other_words_are_reported_instead() {
        assert_eq!(mask(&["meta"], "metadata + metaKey"), ("metadata + org1Key".into(), vec!["metadata".into()]));
        assert_eq!(mask(&["acme"], "x = acmepay_url"), ("x = acmepay_url".into(), vec!["acmepay_url".into()]));
    }

    #[test]
    fn digits_and_existing_placeholders_do_not_mix() {
        assert_eq!(mask(&["acme"], "acme2 + acme").0, "org1 + org2");
        assert_eq!(mask(&["acme"], "org1 + acme").0, "org1 + org2");
    }

    #[test]
    fn earlier_replacements_are_used_again() {
        let known = [NameMapping { original: "Acme".into(), anonymized: "Org4".into() }];
        let mut masker = WordMasker::new(&["acme".into(), "falcon".into()], &known, "");
        assert_eq!(masker.mask("falcon Acme ACME"), "org1 Org4 ORG4");
        assert_eq!(masker.finish().0.len(), 3);
    }
}
