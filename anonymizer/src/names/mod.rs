//! Replaces the names that belong to the user with neutral ones.
//!
//! The syntax tree tells what every name is used for. A name stays readable only
//! when it is known to come from the language or a library; everything declared in
//! the code, and everything that cannot be traced to a library, is the user's. For
//! members of values of unknown type neither can be told (`client.charge` may be a
//! library method or their own), so those stay and are reported as `visible`.

mod imports;
mod known;
mod naming;
mod origin;
mod roles;
mod text;

pub use naming::NameMapping;

use crate::language::{Language, TooComplex};
use naming::{is_name_char, Category, Namer};
use origin::Origin;
use roles::{is_name, role, Role, Step};
use std::cell::{Cell, RefCell};
use std::collections::{HashMap, HashSet};
use std::ops::Range;
use text::{Place, TextMasker};
use tree_sitter::{Node, Tree};

/// Corrections by the user to what is masked.
#[derive(Debug, Default, Clone)]
pub struct Choices {
    /// Names or import paths to leave readable.
    pub keep: Vec<String>,
    /// Names, or any other text in strings and comments, to hide.
    pub hide: Vec<String>,
}

impl Choices {
    fn keeps(&self, name: &str) -> bool {
        self.keep.iter().any(|k| k == name)
    }

    fn hides(&self, name: &str) -> bool {
        self.hide.iter().any(|h| h.to_lowercase() == name.to_lowercase())
    }
}

pub struct Masked {
    pub code: String,
    /// The accompanying texts, with the same names replaced.
    pub texts: Vec<String>,
    pub mappings: Vec<NameMapping>,
    /// Names that could be the user's but were left readable, in order of appearance.
    pub visible: Vec<String>,
    pub summary: Summary,
}

/// The size and shape of the code, used to rate its difficulty.
#[derive(Debug, Default, Clone, serde::Serialize)]
pub struct Summary {
    pub total_identifiers: usize,
    pub functions: usize,
    pub types: usize,
    pub variables: usize,
    pub comments_stripped: usize,
    pub max_depth: usize,
    pub cyclomatic_complexity: usize,
}

pub fn mask_names(
    source: &str,
    lang: Language,
    choices: &Choices,
    known: &[NameMapping],
    texts: &[String],
) -> Result<Masked, TooComplex> {
    let tree = lang.parse(source)?;
    let mut scan = Scan::new(source, lang, choices);
    scan.walk(&tree);

    let mut namer = Namer::new(source, known);
    let mut visible = Vec::new();
    let mut edits = scan.edits(&mut namer, &mut visible);

    let mut masker = TextMasker::new(&mut namer, choices, &mut visible);
    for (range, place) in &scan.texts {
        edits.push((range.clone(), masker.mask(&source[range.clone()], *place)));
    }
    let texts = texts.iter().map(|text| masker.mask(text, Place::Prose)).collect();

    Ok(Masked {
        code: apply(source, edits),
        texts,
        mappings: namer.mappings(),
        visible: unique(visible),
        summary: scan.summary,
    })
}

/// Structure only, without changing anything.
pub fn summarize(source: &str, lang: Language) -> Result<Summary, TooComplex> {
    let tree = lang.parse(source)?;
    let choices = Choices::default();
    let mut scan = Scan::new(source, lang, &choices);
    scan.walk(&tree);
    Ok(scan.summary)
}

/// Hide what the user asked for in text that is not code.
pub fn mask_plain_text(text: &str, choices: &Choices, known: &[NameMapping]) -> (String, Vec<NameMapping>) {
    let mut namer = Namer::new(text, known);
    let masked = TextMasker::new(&mut namer, choices, &mut Vec::new()).mask(text, Place::Prose);
    (masked, namer.mappings())
}

fn apply(source: &str, mut edits: Vec<(Range<usize>, String)>) -> String {
    edits.sort_by_key(|(range, _)| range.start);
    let mut result = String::with_capacity(source.len());
    let mut end = 0;
    for (range, replacement) in edits {
        result.push_str(&source[end..range.start]);
        result.push_str(&replacement);
        end = range.end;
    }
    result.push_str(&source[end..]);
    result
}

fn unique(names: Vec<String>) -> Vec<String> {
    let mut seen = HashSet::new();
    names.into_iter().filter(|name| seen.insert(name.clone())).collect()
}

/// What is known about a name that is declared or imported in the code.
struct Binding {
    /// `None` for names imported from a library, which stay readable.
    category: Option<Category>,
    origin: Origin,
    imported: bool,
}

enum Choice {
    Mask(Category),
    Keep,
    /// Kept, but it might be the user's.
    Unsure,
}

/// (Part of) an import path to replace.
struct PathEdit {
    range: Range<usize>,
    category: Category,
}

struct Scan<'t, 's> {
    source: &'s str,
    lang: Language,
    choices: &'s Choices,
    names: Vec<(Node<'t>, Role<'t>)>,
    texts: Vec<(Range<usize>, Place)>,
    paths: Vec<PathEdit>,
    bindings: HashMap<&'s str, Binding>,
    called: HashSet<&'s str>,
    classes: Vec<Node<'t>>,
    /// Whether a class inherits from a library, by node.
    inherits: RefCell<HashMap<usize, bool>>,
    /// The tags of HTML elements in JSX, by node.
    html: HashSet<usize>,
    summary: Summary,
    /// Blocks around the current node.
    depth: usize,
    /// How many expressions are being traced inside each other.
    tracing: Cell<usize>,
}

fn is_block(node: Node) -> bool {
    matches!(node.kind(), "block" | "statement_block" | "compound_statement" | "class_body" | "declaration_list")
}

impl<'t, 's> Scan<'t, 's> {
    fn new(source: &'s str, lang: Language, choices: &'s Choices) -> Self {
        Self {
            source,
            lang,
            choices,
            names: Vec::new(),
            texts: Vec::new(),
            paths: Vec::new(),
            bindings: HashMap::new(),
            called: HashSet::new(),
            classes: Vec::new(),
            inherits: RefCell::new(HashMap::new()),
            html: HashSet::new(),
            summary: Summary { cyclomatic_complexity: 1, ..Summary::default() },
            depth: 0,
            tracing: Cell::new(0),
        }
    }

    fn text(&self, node: Node) -> &'s str {
        // `#total` is the private field `total`.
        self.source[node.byte_range()].trim_start_matches('#')
    }

    // --- First pass: collect every name, what it is used for, and all bindings ---

    /// Walks the tree without recursion, since hostile code can nest endlessly.
    ///
    /// Everything about a node's surroundings is collected on the way. Asking a
    /// node for its parent or sibling makes tree-sitter search from the root.
    fn walk(&mut self, tree: &'t Tree) {
        let mut cursor = tree.walk();
        let mut path: Vec<Step<'t>> = Vec::new();
        let mut before = None;
        loop {
            let node = cursor.node();
            path.push(Step { node, field: cursor.field_name().unwrap_or(""), before });
            self.enter(node);
            if self.visit(node, &path) && cursor.goto_first_child() {
                before = None;
                continue;
            }
            loop {
                let step = path.pop();
                before = step.and_then(|s| if s.node.is_named() { Some(s.node) } else { s.before });
                self.leave(cursor.node());
                if cursor.goto_next_sibling() {
                    break;
                }
                if !cursor.goto_parent() {
                    return;
                }
            }
        }
    }

    /// Handles one node. Returns whether to look at its children.
    fn visit(&mut self, node: Node<'t>, path: &[Step<'t>]) -> bool {
        if node.byte_range().is_empty() || self.import(node) {
            return false; // imports are handled as a whole
        }
        if is_name(node) {
            if path.iter().nth_back(1).is_some_and(|s| s.node.kind().starts_with("jsx_"))
                && self.text(node).starts_with(char::is_lowercase)
            {
                self.html.insert(node.id());
            }
            let found = role(self.lang, path, self.source);
            self.found_name(node, found, path);
            return false;
        }
        let Some(place) = text::place(node) else { return true };
        // The text of a string that is the argument of a call.
        let call = path.len().checked_sub(4).map(|i| path[i].node);
        if call.is_some_and(|call| self.module_argument(call) == Some(self.text(node))) {
            self.module_path(node);
        } else {
            self.texts.push((node.byte_range(), place));
        }
        false
    }

    fn found_name(&mut self, node: Node<'t>, found: Role<'t>, path: &[Step<'t>]) {
        let name = self.text(node);
        match found {
            Role::Declare(_) if self.implements_library(path) => {
                self.bind(name, None, Origin::Library);
            }
            Role::Declare(category) => {
                self.count(category);
                let origin = match category {
                    Category::Type | Category::Package => Origin::Own,
                    Category::Function | Category::Variant => Origin::Unknown,
                    _ => self.value_origin(path),
                };
                // const express = require('express')
                let module = (origin == Origin::Library).then(|| self.required_module(path)).flatten();
                match module {
                    Some(module) => self.bind_alias(name, module),
                    None => self.bind(name, Some(category), origin),
                }
            }
            Role::Destructure { of } => {
                self.count(Category::Variable);
                match of.map(|of| self.origin(of)) {
                    Some(Origin::Library) => self.bind(name, None, Origin::Library),
                    _ => self.bind(name, Some(Category::Variable), Origin::Unknown),
                }
            }
            Role::Use { call: true } => {
                self.called.insert(name);
            }
            _ => {}
        }
        self.names.push((node, found));
    }

    fn bind(&mut self, name: &'s str, category: Option<Category>, origin: Origin) {
        self.bindings
            .entry(name)
            .and_modify(|known| {
                if known.origin != origin {
                    known.origin = Origin::Unknown;
                }
            })
            .or_insert(Binding { category, origin, imported: false });
    }

    fn count(&mut self, category: Category) {
        match category {
            Category::Function => self.summary.functions += 1,
            Category::Type => self.summary.types += 1,
            Category::Variable => self.summary.variables += 1,
            Category::Package => {}
            _ => return,
        }
        self.summary.total_identifiers += 1;
    }

    fn enter(&mut self, node: Node<'t>) {
        const BRANCHES: [&str; 10] = [
            "if_", "for_", "while_", "loop_", "match_arm", "case_", "catch_", "except_", "elif_", "expression_case",
        ];
        if matches!(node.kind(), "class_definition" | "class_declaration" | "class" | "class_specifier") {
            self.classes.push(node);
        }
        if is_block(node) {
            self.depth += 1;
            self.summary.max_depth = self.summary.max_depth.max(self.depth);
        }
        if node.is_named() && BRANCHES.iter().any(|b| node.kind().starts_with(b)) {
            self.summary.cyclomatic_complexity += 1;
        }
    }

    fn leave(&mut self, node: Node) {
        if is_block(node) {
            self.depth -= 1;
        }
    }

    /// A method whose name is given by a library: `fn fmt` in `impl Display for Order`,
    /// or `@Override` in a class that only extends library types.
    fn implements_library(&self, path: &[Step<'t>]) -> bool {
        let Some([owner, _, method, _]) = path.last_chunk() else { return false };
        match (self.lang, method.node.kind()) {
            (Language::Rust, "function_item" | "type_item") => {
                let interface = owner.node.child_by_field_name("trait");
                interface.is_some_and(|t| self.type_origin(t) == Origin::LibraryValue)
            }
            (Language::Java, "method_declaration") => {
                let annotated = method.node.child(0).is_some_and(|m| self.text(m).contains("@Override"));
                annotated && self.heritage(owner.node).all(|o| o == Origin::Library)
            }
            _ => false,
        }
    }

    // --- Second pass: decide about every name, now that all bindings are known ---

    fn edits(&self, namer: &mut Namer, visible: &mut Vec<String>) -> Vec<(Range<usize>, String)> {
        enum Edit<'e> {
            Name(&'e str, Category),
            /// `{ timeout }` becomes `{ timeout: var_1 }` when only the variable is the user's.
            Value(&'e str, Category),
        }

        let mut edits: Vec<(Range<usize>, Edit)> =
            self.paths.iter().map(|p| (p.range.clone(), Edit::Name(&self.source[p.range.clone()], p.category))).collect();
        let mut unsure = Vec::new();
        for &(node, found) in &self.names {
            let name = self.text(node);
            let range = node.end_byte() - name.len()..node.end_byte();
            let choice = match found {
                Role::Shorthand { of } => {
                    let value = self.choose(name, Role::Use { call: false }, node);
                    match (self.choose(name, Role::Key { of }, node), value) {
                        (Choice::Keep | Choice::Unsure, Choice::Mask(category)) => {
                            edits.push((range, Edit::Value(name, category)));
                            continue;
                        }
                        (_, value) => value,
                    }
                }
                _ => self.choose(name, found, node),
            };
            match choice {
                Choice::Mask(category) => edits.push((range, Edit::Name(name, category))),
                Choice::Unsure => unsure.push((range, name, self.category(name, found, node))),
                Choice::Keep => {}
            }
        }

        // A name that is masked in one place, or in an earlier file, must not be
        // readable in another.
        let masked: HashSet<&str> =
            edits.iter().map(|(_, Edit::Name(name, _) | Edit::Value(name, _))| *name).collect();
        for (range, name, category) in unsure {
            if masked.contains(name) || namer.get(name).is_some() {
                edits.push((range, Edit::Name(name, category)));
            } else {
                visible.push(name.to_string());
            }
        }

        // Number the names in the order in which a reader meets them.
        edits.sort_by_key(|(range, _)| range.start);
        edits
            .into_iter()
            .map(|(range, edit)| {
                let replacement = match edit {
                    Edit::Name(name, category) => namer.rename(name, category),
                    Edit::Value(name, category) => format!("{name}: {}", namer.rename(name, category)),
                };
                (range, replacement)
            })
            .collect()
    }

    fn choose(&self, name: &str, found: Role<'t>, node: Node<'t>) -> Choice {
        let binding = self.bindings.get(name);
        let mask = || Choice::Mask(self.category(name, found, node));
        let mask_if_declared = || if binding.is_some() { mask() } else { Choice::Unsure };

        if self.choices.hides(name) {
            return mask();
        }
        if matches!(found, Role::Fixed) || self.is_public(name) || binding.is_some_and(|b| b.category.is_none()) {
            return Choice::Keep;
        }
        match found {
            Role::Declare(_) | Role::Destructure { .. } | Role::Use { .. } => mask(),
            Role::Key { of: None } => mask(),
            Role::Key { of: Some(of) } => match self.origin(of) {
                // An object may hold options or the user's own data.
                Origin::Library | Origin::LibraryValue if node.kind().contains("property") => Choice::Unsure,
                Origin::Library | Origin::LibraryValue => Choice::Keep,
                Origin::Own => mask(),
                Origin::Unknown => mask_if_declared(),
            },
            Role::Member { of: Some(of), call } => match self.origin(of) {
                Origin::Library => Choice::Keep,
                Origin::LibraryValue if call => Choice::Unsure,
                Origin::Own => mask(),
                Origin::LibraryValue | Origin::Unknown => mask_if_declared(),
            },
            Role::Member { of: None, .. } | Role::Attribute => mask_if_declared(),
            Role::Shorthand { .. } | Role::Fixed => Choice::Keep,
        }
    }

    /// Readable wherever it appears, because it says nothing about the user.
    fn is_public(&self, name: &str) -> bool {
        self.choices.keeps(name) || known::is_generic(name) || self.is_library(name)
    }

    fn is_library(&self, name: &str) -> bool {
        // C headers and Java packages are never used as names in the code itself.
        let modules_are_names = !matches!(self.lang, Language::C | Language::Cpp | Language::Java);
        known::is_library_name(self.lang, name)
            || (modules_are_names && known::is_library_module(self.lang, name, '/'))
    }

    fn category(&self, name: &str, found: Role, node: Node) -> Category {
        if let Some(Binding { category: Some(category), imported, .. }) = self.bindings.get(name) {
            let function = *imported && *category == Category::Package && self.called.contains(name);
            return if function { Category::Function } else { *category };
        }
        // Go uses capitals to export names; elsewhere they mark types.
        let type_like = self.lang != Language::Go
            && name.starts_with(char::is_uppercase)
            && name.contains(char::is_lowercase);
        match found {
            _ if node.kind() == "type_identifier" => Category::Type,
            Role::Use { call: true } | Role::Member { call: true, .. } if !type_like => Category::Function,
            Role::Use { .. } | Role::Member { call: true, .. } if type_like => Category::Type,
            Role::Use { .. } if node.kind() == "namespace_identifier" => Category::Package,
            Role::Use { .. } => Category::Variable,
            Role::Member { of: Some(of), .. } if type_like || self.is_type(of) => Category::Variant,
            _ => Category::Field,
        }
    }

    fn is_type(&self, node: Node) -> bool {
        let name = self.text(node);
        name.chars().all(is_name_char)
            && self.bindings.get(name).map_or(name.starts_with(char::is_uppercase), |b| b.category == Some(Category::Type))
    }
}

#[cfg(test)]
mod tests;
