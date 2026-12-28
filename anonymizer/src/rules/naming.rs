//! Renames identifiers to neutral names (`func_1`, `var_2`) while keeping the
//! structure of the code readable.

use std::collections::{HashMap, HashSet};

pub struct NameAnonymizer {
    /// Original name -> replacement, plus the category it was found as.
    names: HashMap<String, (String, NameCategory)>,
    counters: HashMap<NameCategory, usize>,
    /// Language builtins and well-known library names that must stay readable.
    preserved: HashSet<&'static str>,
    /// Names already used in the source; generated names must not collide with them.
    taken: HashSet<String>,
}

#[derive(Debug, Clone, Copy, Hash, Eq, PartialEq)]
pub enum NameCategory {
    Function,
    Variable,
    Type,
    Package,
}

impl NameCategory {
    fn prefix(self) -> &'static str {
        match self {
            NameCategory::Function => "func",
            NameCategory::Variable => "var",
            NameCategory::Type => "Type",
            NameCategory::Package => "pkg",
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

impl NameAnonymizer {
    pub fn new(language: &str, source: &str) -> Self {
        Self {
            names: HashMap::new(),
            counters: HashMap::new(),
            preserved: preserved_names(language).iter().copied().collect(),
            taken: words(source).filter(|w| w.is_name).map(|w| w.text.to_string()).collect(),
        }
    }

    /// Get or create the replacement for an identifier. Preserved names are
    /// returned unchanged.
    pub fn anonymize(&mut self, name: &str, category: NameCategory) -> String {
        if self.is_preserved(name) {
            return name.to_string();
        }
        if let Some((replacement, _)) = self.names.get(name) {
            return replacement.clone();
        }

        let counter = self.counters.entry(category).or_insert(0);
        let replacement = loop {
            *counter += 1;
            let candidate = format!("{}_{}", category.prefix(), counter);
            if !self.taken.contains(&candidate) {
                break candidate;
            }
        };
        self.names.insert(name.to_string(), (replacement.clone(), category));
        replacement
    }

    fn is_preserved(&self, name: &str) -> bool {
        name.chars().count() <= 1   // i, x, T
            || name.starts_with('_') // unused or dunder
            || is_common_name(name)
            || self.preserved.contains(name)
    }

    /// Number of distinct identifiers that were renamed.
    pub fn renamed_count(&self) -> usize {
        self.names.len()
    }

    /// Apply all renames in one pass over the source, so a replacement can never
    /// be renamed again by a later rule.
    pub fn apply_to_source(&self, source: &str) -> String {
        let mut result = String::with_capacity(source.len());
        for word in words(source) {
            match self.names.get(word.text) {
                Some((replacement, _)) if word.is_name => result.push_str(replacement),
                _ => result.push_str(word.text),
            }
        }

        // Import paths are not single words, so they are matched with their quotes.
        for (original, (replacement, category)) in &self.names {
            if *category == NameCategory::Package && original.contains(['/', '.']) {
                for quote in ['"', '\''] {
                    result = result.replace(
                        &format!("{quote}{original}{quote}"),
                        &format!("{quote}{replacement}{quote}"),
                    );
                }
            }
        }
        result
    }

    /// All renames, ordered by replacement so the output is deterministic.
    pub fn mappings(&self) -> Vec<NameMapping> {
        let mut mappings: Vec<NameMapping> = self
            .names
            .iter()
            .map(|(original, (anonymized, _))| NameMapping {
                original: original.clone(),
                anonymized: anonymized.clone(),
            })
            .collect();
        mappings.sort_by(|a, b| a.anonymized.cmp(&b.anonymized));
        mappings
    }
}

struct Word<'a> {
    text: &'a str,
    /// False for the punctuation and whitespace between names.
    is_name: bool,
}

/// Split source into alternating runs of name characters and everything else.
/// Works on characters, not bytes, so non-ASCII identifiers are handled.
fn words(source: &str) -> impl Iterator<Item = Word<'_>> {
    let mut rest = source;
    std::iter::from_fn(move || {
        let is_name = is_name_char(rest.chars().next()?);
        let end = rest.find(|c| is_name_char(c) != is_name).unwrap_or(rest.len());
        let (text, tail) = rest.split_at(end);
        rest = tail;
        Some(Word { text, is_name })
    })
}

fn is_name_char(c: char) -> bool {
    c.is_alphanumeric() || c == '_'
}

/// Common names that should never be anonymized
fn is_common_name(name: &str) -> bool {
    matches!(
        name,
        // Error/result patterns
        "err" | "error" | "Error" | "ok" | "Ok" | "result" | "Result" |
        // IO patterns
        "stdin" | "stdout" | "stderr" | "io" | "os" |
        // Common types
        "string" | "String" | "int" | "float" | "bool" | "byte" | "bytes" |
        "i8" | "i16" | "i32" | "i64" | "u8" | "u16" | "u32" | "u64" |
        "f32" | "f64" | "usize" | "isize" |
        // Common variables
        "ctx" | "cfg" | "config" | "self" | "Self" | "this" | "super" |
        "args" | "argc" | "argv" | "env" |
        // Lifecycle
        "init" | "main" | "new" | "New" | "close" | "Close" |
        "start" | "stop" | "run" | "Run" |
        // Test patterns
        "test" | "Test" | "assert" | "expect" | "should" |
        // Common methods
        "get" | "set" | "put" | "post" | "delete" |
        "push" | "pop" | "len" | "size" | "count" |
        "read" | "write" | "open" | "flush" |
        "print" | "println" | "printf" | "fmt" | "format" |
        "nil" | "null" | "None" | "Some" | "true" | "false" |
        "log" | "debug" | "info" | "warn" | "panic" |
        // Concurrency
        "mutex" | "Mutex" | "lock" | "Lock" | "unlock" | "Unlock" |
        "chan" | "channel" | "send" | "recv" | "sync" |
        "async" | "await" | "spawn" | "join" |
        // Containers
        "vec" | "Vec" | "map" | "Map" | "HashMap" | "Set" |
        "list" | "List" | "array" | "Array" | "slice" |
        // Memory
        "ptr" | "ref" | "Box" | "Arc" | "Rc" | "unsafe" | "alloc" | "free" | "malloc"
    )
}

/// Language-specific names that should be preserved.
fn preserved_names(language: &str) -> &'static [&'static str] {
    match language {
        "go" => &[
            "fmt", "log", "os", "io", "net", "http", "json", "xml", "sql",
            "context", "sync", "atomic", "time", "math", "strings", "strconv",
            "net/http", "net/url", "encoding/json", "encoding/xml", "database/sql",
            "path/filepath", "sync/atomic", "math/rand", "os/exec", "os/signal",
            "errors", "reflect", "testing", "bufio", "bytes", "crypto",
            "Println", "Printf", "Sprintf", "Fprintf", "Errorf",
            "Marshal", "Unmarshal", "NewReader", "NewWriter",
            "WithCancel", "WithTimeout", "Background", "TODO",
            "WaitGroup", "Mutex", "RWMutex", "Once",
            "Add", "Done", "Wait", "Lock", "Unlock", "RLock", "RUnlock",
            "Goroutine", "Channel",
        ],
        "rust" => &[
            "std", "println", "eprintln", "format", "vec", "String", "str",
            "Option", "Result", "Ok", "Err", "Some", "None",
            "Box", "Rc", "Arc", "Mutex", "RwLock", "Cell", "RefCell",
            "Clone", "Copy", "Debug", "Display", "Default", "Drop",
            "Iterator", "IntoIterator", "From", "Into", "TryFrom", "TryInto",
            "Send", "Sync", "Sized", "Unpin",
            "tokio", "async_trait", "serde", "actix",
            "unwrap", "expect", "map", "filter", "collect", "iter",
        ],
        "python" => &[
            "print", "len", "range", "enumerate", "zip", "map", "filter",
            "list", "dict", "set", "tuple", "str", "int", "float", "bool",
            "True", "False", "None", "self", "cls", "__init__", "__main__",
            "import", "from", "class", "def", "return", "yield", "async", "await",
            "Exception", "ValueError", "TypeError", "KeyError", "IndexError",
            "asyncio", "json", "os", "sys", "logging", "typing",
        ],
        "c" | "c++" | "cpp" => &[
            "printf", "scanf", "malloc", "free", "calloc", "realloc",
            "sizeof", "NULL", "nullptr", "void", "const", "static",
            "struct", "union", "enum", "typedef",
            "std", "cout", "cin", "endl", "cerr", "string", "vector",
            "map", "set", "unique_ptr", "shared_ptr", "make_unique", "make_shared",
            "begin", "end", "size", "push_back", "emplace_back",
            "template", "typename", "namespace", "class", "public", "private", "protected",
        ],
        "javascript" | "typescript" => &[
            "console", "log", "error", "warn", "document", "window",
            "Promise", "async", "await", "setTimeout", "setInterval",
            "Array", "Object", "Map", "Set", "WeakMap", "WeakSet",
            "JSON", "Math", "Date", "RegExp", "Error",
            "require", "module", "exports", "import", "export", "default",
            "fetch", "Response", "Request", "Headers",
            "React", "useState", "useEffect", "useCallback", "useMemo", "useRef",
            "props", "state", "render", "component", "Component",
        ],
        "java" => &[
            "System", "out", "println", "String", "Integer", "Long", "Double",
            "Boolean", "List", "ArrayList", "Map", "HashMap", "Set", "HashSet",
            "Optional", "Stream", "Collectors",
            "Override", "Autowired", "Component", "Service", "Repository",
            "public", "private", "protected", "static", "final", "abstract",
            "throws", "Exception", "RuntimeException", "IOException",
        ],
        _ => &[],
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn names_are_stable_and_numbered_per_category() {
        let mut anon = NameAnonymizer::new("go", "");
        assert_eq!(anon.anonymize("calculateRevenue", NameCategory::Function), "func_1");
        assert_eq!(anon.anonymize("processPayment", NameCategory::Function), "func_2");
        assert_eq!(anon.anonymize("Order", NameCategory::Type), "Type_1");
        assert_eq!(anon.anonymize("calculateRevenue", NameCategory::Function), "func_1");
        assert_eq!(anon.renamed_count(), 3);
    }

    #[test]
    fn well_known_and_short_names_are_kept() {
        let mut anon = NameAnonymizer::new("go", "");
        for name in ["fmt", "Println", "net/http", "i", "x", "_unused"] {
            assert_eq!(anon.anonymize(name, NameCategory::Variable), name);
        }
    }

    #[test]
    fn only_whole_words_are_replaced() {
        let source = "getUserById getUser getUserName";
        let mut anon = NameAnonymizer::new("go", source);
        anon.anonymize("getUser", NameCategory::Function);
        assert_eq!(anon.apply_to_source(source), "getUserById func_1 getUserName");
    }

    #[test]
    fn non_ascii_names_do_not_panic() {
        let source = "şifre xşifre ğşifre şifre";
        let mut anon = NameAnonymizer::new("python", source);
        anon.anonymize("şifre", NameCategory::Variable);
        assert_eq!(anon.apply_to_source(source), "var_1 xşifre ğşifre var_1");
    }

    #[test]
    fn generated_names_never_collide_with_existing_ones() {
        let source = "var_1 = total";
        let mut anon = NameAnonymizer::new("python", source);
        anon.anonymize("total", NameCategory::Variable);
        assert_eq!(anon.apply_to_source(source), "var_1 = var_2");
    }
}
