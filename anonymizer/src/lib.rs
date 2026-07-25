pub mod rules;
pub mod parser;

use rules::secrets::{detect_secrets, redact_secrets};
use rules::naming::NameAnonymizer;
use parser::languages::{SupportedLanguage, analyze, anonymize_identifiers, strip_comments, AstSummary};
use serde::{Deserialize, Serialize};

/// Complete anonymization result
#[derive(Debug, Serialize)]
pub struct AnonymizeResult {
    pub anonymized_code: String,
    #[serde(skip)]
    pub original_code: String,
    pub language: String,
    pub secrets_redacted: usize,
    pub secret_categories: Vec<String>,
    pub identifiers_anonymized: usize,
    pub ast_summary: Option<AstSummary>,
    #[serde(skip)]
    pub name_mappings: Vec<rules::naming::NameMapping>,
    pub ast_parsed: bool,
}

/// Configuration for the anonymization pipeline
#[derive(Debug, Deserialize)]
pub struct AnonymizeConfig {
    #[serde(default = "default_true")]
    pub anonymize_names: bool,
    #[serde(default = "default_true")]
    pub redact_secrets: bool,
    #[serde(default)]
    pub strip_comments: bool,
}

fn default_true() -> bool { true }

impl Default for AnonymizeConfig {
    fn default() -> Self {
        Self { anonymize_names: true, redact_secrets: true, strip_comments: false }
    }
}

/// Main anonymization pipeline
pub fn anonymize(source: &str, language: &str, config: &AnonymizeConfig) -> AnonymizeResult {
    let lang = SupportedLanguage::from_str(language);
    let mut code = source.to_string();
    let mut secrets_redacted = 0;
    let mut secret_categories = Vec::new();
    let mut identifiers_anonymized = 0;
    let mut ast_info: Option<AstSummary> = None;
    let mut name_mappings = Vec::new();

    // Step 1: Strip comments (optional)
    if config.strip_comments {
        if let Some(l) = lang {
            let (stripped, _count) = strip_comments(&code, l);
            code = stripped;
        }
    }

    // Step 2: Redact secrets via regex
    if config.redact_secrets {
        let secrets = detect_secrets(&code);
        secrets_redacted = secrets.len();
        secret_categories = secrets.iter()
            .map(|s| s.category.to_string())
            .collect::<std::collections::HashSet<_>>()
            .into_iter().collect();
        code = redact_secrets(&code, &secrets);
    }

    // Step 3: Identifier anonymization
    if let Some(supported_lang) = lang {
        #[cfg(feature = "tree-sitter")]
        {
            if let Some(tree) = parser::tree_sitter::parse(&code, supported_lang) {
                let mut summary = parser::tree_sitter::analyze_tree(&tree, &code, supported_lang);
                
                if config.anonymize_names {
                    let mut anonymizer = NameAnonymizer::new(supported_lang.name());
                    let idents = parser::tree_sitter::extract_identifiers(&tree, &code, supported_lang);
                    for ident in &idents {
                        anonymizer.anonymize(&ident.name, ident.category.clone());
                    }
                    identifiers_anonymized = idents.len();
                    summary.comments_stripped = 0;
                    name_mappings = anonymizer.get_mappings();
                    code = anonymizer.apply_to_source(&code);
                }
                
                ast_info = Some(summary);
            }
        }

        if ast_info.is_none() {
            let mut summary = analyze(&code, supported_lang);

            if config.anonymize_names {
                let mut anonymizer = NameAnonymizer::new(supported_lang.name());
                let (anonymized, idents) = anonymize_identifiers(&code, supported_lang, &mut anonymizer);
                identifiers_anonymized = idents.len();
                summary.comments_stripped = 0;
                name_mappings = anonymizer.get_mappings();
                code = anonymized;
            }

            ast_info = Some(summary);
        }
    }

    AnonymizeResult {
        anonymized_code: code,
        original_code: source.to_string(),
        language: lang.map(|l| l.name().to_string()).unwrap_or_else(|| language.to_string()),
        secrets_redacted,
        secret_categories,
        identifiers_anonymized,
        ast_summary: ast_info,
        name_mappings,
        ast_parsed: lang.is_some(),
    }
}

pub fn is_language_supported(language: &str) -> bool {
    SupportedLanguage::from_str(language).is_some()
}

pub fn supported_languages() -> Vec<&'static str> {
    vec!["rust", "go", "python", "javascript", "typescript", "c", "c++", "java"]
}
