use std::path::Path;
use std::time::Duration;
use tree_sitter::{Parser, Tree};

/// Normal files take milliseconds. Only input made to confuse the parser gets here.
const PARSE_TIMEOUT: Duration = Duration::from_secs(2);

/// The code could not be read in reasonable time, so it cannot be masked safely.
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub struct TooComplex;

impl std::fmt::Display for TooComplex {
    fn fmt(&self, f: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
        f.write_str("this code is too complex to mask, try a smaller part of it")
    }
}

impl std::error::Error for TooComplex {}

/// Supported programming languages.
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum Language {
    Rust,
    Go,
    Python,
    JavaScript,
    TypeScript,
    C,
    Cpp,
    Java,
}

impl Language {
    pub const ALL: [Self; 8] = [
        Self::Rust, Self::Go, Self::Python, Self::JavaScript,
        Self::TypeScript, Self::C, Self::Cpp, Self::Java,
    ];

    pub fn from_name(name: &str) -> Option<Self> {
        match name.to_lowercase().as_str() {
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

    pub fn from_path(path: &Path) -> Option<Self> {
        match path.extension()?.to_str()?.to_lowercase().as_str() {
            "rs" => Some(Self::Rust),
            "go" => Some(Self::Go),
            "py" | "pyi" => Some(Self::Python),
            "js" | "jsx" | "mjs" | "cjs" => Some(Self::JavaScript),
            "ts" | "tsx" | "mts" | "cts" => Some(Self::TypeScript),
            "c" => Some(Self::C),
            // Headers may hold either; the C++ grammar reads both.
            "h" | "cc" | "cpp" | "cxx" | "hpp" | "hh" => Some(Self::Cpp),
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

    /// Parse source code. Incomplete snippets are fine: the parser recovers from
    /// errors and still finds the names around them.
    pub fn parse(self, source: &str) -> Result<Tree, TooComplex> {
        let grammars: &[tree_sitter::Language] = &match self {
            Self::Rust => vec![tree_sitter_rust::LANGUAGE.into()],
            Self::Go => vec![tree_sitter_go::LANGUAGE.into()],
            Self::Python => vec![tree_sitter_python::LANGUAGE.into()],
            Self::JavaScript => vec![tree_sitter_javascript::LANGUAGE.into()],
            // JSX and `<Type>value` casts exclude each other; use whichever fits.
            Self::TypeScript => vec![
                tree_sitter_typescript::LANGUAGE_TYPESCRIPT.into(),
                tree_sitter_typescript::LANGUAGE_TSX.into(),
            ],
            Self::C => vec![tree_sitter_c::LANGUAGE.into()],
            Self::Cpp => vec![tree_sitter_cpp::LANGUAGE.into()],
            Self::Java => vec![tree_sitter_java::LANGUAGE.into()],
        };

        let mut best: Option<Tree> = None;
        for grammar in grammars {
            let mut parser = Parser::new();
            parser.set_language(grammar).expect("grammar matches the tree-sitter version");
            #[allow(deprecated)]
            parser.set_timeout_micros(PARSE_TIMEOUT.as_micros() as u64);
            let tree = parser.parse(source, None).ok_or(TooComplex)?;
            let valid = !tree.root_node().has_error();
            if valid || best.is_none() {
                best = Some(tree);
            }
            if valid {
                break;
            }
        }
        best.ok_or(TooComplex)
    }
}
