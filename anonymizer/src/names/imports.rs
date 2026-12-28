//! Imports bind names and reveal where they come from. Names from known libraries
//! stay readable; paths and names of the user's own modules are masked.

use super::known;
use super::naming::{is_name_char, Category};
use super::origin::Origin;
use super::roles::{is_name, Role, Step};
use super::{Binding, PathEdit, Scan};
use crate::language::Language;
use std::ops::Range;
use tree_sitter::Node;

const MAX_USE_LENGTH: usize = 4000;

impl<'t, 's> Scan<'t, 's> {
    /// Handles the node if it is an import. Returns whether it was one.
    pub(super) fn import(&mut self, node: Node<'t>) -> bool {
        match (self.lang, node.kind()) {
            (Language::Go, "import_spec") => self.go_import(node),
            (Language::Python, "import_statement") => {
                for name in children(node, "name") {
                    self.python_import(name);
                }
            }
            (Language::Python, "import_from_statement") => self.python_from_import(node),
            (Language::Python, "future_import_statement") => {}
            (Language::JavaScript | Language::TypeScript, "import_statement") => self.javascript_import(node),
            (Language::JavaScript | Language::TypeScript, "export_statement") => {
                let Some(source) = node.child_by_field_name("source") else { return false };
                if !self.is_library_module(self.string(source)) {
                    self.module_path(source);
                    self.own_names(node, Category::Variable);
                }
            }
            (Language::Rust, "use_declaration") => {
                if let Some(argument) = node.child_by_field_name("argument") {
                    self.rust_use(argument, None);
                }
            }
            (Language::Rust, "extern_crate_declaration") => {
                if let Some(name) = node.child_by_field_name("name") {
                    self.rust_use(name, None);
                }
            }
            (Language::Java, "import_declaration") => self.java_import(node),
            (Language::Java, "package_declaration") => self.own_names(node, Category::Package),
            (Language::C | Language::Cpp, "preproc_include") => self.include(node),
            _ => return false,
        }
        true
    }

    pub(super) fn is_library_module(&self, path: &str) -> bool {
        let separator = match self.lang {
            Language::Python | Language::Java => '.',
            _ => '/',
        };
        let path = path.strip_prefix("node:").unwrap_or(path);
        let kept = self.choices.keep.iter().any(|k| {
            path.strip_prefix(k.as_str()).is_some_and(|rest| rest.is_empty() || rest.starts_with(separator))
        });
        kept || known::is_library_module(self.lang, path, separator)
    }

    // --- Shared by all languages ---

    fn bind_import(&mut self, name: &'s str, category: Option<Category>, origin: Origin) {
        self.bindings.entry(name).or_insert(Binding { category, origin, imported: true });
    }

    /// An imported name of the user's own module.
    fn own_name(&mut self, node: Node<'t>, category: Category) {
        let name = self.text(node);
        let category = if name.starts_with(char::is_uppercase) { Category::Type } else { category };
        self.bind_import(name, Some(category), Origin::Own);
        self.names.push((node, Role::Declare(category)));
        self.summary.total_identifiers += 1;
    }

    /// All names below a node, in order.
    fn own_names(&mut self, node: Node<'t>, category: Category) {
        let mut cursor = node.walk();
        loop {
            if is_name(cursor.node()) {
                self.own_name(cursor.node(), category);
            }
            if cursor.goto_first_child() {
                continue;
            }
            while !cursor.goto_next_sibling() {
                if !cursor.goto_parent() {
                    return;
                }
            }
        }
    }

    fn library_name(&mut self, node: Node<'t>) {
        self.bind_import(self.text(node), None, Origin::Library);
        self.summary.total_identifiers += 1;
    }

    /// The user picks aliases, so only those that repeat the library's name stay.
    pub(super) fn bind_alias(&mut self, alias: &'s str, module: &str) {
        let letters = |s: &str| s.chars().filter(|c| c.is_alphanumeric()).collect::<String>().to_lowercase();
        let recognisable = alias.len() > 1 && letters(module).contains(&letters(alias));
        let category = if alias.starts_with(char::is_uppercase) { Category::Type } else { Category::Package };
        let category = (!recognisable).then_some(category);
        self.bind_import(alias, category, Origin::Library);
    }

    fn alias(&mut self, node: Node<'t>, module: &str) {
        self.bind_alias(self.text(node), module);
        self.names.push((node, Role::Declare(Category::Package)));
    }

    fn hide_path(&mut self, range: Range<usize>, category: Category) {
        let text = &self.source[range.clone()];
        if !text.is_empty() && (self.choices.hides(text) || !self.is_public(text)) {
            self.paths.push(PathEdit { range, category });
        }
    }

    /// The contents of a string node.
    fn string(&self, node: Node) -> &'s str {
        self.source[node.byte_range()].trim_matches(['"', '\'', '`', '<', '>'])
    }

    fn string_range(&self, node: Node) -> Range<usize> {
        let text = &self.source[node.byte_range()];
        let start = node.start_byte() + (text.len() - text.trim_start_matches(['"', '\'', '`', '<']).len());
        start..start + self.string(node).len()
    }

    // --- Go ---

    fn go_import(&mut self, spec: Node<'t>) {
        let Some(path_node) = spec.child_by_field_name("path") else { return };
        let path = self.string(path_node);
        let range = self.string_range(path_node);
        let alias = spec.child_by_field_name("name").filter(|n| is_name(*n));

        // The package name is the last part, without a version: .../pgx/v5
        let version = |s: &str| s.strip_prefix('v').is_some_and(|n| !n.is_empty() && n.chars().all(|c| c.is_ascii_digit()));
        let base = path.rsplit('/').find(|part| !version(part)).unwrap_or(path);
        let start = base.as_ptr() as usize - path.as_ptr() as usize;

        if self.is_library_module(path) {
            for part in base.split(['-', '.']) {
                self.bind_import(part, None, Origin::Library);
            }
            if let Some(alias) = alias {
                self.alias(alias, path);
            }
        } else {
            for part in base.split(['-', '.']) {
                self.bind_import(part, Some(Category::Package), Origin::Own);
            }
            if let Some(alias) = alias {
                self.own_name(alias, Category::Package);
            }
            if base.chars().all(is_name_char) {
                self.hide_path(range.start..range.start + start.saturating_sub(1), Category::Path);
                self.hide_path(range.start + start..range.start + start + base.len(), Category::Package);
            } else {
                self.hide_path(range, Category::Path);
            }
        }
        self.summary.total_identifiers += 1;
    }

    // --- Python ---

    fn python_import(&mut self, name: Node<'t>) {
        let (module, alias) = split_alias(name);
        let path = self.text(module);
        if !self.is_library_module(path) {
            self.own_names(name, Category::Package);
            return;
        }
        match alias {
            Some(alias) => self.alias(alias, path),
            None => {
                if let Some(first) = module.named_child(0) {
                    self.library_name(first);
                }
            }
        }
    }

    fn python_from_import(&mut self, statement: Node<'t>) {
        let Some(module) = statement.child_by_field_name("module_name") else { return };
        let library = module.kind() == "dotted_name" && self.is_library_module(self.text(module));
        if !library {
            self.own_names(module, Category::Package);
        }
        for name in children(statement, "name") {
            let (imported, alias) = split_alias(name);
            match alias {
                _ if !library => self.own_names(name, Category::Package),
                Some(alias) => {
                    let path = format!("{}.{}", self.text(module), self.text(imported));
                    self.alias(alias, &path);
                }
                None => {
                    if let Some(name) = imported.named_child(0) {
                        self.library_name(name);
                    }
                }
            }
        }
    }

    // --- JavaScript and TypeScript ---

    fn javascript_import(&mut self, statement: Node<'t>) {
        let Some(source) = statement.child_by_field_name("source") else { return };
        let module = self.string(source);
        let library = self.is_library_module(module);
        if !library {
            self.module_path(source);
        }
        let mut cursor = statement.walk();
        let Some(clause) = statement.named_children(&mut cursor).find(|n| n.kind() == "import_clause") else { return };
        let mut cursor = clause.walk();
        for part in clause.named_children(&mut cursor) {
            match part.kind() {
                _ if !library => self.own_names(part, Category::Package),
                "identifier" => self.alias(part, module),
                "namespace_import" => {
                    if let Some(name) = part.named_child(0) {
                        self.alias(name, module);
                    }
                }
                _ => {
                    let mut cursor = part.walk();
                    for specifier in part.named_children(&mut cursor) {
                        let name = specifier.child_by_field_name("name");
                        match (name, specifier.child_by_field_name("alias")) {
                            (Some(name), Some(alias)) => {
                                let path = format!("{module}/{}", self.text(name));
                                self.alias(alias, &path);
                            }
                            (Some(name), None) => self.library_name(name),
                            _ => {}
                        }
                    }
                }
            }
        }
    }

    /// Hides the path of an own module: `'../billing/refund'` keeps only `../`.
    pub(super) fn module_path(&mut self, source: Node<'t>) {
        let path = self.string(source);
        if self.is_library_module(path) {
            return;
        }
        let range = self.string_range(source);
        let visible = path.len() - path.trim_start_matches(['.', '/', '~']).len();
        self.hide_path(range.start + visible..range.end, Category::Path);
    }

    /// The module in `require('x')`, `import('x')` and `jest.mock('x')`.
    pub(super) fn module_argument(&self, call: Node<'t>) -> Option<&'s str> {
        if !matches!(self.lang, Language::JavaScript | Language::TypeScript) {
            return None;
        }
        let function = self.source.get(call.child_by_field_name("function")?.byte_range())?;
        if !matches!(function, "require" | "import" | "require.resolve" | "jest.mock" | "vi.mock") {
            return None;
        }
        let argument = call.child_by_field_name("arguments")?.named_child(0)?;
        (argument.kind() == "string").then(|| self.string(argument))
    }

    /// The library in `const name = require('library')`.
    pub(super) fn required_module(&self, path: &[Step<'t>]) -> Option<&'s str> {
        let declarator = path.iter().rev().nth(1)?.node;
        self.module_argument(declarator.child_by_field_name("value")?)
    }

    // --- Rust ---

    /// Walks a `use` tree. `library` is `None` until the first part has decided it.
    /// Returns what was decided, for the parts that follow.
    fn rust_use(&mut self, node: Node<'t>, library: Option<bool>) -> Option<bool> {
        let part = |name: &str| node.child_by_field_name(name);
        match node.kind() {
            // Nobody nests modules this deep. Recursing would exhaust the stack.
            _ if self.source[node.byte_range()].len() > MAX_USE_LENGTH => {
                self.own_names(node, Category::Package);
                Some(false)
            }
            "crate" | "self" | "super" => library.or(Some(false)),
            "identifier" => {
                let library = library.unwrap_or_else(|| {
                    let name = self.text(node);
                    self.choices.keeps(name) || known::is_library_module(self.lang, name, ':')
                });
                if library {
                    self.library_name(node);
                } else {
                    self.own_name(node, Category::Package);
                }
                Some(library)
            }
            "scoped_identifier" => {
                let library = part("path").map_or(library, |path| self.rust_use(path, library));
                part("name").and_then(|name| self.rust_use(name, library))
            }
            "scoped_use_list" => {
                let library = part("path").map_or(library, |path| self.rust_use(path, library));
                part("list").and_then(|list| self.rust_use(list, library))
            }
            "use_as_clause" => {
                let (Some(path), Some(alias)) = (part("path"), part("alias")) else { return library };
                let library = self.rust_use(path, library);
                if library == Some(true) {
                    self.alias(alias, self.text(path));
                } else if is_name(alias) {
                    self.own_name(alias, Category::Package);
                }
                library
            }
            _ => {
                let mut cursor = node.walk();
                for child in node.named_children(&mut cursor) {
                    self.rust_use(child, library);
                }
                library
            }
        }
    }

    // --- Java ---

    fn java_import(&mut self, node: Node<'t>) {
        let mut cursor = node.walk();
        let Some(path) = node.named_children(&mut cursor).find(|n| n.kind().ends_with("identifier")) else { return };
        if !self.is_library_module(self.text(path)) {
            return self.own_names(path, Category::Package);
        }
        // Bind the class and, for a static import, also its member.
        let mut part = Some(path);
        while let Some(scoped) = part {
            if let Some(name) = scoped.child_by_field_name("name") {
                self.bind_import(self.text(name), None, Origin::Library);
            }
            part = scoped.child_by_field_name("scope");
        }
        self.summary.total_identifiers += 1;
    }

    // --- C and C++ ---

    fn include(&mut self, node: Node<'t>) {
        let Some(path) = node.child_by_field_name("path") else { return };
        let header = self.string(path);
        if !self.is_library_module(header) {
            let range = self.string_range(path);
            let extension = header.rfind('.').map_or(0, |dot| header.len() - dot);
            self.hide_path(range.start..range.end - extension, Category::Path);
        }
    }
}

fn children<'t>(node: Node<'t>, field: &str) -> Vec<Node<'t>> {
    let mut cursor = node.walk();
    node.children_by_field_name(field, &mut cursor).collect()
}

/// `numpy as np` is `(numpy, Some(np))`.
fn split_alias(node: Node<'_>) -> (Node<'_>, Option<Node<'_>>) {
    match (node.child_by_field_name("name"), node.child_by_field_name("alias")) {
        (Some(name), Some(alias)) => (name, Some(alias)),
        _ => (node, None),
    }
}
