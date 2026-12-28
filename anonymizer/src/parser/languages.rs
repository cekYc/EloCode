use regex::Regex;
use lazy_static::lazy_static;
use crate::rules::naming::NameCategory;

/// Supported programming languages
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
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
    pub const ALL: [Self; 8] = [
        Self::Rust, Self::Go, Self::Python, Self::JavaScript,
        Self::TypeScript, Self::C, Self::Cpp, Self::Java,
    ];

    pub fn from_name(s: &str) -> Option<Self> {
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

    pub fn name(self) -> &'static str {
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
}

/// Extract declared identifiers using regex patterns (language-aware).
pub fn extract_identifiers(source: &str, lang: SupportedLanguage) -> Vec<IdentifierInfo> {
    let groups: [(&[(&str, Regex)], NameCategory); 5] = [
        (&FUNC_PATTERNS, NameCategory::Function),
        (&TYPE_PATTERNS, NameCategory::Type),
        (&VAR_PATTERNS, NameCategory::Variable),
        (&DECORATOR_PATTERNS, NameCategory::Function),
        (&IMPORT_PATTERNS, NameCategory::Package),
    ];

    let mut identifiers = Vec::new();
    for (patterns, category) in groups {
        for (pattern_lang, pattern) in patterns {
            if !matches_language(pattern_lang, lang.name()) {
                continue;
            }
            for name in pattern.captures_iter(source).filter_map(|c| c.get(1)) {
                identifiers.push(IdentifierInfo {
                    name: name.as_str().to_string(),
                    category,
                    line: source[..name.start()].matches('\n').count() + 1,
                });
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

/// Strip comments, returning the new source and how many were removed.
///
/// String literals are skipped, so `"https://..."` is not mistaken for a comment,
/// and line breaks inside comments are kept so line numbers stay the same.
pub fn strip_comments(source: &str, lang: SupportedLanguage) -> (String, usize) {
    let mut result = String::with_capacity(source.len());
    let mut count = 0;
    let mut rest = source;

    while let Some(c) = rest.chars().next() {
        let comment_len = if lang == SupportedLanguage::Python {
            python_comment_len(rest, &result)
        } else {
            c_style_comment_len(rest)
        };
        if let Some(len) = comment_len {
            count += 1;
            result.extend(rest[..len].chars().filter(|&c| c == '\n'));
            rest = &rest[len..];
            continue;
        }

        let len = string_literal_len(rest, lang).unwrap_or(c.len_utf8());
        result.push_str(&rest[..len]);
        rest = &rest[len..];
    }

    (result, count)
}

const TRIPLE_QUOTES: [&str; 2] = ["\"\"\"", "'''"];

fn c_style_comment_len(rest: &str) -> Option<usize> {
    if rest.starts_with("//") {
        Some(rest.find('\n').unwrap_or(rest.len()))
    } else if rest.starts_with("/*") {
        Some(rest[2..].find("*/").map_or(rest.len(), |end| end + 4))
    } else {
        None
    }
}

/// `#` comments, plus docstrings: triple-quoted strings that start their own line.
fn python_comment_len(rest: &str, before: &str) -> Option<usize> {
    if rest.starts_with('#') {
        return Some(rest.find('\n').unwrap_or(rest.len()));
    }
    let line = before.rsplit('\n').next().unwrap_or("");
    if !line.trim().is_empty() {
        return None; // a value being assigned, not a docstring
    }
    triple_quoted_len(rest)
}

fn triple_quoted_len(rest: &str) -> Option<usize> {
    let quote = TRIPLE_QUOTES.into_iter().find(|q| rest.starts_with(q))?;
    Some(rest[3..].find(quote).map_or(rest.len(), |end| end + 6))
}

/// Length of the string literal at the start of `rest`, if there is one.
fn string_literal_len(rest: &str, lang: SupportedLanguage) -> Option<usize> {
    let quote = rest.chars().next().filter(|c| matches!(c, '"' | '\'' | '`'))?;
    if lang == SupportedLanguage::Python {
        if let Some(len) = triple_quoted_len(rest) {
            return Some(len);
        }
    }

    let mut escaped = false;
    for (i, c) in rest.char_indices().skip(1) {
        match c {
            _ if escaped => escaped = false,
            '\\' => escaped = true,
            // An unclosed quote is not a string: a Rust lifetime, an apostrophe.
            '\n' if quote != '`' => return None,
            _ if c == quote => return Some(i + c.len_utf8()),
            _ => {}
        }
    }
    None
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
    fn strips_comments_but_keeps_line_numbers() {
        let code = "// secret comment\nfn main() {\n    let x = 42; // inline secret\n    /* multi\n       line */\n}\n";
        let (stripped, count) = strip_comments(code, SupportedLanguage::Rust);
        assert_eq!(count, 3);
        assert_eq!(stripped, "\nfn main() {\n    let x = 42; \n    \n\n}\n");
        assert_eq!(stripped.lines().count(), code.lines().count());
    }

    #[test]
    fn comment_markers_inside_strings_are_kept() {
        for (code, lang) in [
            (r#"u := "https://acme.dev/x""#, SupportedLanguage::Go),
            (r#"let c = '"'; let u = "a//b";"#, SupportedLanguage::Rust),
            ("fn f<'a>(x: &'a str) {}", SupportedLanguage::Rust),
            ("color = '#ff0000'", SupportedLanguage::Python),
            (r##"sql = """select 1 # not a comment""""##, SupportedLanguage::Python),
        ] {
            assert_eq!(strip_comments(code, lang), (code.to_string(), 0), "{code}");
        }
    }

    #[test]
    fn strips_python_comments_and_docstrings() {
        let code = "def f():\n    \"\"\"internal\n    notes\"\"\"\n    return 1  # why\n";
        let (stripped, count) = strip_comments(code, SupportedLanguage::Python);
        assert_eq!(count, 2);
        assert_eq!(stripped, "def f():\n    \n\n    return 1  \n");
    }
}
