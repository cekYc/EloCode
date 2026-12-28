pub mod parser;
pub mod rules;

use parser::languages::{analyze, extract_identifiers, strip_comments, AstSummary, SupportedLanguage};
use rules::naming::{NameAnonymizer, NameMapping};
use rules::secrets::{detect_secrets, redact_secrets};
use serde::{Deserialize, Serialize};
use std::collections::BTreeSet;

/// How code structure is read. Built with `--features tree-sitter` a real parser
/// is used; the default build matches declarations with regular expressions.
pub const ENGINE: &str = if cfg!(feature = "tree-sitter") { "tree-sitter" } else { "regex" };

/// Complete anonymization result.
#[derive(Debug, Serialize)]
pub struct AnonymizeResult {
    pub anonymized_code: String,
    pub language: String,
    pub secrets_redacted: usize,
    pub secret_categories: Vec<String>,
    pub identifiers_anonymized: usize,
    /// Whether the language is supported, so its structure could be analysed.
    pub ast_parsed: bool,
    pub ast_summary: Option<AstSummary>,
    /// Only filled when `include_mappings` is set: it undoes the renaming, so it
    /// must never be shown to anyone but the person who submitted the code.
    #[serde(skip_serializing_if = "Vec::is_empty")]
    pub name_mappings: Vec<NameMapping>,
}

/// Configuration for the anonymization pipeline.
#[derive(Debug, Deserialize)]
#[serde(default)]
pub struct AnonymizeConfig {
    pub anonymize_names: bool,
    pub redact_secrets: bool,
    pub strip_comments: bool,
    pub include_mappings: bool,
}

impl Default for AnonymizeConfig {
    fn default() -> Self {
        Self {
            anonymize_names: true,
            redact_secrets: true,
            strip_comments: false,
            include_mappings: false,
        }
    }
}

/// Strip comments, redact secrets, then rename identifiers. Secrets go first so
/// that renaming cannot hide the names the secret rules rely on.
pub fn anonymize(source: &str, language: &str, config: &AnonymizeConfig) -> AnonymizeResult {
    let lang = SupportedLanguage::from_name(language);
    let mut result = AnonymizeResult {
        anonymized_code: source.to_string(),
        language: lang.map_or(language, |l| l.name()).to_string(),
        secrets_redacted: 0,
        secret_categories: Vec::new(),
        identifiers_anonymized: 0,
        ast_parsed: lang.is_some(),
        ast_summary: None,
        name_mappings: Vec::new(),
    };

    let mut comments_stripped = 0;
    if let (true, Some(lang)) = (config.strip_comments, lang) {
        (result.anonymized_code, comments_stripped) = strip_comments(source, lang);
    }

    if config.redact_secrets {
        let secrets = detect_secrets(&result.anonymized_code);
        result.anonymized_code = redact_secrets(&result.anonymized_code, &secrets);
        result.secrets_redacted = secrets.len();
        let categories: BTreeSet<&str> = secrets.iter().map(|s| s.category.as_str()).collect();
        result.secret_categories = categories.into_iter().map(String::from).collect();
    }

    let Some(lang) = lang else { return result };
    let (summary, identifiers) = read_structure(&result.anonymized_code, lang);
    result.ast_summary = Some(AstSummary { comments_stripped, ..summary });

    if config.anonymize_names {
        let mut names = NameAnonymizer::new(lang.name(), &result.anonymized_code);
        for ident in &identifiers {
            names.anonymize(&ident.name, ident.category);
        }
        result.anonymized_code = names.apply_to_source(&result.anonymized_code);
        result.identifiers_anonymized = names.renamed_count();
        if config.include_mappings {
            result.name_mappings = names.mappings();
        }
    }

    result
}

fn read_structure(code: &str, lang: SupportedLanguage) -> (AstSummary, Vec<parser::languages::IdentifierInfo>) {
    #[cfg(feature = "tree-sitter")]
    if let Some(tree) = parser::tree_sitter::parse(code, lang) {
        return (
            parser::tree_sitter::analyze_tree(&tree),
            parser::tree_sitter::extract_identifiers(&tree, code),
        );
    }

    (analyze(code, lang), extract_identifiers(code, lang))
}

pub fn is_language_supported(language: &str) -> bool {
    SupportedLanguage::from_name(language).is_some()
}

pub fn supported_languages() -> Vec<&'static str> {
    SupportedLanguage::ALL.iter().map(|l| l.name()).collect()
}
