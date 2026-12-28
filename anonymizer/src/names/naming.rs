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

    /// The category a replacement was made for: `Func_3` stands for a function.
    fn of(replacement: &str) -> Option<Self> {
        const ALL: [Category; 9] = [
            Category::Function, Category::Type, Category::Variable, Category::Parameter, Category::Field,
            Category::Variant, Category::Package, Category::Path, Category::Text,
        ];
        let (prefix, _) = replacement.trim_start_matches('_').rsplit_once('_')?;
        if prefix == "CONST" {
            return Some(Category::Variable);
        }
        ALL.into_iter().find(|c| c.prefix() == prefix.to_lowercase())
    }
}

/// One renamed identifier. Handing this back to whoever submitted the code lets
/// them translate a reviewer's answer to their own names.
#[derive(Debug, Clone, PartialEq, serde::Serialize, serde::Deserialize)]
pub struct NameMapping {
    pub original: String,
    pub anonymized: String,
}

pub struct Namer {
    /// Original -> replacement and category.
    names: HashMap<String, (String, Category)>,
    /// Replacements by their spelling-independent form, to link `RiskScore` and `risk_score`.
    by_letters: HashMap<String, String>,
    /// The names used so far, in order of appearance.
    order: Vec<String>,
    used: HashSet<String>,
    counters: HashMap<&'static str, usize>,
    /// Words in the source and replacements handed out; new names avoid both.
    taken: HashSet<String>,
}

impl Namer {
    /// `known` are names from earlier files, which keep their replacements.
    pub fn new(source: &str, known: &[NameMapping]) -> Self {
        let mut namer = Self {
            names: HashMap::new(),
            by_letters: HashMap::new(),
            order: Vec::new(),
            used: HashSet::new(),
            counters: HashMap::new(),
            taken: source.split(|c: char| !is_name_char(c)).map(str::to_string).collect(),
        };
        for NameMapping { original, anonymized } in known {
            // Replacements for parts of names (`Org1`) belong to the word masker.
            let Some(category) = Category::of(anonymized) else { continue };
            namer.taken.insert(anonymized.clone());
            namer.names.insert(original.clone(), (anonymized.clone(), category));
            namer.by_letters.entry(letters(original)).or_insert_with(|| original.clone());
        }
        namer
    }

    pub fn get(&self, original: &str) -> Option<&str> {
        self.names.get(original).map(|(replacement, _)| replacement.as_str())
    }

    /// The replacement for a name, created on first use.
    pub fn rename(&mut self, original: &str, category: Category) -> String {
        if let Some(replacement) = self.reuse(original) {
            return replacement;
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
        if let Some(replacement) = self.reuse(word) {
            return Some(replacement);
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
        self.mark_used(original);
        replacement
    }

    fn reuse(&mut self, original: &str) -> Option<String> {
        let replacement = self.get(original)?.to_string();
        self.mark_used(original);
        Some(replacement)
    }

    fn mark_used(&mut self, original: &str) {
        if self.used.insert(original.to_string()) {
            self.order.push(original.to_string());
        }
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
        let mut namer = Namer::new("", &[]);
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
        let mut namer = Namer::new("", &[]);
        namer.rename("RiskScore", Category::Field);
        assert_eq!(namer.rename_variant("risk_score").as_deref(), Some("field_1"));
        assert_eq!(namer.rename_variant("riskScore").as_deref(), Some("field_2"));
        assert_eq!(namer.rename_variant("unrelated"), None);
    }

    #[test]
    fn existing_names_are_not_reused() {
        let mut namer = Namer::new("var_1 = total + var_2", &[]);
        assert_eq!(namer.rename("total", Category::Variable), "var_3");
    }
    #[test]
    fn names_from_earlier_files_keep_their_replacements() {
        let mut first = Namer::new("", &[]);
        first.rename("refundOrder", Category::Function);
        first.rename("ACME_LIMIT", Category::Variable);
        let mut second = Namer::new("", &first.mappings());
        assert_eq!(second.rename("chargeOrder", Category::Function), "func_2");
        assert_eq!(second.rename("refundOrder", Category::Function), "func_1");
        assert_eq!(second.rename_variant("RefundOrder").as_deref(), Some("Func_1"));
        // Only what this file uses is reported.
        assert!(!second.mappings().iter().any(|m| m.original == "ACME_LIMIT"));
    }
}
