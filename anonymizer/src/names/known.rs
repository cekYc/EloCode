//! Names that may stay readable because they do not belong to the user: language
//! builtins, standard and popular libraries, and words too generic to reveal anything.
//!
//! The lists live in `known/*.txt`. A name that is missing there is treated as the
//! user's own and gets masked, so a gap costs readability, never privacy.

use crate::language::Language;
use std::collections::HashSet;
use std::sync::LazyLock;

struct Known {
    /// Import roots. A module is known when it equals one or lies below it.
    modules: HashSet<&'static str>,
    names: HashSet<&'static str>,
    prefixes: Vec<&'static str>,
}

static GENERIC: LazyLock<HashSet<&str>> =
    LazyLock::new(|| include_str!("known/generic.txt").split_whitespace().collect());
static GO: LazyLock<Known> = LazyLock::new(|| read(include_str!("known/go.txt")));
static RUST: LazyLock<Known> = LazyLock::new(|| read(include_str!("known/rust.txt")));
static PYTHON: LazyLock<Known> = LazyLock::new(|| read(include_str!("known/python.txt")));
static JAVASCRIPT: LazyLock<Known> = LazyLock::new(|| read(include_str!("known/javascript.txt")));
static JAVA: LazyLock<Known> = LazyLock::new(|| read(include_str!("known/java.txt")));
static CPP: LazyLock<Known> = LazyLock::new(|| read(include_str!("known/cpp.txt")));

fn known(lang: Language) -> &'static Known {
    match lang {
        Language::Go => &GO,
        Language::Rust => &RUST,
        Language::Python => &PYTHON,
        Language::JavaScript | Language::TypeScript => &JAVASCRIPT,
        Language::Java => &JAVA,
        Language::C | Language::Cpp => &CPP,
    }
}

fn read(list: &'static str) -> Known {
    let mut known = Known { modules: HashSet::new(), names: HashSet::new(), prefixes: Vec::new() };
    let mut section = "";
    for line in list.lines() {
        match line.trim() {
            heading @ ("modules:" | "names:" | "prefixes:") => section = heading,
            words if section == "modules:" => known.modules.extend(words.split_whitespace()),
            words if section == "names:" => known.names.extend(words.split_whitespace()),
            words => known.prefixes.extend(words.split_whitespace()),
        }
    }
    known
}

/// A single programming word such as `result` or `client`, in any case.
pub fn is_generic(name: &str) -> bool {
    name.chars().nth(1).is_none() || GENERIC.contains(name.to_lowercase().as_str())
}

/// Part of the language or of a well-known library.
pub fn is_library_name(lang: Language, name: &str) -> bool {
    let known = known(lang);
    known.names.contains(name) || is_reserved(lang, name) || known.prefixes.iter().any(|p| has_prefix(name, p))
}

/// Names the language sets apart: `__init__` in Python, `__GNUC__` and `_WIN32` in C.
fn is_reserved(lang: Language, name: &str) -> bool {
    match lang {
        Language::Python => name.len() > 4 && name.starts_with("__") && name.ends_with("__"),
        Language::C | Language::Cpp => {
            name.starts_with("__") || (name.starts_with('_') && name[1..].starts_with(|c: char| c.is_ascii_uppercase()))
        }
        _ => false,
    }
}

/// `gl` covers `glBegin` but not `global`; `curl_` covers everything after it.
fn has_prefix(name: &str, prefix: &str) -> bool {
    name.strip_prefix(prefix).is_some_and(|rest| {
        prefix.ends_with('_') || rest.starts_with(|c: char| c.is_uppercase() || c == '_')
    })
}

/// Whether an import path belongs to a well-known library. `separator` is what the
/// language puts between the parts: `/`, `.` or `::`.
pub fn is_library_module(lang: Language, path: &str, separator: char) -> bool {
    let modules = &known(lang).modules;
    modules.contains(path)
        || path
            .char_indices()
            .any(|(i, c)| c == separator && modules.contains(&path[..i]))
}
