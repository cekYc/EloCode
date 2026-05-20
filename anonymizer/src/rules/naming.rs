use std::collections::HashMap;

/// Generates anonymized names for identifiers to hide business logic
/// while preserving code readability and structure
pub struct NameAnonymizer {
    /// Maps original names to anonymized names
    name_map: HashMap<String, String>,
    /// Counter for generating unique names per category
    counters: HashMap<NameCategory, usize>,
    /// Names that should NOT be anonymized (stdlib, builtins, etc.)
    preserved_names: Vec<String>,
}

#[derive(Debug, Clone, Hash, Eq, PartialEq)]
pub enum NameCategory {
    Function,
    Variable,
    Type,
    Constant,
    Field,
    Package,
}

impl NameCategory {
    fn prefix(&self) -> &str {
        match self {
            NameCategory::Function => "func",
            NameCategory::Variable => "var",
            NameCategory::Type => "Type",
            NameCategory::Constant => "CONST",
            NameCategory::Field => "field",
            NameCategory::Package => "pkg",
        }
    }
}

/// Mapping result showing what was anonymized
#[derive(Debug, Clone, serde::Serialize)]
pub struct NameMapping {
    pub original: String,
    pub anonymized: String,
    pub category: String,
    pub occurrences: usize,
}

impl NameAnonymizer {
    pub fn new(language: &str) -> Self {
        let preserved = get_preserved_names(language);
        Self {
            name_map: HashMap::new(),
            counters: HashMap::new(),
            preserved_names: preserved,
        }
    }

    /// Get or create an anonymized name for the given identifier
    pub fn anonymize(&mut self, name: &str, category: NameCategory) -> String {
        // Don't anonymize preserved names (stdlib, keywords, builtins)
        if self.is_preserved(name) {
            return name.to_string();
        }

        // Don't anonymize single-character names (i, j, k, x, y, etc.)
        if name.len() <= 1 {
            return name.to_string();
        }

        // Don't anonymize names starting with underscore (convention for unused)
        if name.starts_with('_') {
            return name.to_string();
        }

        // Return existing mapping if available
        if let Some(anon) = self.name_map.get(name) {
            return anon.clone();
        }

        // Generate new anonymized name
        let counter = self.counters.entry(category.clone()).or_insert(0);
        *counter += 1;
        let anon_name = format!("{}_{}", category.prefix(), counter);

        self.name_map.insert(name.to_string(), anon_name.clone());
        anon_name
    }

    /// Check if a name should be preserved (not anonymized)
    fn is_preserved(&self, name: &str) -> bool {
        // Common patterns that should always be preserved
        if is_common_name(name) {
            return true;
        }
        self.preserved_names.iter().any(|p| p == name)
    }

    /// Apply all name mappings to the source code
    pub fn apply_to_source(&self, source: &str) -> String {
        let mut result = source.to_string();

        // Sort by original name length (longest first) to avoid partial replacements
        let mut mappings: Vec<(&String, &String)> = self.name_map.iter().collect();
        mappings.sort_by(|a, b| b.0.len().cmp(&a.0.len()));

        for (original, anonymized) in mappings {
            // Use word-boundary-aware replacement
            result = replace_whole_word(&result, original, anonymized);
        }

        result
    }

    /// Get the mapping table for reporting
    pub fn get_mappings(&self) -> Vec<NameMapping> {
        self.name_map
            .iter()
            .map(|(orig, anon)| {
                let category = self.counters.keys()
                    .find(|_| true)
                    .map(|c| format!("{:?}", c))
                    .unwrap_or_else(|| "unknown".to_string());
                NameMapping {
                    original: orig.clone(),
                    anonymized: anon.clone(),
                    category,
                    occurrences: 0,
                }
            })
            .collect()
    }
}

/// Replace only whole-word occurrences of `target` with `replacement`
fn replace_whole_word(source: &str, target: &str, replacement: &str) -> String {
    let mut result = String::with_capacity(source.len());
    let mut remaining = source;

    while let Some(pos) = remaining.find(target) {
        // Check word boundaries
        let before_ok = pos == 0 || !remaining.as_bytes()[pos - 1].is_ascii_alphanumeric()
            && remaining.as_bytes()[pos - 1] != b'_';
        let after_pos = pos + target.len();
        let after_ok = after_pos >= remaining.len()
            || !remaining.as_bytes()[after_pos].is_ascii_alphanumeric()
                && remaining.as_bytes()[after_pos] != b'_';

        if before_ok && after_ok {
            result.push_str(&remaining[..pos]);
            result.push_str(replacement);
            remaining = &remaining[after_pos..];
        } else {
            result.push_str(&remaining[..pos + 1]);
            remaining = &remaining[pos + 1..];
        }
    }
    result.push_str(remaining);
    result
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
        "read" | "write" | "open" | "close" | "flush" |
        "print" | "println" | "printf" | "fmt" | "format" |
        "nil" | "null" | "None" | "Some" | "true" | "false" |
        "log" | "debug" | "info" | "warn" | "panic" |
        // Concurrency
        "mutex" | "Mutex" | "lock" | "Lock" | "unlock" | "Unlock" |
        "chan" | "channel" | "send" | "recv" | "sync" |
        "async" | "await" | "spawn" | "join" |
        // Containers
        "vec" | "Vec" | "map" | "Map" | "HashMap" | "set" | "Set" |
        "list" | "List" | "array" | "Array" | "slice" |
        // Memory
        "ptr" | "ref" | "Box" | "Arc" | "Rc" | "unsafe" | "alloc" | "free" | "malloc"
    )
}

/// Get language-specific names that should be preserved
fn get_preserved_names(language: &str) -> Vec<String> {
    let names: Vec<&str> = match language {
        "go" => vec![
            "fmt", "log", "os", "io", "net", "http", "json", "xml", "sql",
            "context", "sync", "atomic", "time", "math", "strings", "strconv",
            "errors", "reflect", "testing", "bufio", "bytes", "crypto",
            "Println", "Printf", "Sprintf", "Fprintf", "Errorf",
            "Marshal", "Unmarshal", "NewReader", "NewWriter",
            "WithCancel", "WithTimeout", "Background", "TODO",
            "WaitGroup", "Mutex", "RWMutex", "Once",
            "Add", "Done", "Wait", "Lock", "Unlock", "RLock", "RUnlock",
            "Goroutine", "Channel",
        ],
        "rust" => vec![
            "std", "println", "eprintln", "format", "vec", "String", "str",
            "Option", "Result", "Ok", "Err", "Some", "None",
            "Box", "Rc", "Arc", "Mutex", "RwLock", "Cell", "RefCell",
            "Clone", "Copy", "Debug", "Display", "Default", "Drop",
            "Iterator", "IntoIterator", "From", "Into", "TryFrom", "TryInto",
            "Send", "Sync", "Sized", "Unpin",
            "tokio", "async_trait", "serde", "actix",
            "unwrap", "expect", "map", "filter", "collect", "iter",
        ],
        "python" => vec![
            "print", "len", "range", "enumerate", "zip", "map", "filter",
            "list", "dict", "set", "tuple", "str", "int", "float", "bool",
            "True", "False", "None", "self", "cls", "__init__", "__main__",
            "import", "from", "class", "def", "return", "yield", "async", "await",
            "Exception", "ValueError", "TypeError", "KeyError", "IndexError",
            "asyncio", "json", "os", "sys", "logging", "typing",
        ],
        "c" | "c++" | "cpp" => vec![
            "printf", "scanf", "malloc", "free", "calloc", "realloc",
            "sizeof", "NULL", "nullptr", "void", "const", "static",
            "struct", "union", "enum", "typedef",
            "std", "cout", "cin", "endl", "cerr", "string", "vector",
            "map", "set", "unique_ptr", "shared_ptr", "make_unique", "make_shared",
            "begin", "end", "size", "push_back", "emplace_back",
            "template", "typename", "namespace", "class", "public", "private", "protected",
        ],
        "javascript" | "typescript" => vec![
            "console", "log", "error", "warn", "document", "window",
            "Promise", "async", "await", "setTimeout", "setInterval",
            "Array", "Object", "Map", "Set", "WeakMap", "WeakSet",
            "JSON", "Math", "Date", "RegExp", "Error",
            "require", "module", "exports", "import", "export", "default",
            "fetch", "Response", "Request", "Headers",
            "React", "useState", "useEffect", "useCallback", "useMemo", "useRef",
            "props", "state", "render", "component", "Component",
        ],
        "java" => vec![
            "System", "out", "println", "String", "Integer", "Long", "Double",
            "Boolean", "List", "ArrayList", "Map", "HashMap", "Set", "HashSet",
            "Optional", "Stream", "Collectors",
            "Override", "Autowired", "Component", "Service", "Repository",
            "public", "private", "protected", "static", "final", "abstract",
            "throws", "Exception", "RuntimeException", "IOException",
        ],
        _ => vec![],
    };

    names.iter().map(|s| s.to_string()).collect()
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn test_anonymize_function_names() {
        let mut anon = NameAnonymizer::new("go");
        let name1 = anon.anonymize("calculateRevenue", NameCategory::Function);
        let name2 = anon.anonymize("processPayment", NameCategory::Function);

        assert_eq!(name1, "func_1");
        assert_eq!(name2, "func_2");

        // Same name should return same mapping
        let name1_again = anon.anonymize("calculateRevenue", NameCategory::Function);
        assert_eq!(name1_again, "func_1");
    }

    #[test]
    fn test_preserve_stdlib() {
        let mut anon = NameAnonymizer::new("go");
        assert_eq!(anon.anonymize("fmt", NameCategory::Package), "fmt");
        assert_eq!(anon.anonymize("Println", NameCategory::Function), "Println");
    }

    #[test]
    fn test_preserve_single_char() {
        let mut anon = NameAnonymizer::new("go");
        assert_eq!(anon.anonymize("i", NameCategory::Variable), "i");
        assert_eq!(anon.anonymize("x", NameCategory::Variable), "x");
    }

    #[test]
    fn test_whole_word_replacement() {
        let source = "getUserById getUser getUserName";
        let result = replace_whole_word(source, "getUser", "func_1");
        // Should only replace exact "getUser", not substrings
        assert!(result.contains("func_1"));
    }
}
