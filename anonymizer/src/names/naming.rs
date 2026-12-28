//! Chooses the neutral names (`func_1`, `Type_2`) and remembers which stands for what.

use std::collections::{HashMap, HashSet};

#[derive(Debug, Clone, Copy, Hash, Eq, PartialEq)]
pub enum Category {
    Function,
    Type,
    Variable,
    Parameter,
    Field,
    Variant,
    Package,
    /// The part of an import path in front of the package name.
    Path,
    /// Something the user asked to hide that is not a name in the code.
    Text,
}

impl Category {
    fn prefix(self) -> &'static str {
        match self {
            Category::Function => "func",
            Category::Type => "type",
            Category::Variable => "var",
            Category::Parameter => "arg",
            Category::Field => "field",
            Category::Variant => "variant",
            Category::Package => "pkg",
            Category::Path => "path",
            Category::Text => "hidden",
        }
    }
}

/// One renamed identifier. Handing this back to whoever submitted the code lets
/// them translate a reviewer's answer to their own names.
#[derive(Debug, Clone, PartialEq, serde::Serialize)]
pub struct NameMapping {
    pub original: String,
    pub anonymized: String,
}

pub struct Namer {
    /// Original -> replacement and category.
    names: HashMap<String, (String, Category)>,
    /// Replacements by their spelling-independent form, to link `RiskScore` and `risk_score`.
    by_letters: HashMap<String, String>,
    order: Vec<String>,
    counters: HashMap<&'static str, usize>,
    /// Words in the source and replacements handed out; new names avoid both.
    taken: HashSet<String>,
}

impl Namer {
    pub fn new(source: &str) -> Self {
        Self {
            names: HashMap::new(),
            by_letters: HashMap::new(),
            order: Vec::new(),
            counters: HashMap::new(),
            taken: source.split(|c: char| !is_name_char(c)).map(str::to_string).collect(),
        }
    }

    pub fn get(&self, original: &str) -> Option<&str> {
        self.names.get(original).map(|(replacement, _)| replacement.as_str())
    }

    /// The replacement for a name, created on first use.
    pub fn rename(&mut self, original: &str, category: Category) -> String {
        if let Some(replacement) = self.get(original) {
            return replacement.to_string();
        }
        let style = Style::of(original, category);
        let replacement = loop {
            let counter = self.counters.entry(style.prefix).or_insert(0);
            *counter += 1;
            let candidate = style.apply(*counter);
            if !self.taken.contains(&candidate) {
                break candidate;
            }
        };
        self.remember(original, replacement, category)
    }

    /// For text that spells a renamed name differently, such as the JSON key
    /// `risk_score` of the field `RiskScore`: `field_1` next to `Field_1`.
    pub fn rename_variant(&mut self, word: &str) -> Option<String> {
        if let Some(replacement) = self.get(word) {
            return Some(replacement.to_string());
        }
        let (sibling, category) = self.names.get(self.by_letters.get(&letters(word))?)?.clone();
        let candidate = if word.starts_with(char::is_uppercase) { capitalize(&sibling) } else { sibling.to_lowercase() };
        if self.taken.contains(&candidate) {
            return Some(self.rename(word, category));
        }
        Some(self.remember(word, candidate, category))
    }

    fn remember(&mut self, original: &str, replacement: String, category: Category) -> String {
        self.taken.insert(replacement.clone());
        self.names.insert(original.to_string(), (replacement.clone(), category));
        self.by_letters.entry(letters(original)).or_insert_with(|| original.to_string());
        self.order.push(original.to_string());
        replacement
    }

    pub fn mappings(&self) -> Vec<NameMapping> {
        self.order
            .iter()
            .map(|original| NameMapping { original: original.clone(), anonymized: self.names[original].0.clone() })
            .collect()
    }
}

/// What the shape of a name tells the compiler or the reader: a capital exports a
/// Go name and marks a JSX component, capitals only mark a constant, and leading
/// underscores mark something private.
struct Style {
    underscores: usize,
    prefix: &'static str,
    capital: bool,
}

impl Style {
    fn of(name: &str, category: Category) -> Self {
        let stem = name.trim_start_matches('_');
        let constant = stem.chars().count() > 1
            && !stem.chars().any(char::is_lowercase)
            && stem.starts_with(char::is_uppercase)
            && matches!(category, Category::Variable | Category::Field);
        Self {
            underscores: name.len() - stem.len(),
            prefix: if constant { "CONST" } else { category.prefix() },
            capital: stem.starts_with(char::is_uppercase),
        }
    }

    fn apply(&self, number: usize) -> String {
        let prefix = if self.capital { capitalize(self.prefix) } else { self.prefix.to_string() };
        format!("{}{prefix}_{number}", "_".repeat(self.underscores))
    }
}

fn capitalize(name: &str) -> String {
    let mut chars = name.chars();
    chars.next().map(|first| first.to_uppercase().chain(chars).collect()).unwrap_or_default()
}

/// `RiskScore`, `riskScore` and `risk_score` all become `riskscore`.
fn letters(name: &str) -> String {
    name.chars().filter(|c| c.is_alphanumeric()).flat_map(char::to_lowercase).collect()
}

pub fn is_name_char(c: char) -> bool {
    c.is_alphanumeric() || c == '_'
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn replacements_keep_the_meaning_of_the_spelling() {
        let mut namer = Namer::new("");
        for (original, category, expected) in [
            ("refundOrder", Category::Function, "func_1"),
            ("RefundOrder", Category::Function, "Func_2"),
            ("Order", Category::Type, "Type_1"),
            ("node_t", Category::Type, "type_2"),
            ("ACME_LIMIT", Category::Variable, "CONST_1"),
            ("_secretScore", Category::Field, "_field_1"),
            ("refundOrder", Category::Variable, "func_1"),
        ] {
            assert_eq!(namer.rename(original, category), expected);
        }
        assert_eq!(namer.mappings()[1], NameMapping { original: "RefundOrder".into(), anonymized: "Func_2".into() });
    }

    #[test]
    fn other_spellings_stay_recognisable() {
        let mut namer = Namer::new("");
        namer.rename("RiskScore", Category::Field);
        assert_eq!(namer.rename_variant("risk_score").as_deref(), Some("field_1"));
        assert_eq!(namer.rename_variant("riskScore").as_deref(), Some("field_2"));
        assert_eq!(namer.rename_variant("unrelated"), None);
    }

    #[test]
    fn existing_names_are_not_reused() {
        let mut namer = Namer::new("var_1 = total + var_2");
        assert_eq!(namer.rename("total", Category::Variable), "var_3");
    }
}
