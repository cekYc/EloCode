use regex::Regex;
use lazy_static::lazy_static;
use crate::rules::naming::{NameAnonymizer, NameCategory};

/// Supported programming languages
#[derive(Debug, Clone, Copy, PartialEq)]
pub enum SupportedLanguage {
    Rust,
    Go,
    Python,
    JavaScript,
    TypeScript,
    C,
    Cpp,
    Java,
}

impl SupportedLanguage {
    pub fn from_str(s: &str) -> Option<Self> {
        match s.to_lowercase().as_str() {
            "rust" | "rs" => Some(Self::Rust),
            "go" | "golang" => Some(Self::Go),
            "python" | "py" => Some(Self::Python),
            "javascript" | "js" => Some(Self::JavaScript),
            "typescript" | "ts" => Some(Self::TypeScript),
            "c" => Some(Self::C),
            "c++" | "cpp" | "cxx" => Some(Self::Cpp),
            "java" => Some(Self::Java),
            _ => None,
        }
    }

    pub fn name(&self) -> &str {
        match self {
            Self::Rust => "rust",
            Self::Go => "go",
            Self::Python => "python",
            Self::JavaScript => "javascript",
            Self::TypeScript => "typescript",
            Self::C => "c",
            Self::Cpp => "c++",
            Self::Java => "java",
        }
    }
}

/// Information about an extracted identifier
#[derive(Debug, Clone)]
pub struct IdentifierInfo {
    pub name: String,
    pub category: NameCategory,
    pub line: usize,
}

#[derive(Debug, Clone, serde::Serialize)]
pub struct AstSummary {
    pub total_identifiers: usize,
    pub functions: usize,
    pub types: usize,
    pub variables: usize,
    pub comments_stripped: usize,
    #[serde(default)]
    pub max_depth: usize,
    #[serde(default)]
    pub cyclomatic_complexity: usize,
}

lazy_static! {
    // Function declarations across languages
    static ref FUNC_PATTERNS: Vec<(&'static str, Regex)> = vec![
        ("go",         Regex::new(r"func\s+(\w+)\s*\(").unwrap()),
        ("go",         Regex::new(r"func\s+\(\w+\s+\*?\w+\)\s+(\w+)\s*\(").unwrap()),
        ("rust",       Regex::new(r"fn\s+(\w+)\s*[<(]").unwrap()),
        ("python",     Regex::new(r"def\s+(\w+)\s*\(").unwrap()),
        ("javascript", Regex::new(r"(?:function|async\s+function)\s+(\w+)\s*\(").unwrap()),
        ("javascript", Regex::new(r"(?:const|let|var)\s+(\w+)\s*=\s*(?:async\s+)?\(").unwrap()),
        ("typescript", Regex::new(r"(?:function|async\s+function)\s+(\w+)\s*[<(]").unwrap()),
        ("c",          Regex::new(r"\b\w+\s+(\w+)\s*\([^)]*\)\s*\{").unwrap()),
        ("c++",        Regex::new(r"\b\w+(?:::\w+)*\s+(\w+)\s*\([^)]*\)\s*\{").unwrap()),
        ("java",       Regex::new(r"(?:public|private|protected|static|\s)+\s+\w+\s+(\w+)\s*\(").unwrap()),
        // Add methods
        ("python",     Regex::new(r"async\s+def\s+(\w+)\s*\(").unwrap()),
        ("javascript", Regex::new(r"(?:get|set)\s+(\w+)\s*\(").unwrap()),
        ("typescript", Regex::new(r"(?:public|private|protected)?\s*(?:get|set)\s+(\w+)\s*\(").unwrap()),
        ("rust",       Regex::new(r"pub\s+(?:async\s+)?fn\s+(\w+)\s*[<(]").unwrap()),
    ];

    // Type/struct/class declarations
    static ref TYPE_PATTERNS: Vec<(&'static str, Regex)> = vec![
        ("go",         Regex::new(r"type\s+(\w+)\s+(?:struct|interface)").unwrap()),
        ("rust",       Regex::new(r"(?:struct|enum|trait|type)\s+(\w+)").unwrap()),
        ("python",     Regex::new(r"class\s+(\w+)").unwrap()),
        ("javascript", Regex::new(r"class\s+(\w+)").unwrap()),
        ("typescript", Regex::new(r"(?:class|interface|type)\s+(\w+)").unwrap()),
        ("c",          Regex::new(r"(?:struct|enum|union|typedef)\s+(\w+)").unwrap()),
        ("c++",        Regex::new(r"(?:struct|class|enum|namespace)\s+(\w+)").unwrap()),
        ("java",       Regex::new(r"(?:class|interface|enum)\s+(\w+)").unwrap()),
    ];

    // Variable/constant declarations
    static ref VAR_PATTERNS: Vec<(&'static str, Regex)> = vec![
        ("go",         Regex::new(r"(?:var|const)\s+(\w+)\s").unwrap()),
        ("go",         Regex::new(r"(\w+)\s*:=").unwrap()),
        ("rust",       Regex::new(r"(?:let\s+(?:mut\s+)?|const\s+|static\s+)(\w+)").unwrap()),
        ("python",     Regex::new(r"(\w+)\s*=\s*[^=]").unwrap()),
        ("javascript", Regex::new(r"(?:const|let|var)\s+(\w+)\s*=").unwrap()),
        ("typescript", Regex::new(r"(?:const|let|var)\s+(\w+)\s*[:=]").unwrap()),
        ("c",          Regex::new(r"\b(?:int|char|float|double|long|short|unsigned|void|size_t)\s+(\w+)\s*[;=]").unwrap()),
        ("c++",        Regex::new(r"\b(?:int|char|float|double|long|short|unsigned|auto|std::\w+)\s+(\w+)\s*[;=({]").unwrap()),
        ("java",       Regex::new(r"\b(?:int|long|double|float|String|boolean|char|byte|var)\s+(\w+)\s*[;=]").unwrap()),
    ];

    // Decorators/attributes
    static ref DECORATOR_PATTERNS: Vec<(&'static str, Regex)> = vec![
        ("python",     Regex::new(r"@(\w+)").unwrap()),
        ("typescript", Regex::new(r"@(\w+)").unwrap()),
        ("java",       Regex::new(r"@(\w+)").unwrap()),
        ("rust",       Regex::new(r"#\[(\w+)[^\]]*\]").unwrap()),
    ];

    // Imports
    static ref IMPORT_PATTERNS: Vec<(&'static str, Regex)> = vec![
        ("python",     Regex::new(r"import\s+(\w+)").unwrap()),
        ("python",     Regex::new(r"from\s+\w+\s+import\s+(\w+)").unwrap()),
        ("javascript", Regex::new(r"import\s+(?:\{\s*)?(\w+)").unwrap()),
        ("typescript", Regex::new(r"import\s+(?:\{\s*)?(\w+)").unwrap()),
        ("go",         Regex::new(r#"import\s+(?:[a-zA-Z0-9_]+\s+)?["']([^"']+)["']"#).unwrap()),
        ("rust",       Regex::new(r"use\s+(?:[^:]+::)*(\w+)").unwrap()),
    ];

    // Comment patterns for stripping
    static ref COMMENT_SINGLE: Regex = Regex::new(r"//[^\n]*").unwrap();
    static ref COMMENT_HASH: Regex = Regex::new(r"#[^\n]*").unwrap();
    static ref COMMENT_MULTI: Regex = Regex::new(r"/\*[\s\S]*?\*/").unwrap();
    static ref COMMENT_PYTHON_DOC: Regex = Regex::new(r#"(?:"""[\s\S]*?"""|'''[\s\S]*?''')"#).unwrap();
}

/// Extract identifiers using regex patterns (language-aware)
pub fn extract_identifiers(source: &str, lang: SupportedLanguage) -> Vec<IdentifierInfo> {
    let mut identifiers = Vec::new();
    let lang_name = lang.name();

    // Extract function names
    for (pattern_lang, pattern) in FUNC_PATTERNS.iter() {
        if matches_language(pattern_lang, lang_name) {
            for cap in pattern.captures_iter(source) {
                if let Some(m) = cap.get(1) {
                    let line = source[..m.start()].matches('\n').count() + 1;
                    identifiers.push(IdentifierInfo {
                        name: m.as_str().to_string(),
                        category: NameCategory::Function,
                        line,
                    });
                }
            }
        }
    }

    // Extract type names
    for (pattern_lang, pattern) in TYPE_PATTERNS.iter() {
        if matches_language(pattern_lang, lang_name) {
            for cap in pattern.captures_iter(source) {
                if let Some(m) = cap.get(1) {
                    let line = source[..m.start()].matches('\n').count() + 1;
                    identifiers.push(IdentifierInfo {
                        name: m.as_str().to_string(),
                        category: NameCategory::Type,
                        line,
                    });
                }
            }
        }
    }

    // Extract variable names
    for (pattern_lang, pattern) in VAR_PATTERNS.iter() {
        if matches_language(pattern_lang, lang_name) {
            for cap in pattern.captures_iter(source) {
                if let Some(m) = cap.get(1) {
                    let line = source[..m.start()].matches('\n').count() + 1;
                    identifiers.push(IdentifierInfo {
                        name: m.as_str().to_string(),
                        category: NameCategory::Variable,
                        line,
                    });
                }
            }
        }
    }

    // Extract decorator names
    for (pattern_lang, pattern) in DECORATOR_PATTERNS.iter() {
        if matches_language(pattern_lang, lang_name) {
            for cap in pattern.captures_iter(source) {
                if let Some(m) = cap.get(1) {
                    let line = source[..m.start()].matches('\n').count() + 1;
                    identifiers.push(IdentifierInfo {
                        name: m.as_str().to_string(),
                        category: NameCategory::Function,
                        line,
                    });
                }
            }
        }
    }

    // Extract import names (treat as variables or types for simplicity)
    for (pattern_lang, pattern) in IMPORT_PATTERNS.iter() {
        if matches_language(pattern_lang, lang_name) {
            for cap in pattern.captures_iter(source) {
                if let Some(m) = cap.get(1) {
                    let line = source[..m.start()].matches('\n').count() + 1;
                    identifiers.push(IdentifierInfo {
                        name: m.as_str().to_string(),
                        category: NameCategory::Package,
                        line,
                    });
                }
            }
        }
    }

    identifiers
}

fn matches_language(pattern_lang: &str, source_lang: &str) -> bool {
    pattern_lang == source_lang
        || (pattern_lang == "c" && source_lang == "c++")
        || (pattern_lang == "javascript" && source_lang == "typescript")
}

/// Strip comments from source code
pub fn strip_comments(source: &str, lang: SupportedLanguage) -> (String, usize) {
    let mut result = source.to_string();
    let mut count = 0;

    // Multi-line comments (all C-family languages)
    for m in COMMENT_MULTI.find_iter(&result.clone()) {
        count += 1;
        let _ = m; // counting
    }
    result = COMMENT_MULTI.replace_all(&result, "").to_string();

    // Python docstrings
    if matches!(lang, SupportedLanguage::Python) {
        for m in COMMENT_PYTHON_DOC.find_iter(&result.clone()) {
            count += 1;
            let _ = m;
        }
        result = COMMENT_PYTHON_DOC.replace_all(&result, "").to_string();
    }

    // Single-line comments
    if matches!(lang, SupportedLanguage::Python) {
        for m in COMMENT_HASH.find_iter(&result.clone()) {
            count += 1;
            let _ = m;
        }
        result = COMMENT_HASH.replace_all(&result, "").to_string();
    } else {
        for m in COMMENT_SINGLE.find_iter(&result.clone()) {
            count += 1;
            let _ = m;
        }
        result = COMMENT_SINGLE.replace_all(&result, "").to_string();
    }

    (result, count)
}

/// Perform regex-based identifier anonymization
pub fn anonymize_identifiers(
    source: &str,
    lang: SupportedLanguage,
    anonymizer: &mut NameAnonymizer,
) -> (String, Vec<IdentifierInfo>) {
    let identifiers = extract_identifiers(source, lang);

    // Register all identifiers
    for ident in &identifiers {
        anonymizer.anonymize(&ident.name, ident.category.clone());
    }

    // Apply name replacements
    let anonymized = anonymizer.apply_to_source(source);
    (anonymized, identifiers)
}

pub fn analyze(source: &str, lang: SupportedLanguage) -> AstSummary {
    let identifiers = extract_identifiers(source, lang);
    let funcs = identifiers.iter().filter(|i| matches!(i.category, NameCategory::Function)).count();
    let types = identifiers.iter().filter(|i| matches!(i.category, NameCategory::Type)).count();
    let vars = identifiers.iter().filter(|i| matches!(i.category, NameCategory::Variable)).count();

    AstSummary {
        total_identifiers: identifiers.len(),
        functions: funcs,
        types,
        variables: vars,
        comments_stripped: 0,
        max_depth: estimate_depth(source),
        cyclomatic_complexity: estimate_complexity(source),
    }
}

pub fn estimate_depth(source: &str) -> usize {
    let mut current_depth = 0;
    let mut max_depth = 0;
    for c in source.chars() {
        if c == '{' {
            current_depth += 1;
            if current_depth > max_depth {
                max_depth = current_depth;
            }
        } else if c == '}' && current_depth > 0 {
            current_depth -= 1;
        }
    }
    max_depth
}

pub fn estimate_complexity(source: &str) -> usize {
    let mut complexity = 0;
    let patterns = ["if ", "else if ", "for ", "while ", "switch ", "match ", "case ", "catch ", "loop "];
    for line in source.lines() {
        let trimmed = line.trim();
        for p in &patterns {
            if trimmed.starts_with(p) || trimmed.contains(&format!(" {} ", p.trim())) {
                complexity += 1;
            }
        }
    }
    // Add 1 for base complexity if source is not empty
    if !source.trim().is_empty() {
        complexity += 1;
    }
    complexity
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn test_extract_go_functions() {
        let code = r#"
func calculateRevenue(orders []Order) float64 {
    total := 0.0
    return total
}

func (s *Service) processPayment(amount float64) error {
    return nil
}
"#;
        let idents = extract_identifiers(code, SupportedLanguage::Go);
        let func_names: Vec<&str> = idents.iter()
            .filter(|i| matches!(i.category, NameCategory::Function))
            .map(|i| i.name.as_str())
            .collect();
        assert!(func_names.contains(&"calculateRevenue"));
        assert!(func_names.contains(&"processPayment"));
    }

    #[test]
    fn test_extract_rust_types() {
        let code = r#"
struct PaymentGateway {
    api_key: String,
}

enum TransactionStatus {
    Pending,
    Completed,
    Failed,
}
"#;
        let idents = extract_identifiers(code, SupportedLanguage::Rust);
        let type_names: Vec<&str> = idents.iter()
            .filter(|i| matches!(i.category, NameCategory::Type))
            .map(|i| i.name.as_str())
            .collect();
        assert!(type_names.contains(&"PaymentGateway"));
        assert!(type_names.contains(&"TransactionStatus"));
    }

    #[test]
    fn test_strip_comments() {
        let code = r#"
// This is a secret comment about our architecture
fn main() {
    let x = 42; // inline secret
    /* multi-line
       secret comment */
}
"#;
        let (stripped, count) = strip_comments(code, SupportedLanguage::Rust);
        assert!(count >= 3);
        assert!(!stripped.contains("secret comment"));
        assert!(stripped.contains("fn main()"));
    }
}
