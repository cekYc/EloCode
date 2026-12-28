pub mod comments;
pub mod language;
pub mod names;
pub mod restore;
pub mod rules;
pub mod words;

pub use language::TooComplex;

use language::Language;
use names::{Choices, NameMapping, Summary};
use rules::secrets::{detect_secrets, redact_secrets};
use serde::{Deserialize, Serialize};
use std::collections::BTreeSet;
use words::WordMasker;

/// Complete anonymization result.
#[derive(Debug, Serialize)]
pub struct AnonymizeResult {
    pub anonymized_code: String,
    /// The accompanying texts from the request, masked the same way.
    pub texts: Vec<String>,
    pub language: String,
    pub secrets_redacted: usize,
    pub secret_categories: Vec<String>,
    pub identifiers_anonymized: usize,
    /// Names that may belong to the user but were left readable, because the code
    /// does not show whether they come from a library.
    pub visible_names: Vec<String>,
    /// Whether the language is supported, so its structure could be analysed.
    pub ast_parsed: bool,
    pub ast_summary: Option<Summary>,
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
    /// Names or import paths that should stay readable.
    pub keep_names: Vec<String>,
    /// Names, or other text in strings and comments, to hide in any case.
    pub hide_names: Vec<String>,
    /// Words to replace inside names, texts and paths as well, such as a company:
    /// `acme` turns `refundAcmeOrder` into `refundOrg1Order`.
    pub hide_words: Vec<String>,
    /// Replacements from earlier files of the same project, which are used again.
    pub known_names: Vec<NameMapping>,
    /// Texts shown next to the code, such as a title and a description.
    pub texts: Vec<String>,
}

impl Default for AnonymizeConfig {
    fn default() -> Self {
        Self {
            anonymize_names: true,
            redact_secrets: true,
            strip_comments: false,
            include_mappings: false,
            keep_names: Vec::new(),
            hide_names: Vec::new(),
            hide_words: Vec::new(),
            known_names: Vec::new(),
            texts: Vec::new(),
        }
    }
}

/// Strip comments, redact secrets, mask names, then hide words in what is left.
/// Secrets go first so that renaming cannot hide the names the secret rules rely on.
pub fn anonymize(source: &str, language: &str, config: &AnonymizeConfig) -> Result<AnonymizeResult, TooComplex> {
    let lang = Language::from_name(language);
    let mut code = source.to_string();
    let mut texts = config.texts.clone();

    let mut comments_stripped = 0;
    if let (true, Some(lang)) = (config.strip_comments, lang) {
        (code, comments_stripped) = comments::strip_comments(source, lang)?;
    }

    let mut secrets_redacted = 0;
    let mut categories = BTreeSet::new();
    if config.redact_secrets {
        for text in std::iter::once(&mut code).chain(&mut texts) {
            let secrets = detect_secrets(text);
            *text = redact_secrets(text, &secrets);
            secrets_redacted += secrets.len();
            categories.extend(secrets.iter().map(|s| s.category.as_str()));
        }
    }

    let choices = Choices { keep: config.keep_names.clone(), hide: config.hide_names.clone() };
    let mut mappings = Vec::new();
    let mut visible_names = Vec::new();
    let mut summary = None;
    match lang {
        Some(lang) if config.anonymize_names => {
            let masked = names::mask_names(&code, lang, &choices, &config.known_names, &texts)?;
            (code, texts, mappings, visible_names) = (masked.code, masked.texts, masked.mappings, masked.visible);
            summary = Some(masked.summary);
        }
        Some(lang) => summary = Some(names::summarize(&code, lang)?),
        None if config.anonymize_names => {
            // Texts follow the code, so that both use the same replacements.
            let mut known = config.known_names.clone();
            for text in std::iter::once(&mut code).chain(&mut texts) {
                let (masked, used) = names::mask_plain_text(text, &choices, &known);
                *text = masked;
                for name in used {
                    if !mappings.contains(&name) {
                        known.push(name.clone());
                        mappings.push(name);
                    }
                }
            }
        }
        None => {}
    }

    if !config.hide_words.is_empty() {
        let mut masker = WordMasker::new(&config.hide_words, &config.known_names, source);
        for text in std::iter::once(&mut code).chain(&mut texts) {
            *text = masker.mask(text);
        }
        visible_names.retain(|name| masker.mask(name) == *name);
        let (replaced, leftover) = masker.finish();
        mappings.extend(replaced);
        for name in leftover {
            if !visible_names.contains(&name) {
                visible_names.push(name);
            }
        }
    }

    Ok(AnonymizeResult {
        anonymized_code: code,
        texts,
        language: lang.map_or(language.to_string(), |l| l.name().to_string()),
        secrets_redacted,
        secret_categories: categories.into_iter().map(String::from).collect(),
        identifiers_anonymized: mappings.len(),
        visible_names,
        ast_parsed: lang.is_some(),
        ast_summary: summary.map(|s| Summary { comments_stripped, ..s }),
        name_mappings: if config.include_mappings { mappings } else { Vec::new() },
    })
}

pub fn is_language_supported(language: &str) -> bool {
    Language::from_name(language).is_some()
}

pub fn supported_languages() -> Vec<&'static str> {
    Language::ALL.iter().map(|l| l.name()).collect()
}
