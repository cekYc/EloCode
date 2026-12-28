//! Traces expressions and types to where they come from.

use super::naming::Category;
use super::roles::{is_name, Step};
use super::Scan;
use crate::language::Language;
use tree_sitter::Node;

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum Origin {
    /// A module, type or function of the language or a library.
    Library,
    /// A value made by a library. Its methods are the library's, but its data may be
    /// the user's: think of a parsed JSON response.
    LibraryValue,
    /// Defined by the user, here or in another file.
    Own,
    Unknown,
}

use Origin::*;

/// Longest chain of members, calls and parentheses that is followed.
const MAX_TRACE: usize = 40;

impl Origin {
    /// What an instance or result of this is.
    fn value(self) -> Self {
        if self == Library { LibraryValue } else { self }
    }
}

impl<'t, 's> Scan<'t, 's> {
    pub(super) fn origin(&self, node: Node<'t>) -> Origin {
        self.trace(|| self.find_origin(node))
    }

    /// Gives up on chains no person would write; an unknown origin is always safe.
    fn trace(&self, find: impl FnOnce() -> Origin) -> Origin {
        let depth = self.tracing.get();
        if depth >= MAX_TRACE {
            return Unknown;
        }
        self.tracing.set(depth + 1);
        let origin = find();
        self.tracing.set(depth);
        origin
    }

    fn find_origin(&self, node: Node<'t>) -> Origin {
        let field = |name: &str| node.child_by_field_name(name);
        let member = |object: &str, name: &str| match (field(object), field(name)) {
            (Some(object), Some(name)) => self.member_origin(object, name),
            (None, Some(name)) => self.origin(name),
            _ => Unknown,
        };
        match node.kind() {
            _ if is_name(node) => self.name_origin(node),
            "self" | "this" | "super" => self.self_origin(node),
            "crate" => Own,

            "selector_expression" => member("operand", "field"),
            "qualified_type" => member("package", "name"),
            "member_expression" => member("object", "property"),
            "nested_type_identifier" => member("module", "name"),
            "attribute" => member("object", "attribute"),
            "field_access" => member("object", "field"),
            "qualified_identifier" => member("scope", "name"),
            "field_expression" if self.lang == Language::Rust => member("value", "field"),
            "field_expression" => member("argument", "field"),
            "scoped_identifier" | "scoped_type_identifier" if self.lang == Language::Rust => member("path", "name"),
            "scoped_identifier" => member("scope", "name"),
            "scoped_type_identifier" | "dotted_name" => node.named_child(0).map_or(Unknown, |n| self.origin(n)),

            "call_expression" | "call" | "macro_invocation" | "new_expression" => {
                if let Some(module) = self.module_argument(node) {
                    return if self.is_library_module(module) { Library } else { Own };
                }
                let callee = field("function").or_else(|| field("macro")).or_else(|| field("constructor"));
                callee.map_or(Unknown, |callee| self.result_origin(node, callee))
            }
            "method_invocation" => match field("object") {
                Some(object) if matches!(self.origin(object), Library | LibraryValue) => LibraryValue,
                _ => Unknown,
            },
            "composite_literal" | "object_creation_expression" => field("type").map_or(Unknown, |t| self.type_origin(t)),
            "struct_expression" => field("name").map_or(Unknown, |t| self.type_origin(t)),

            "parenthesized_expression" | "await_expression" | "await" | "unary_expression" | "reference_expression"
            | "try_expression" | "as_expression" | "satisfies_expression" | "non_null_expression"
            | "pointer_expression" | "expression_list" | "generic_function" | "template_function" | "generic_type"
            | "template_type" => node.named_child(0).map_or(Unknown, |n| self.origin(n)),

            "array" | "object" | "list" | "dictionary" | "set" | "tuple" | "integer" | "float" | "number" => LibraryValue,
            kind if kind.contains("string") || kind.ends_with("_literal") => LibraryValue,
            _ => Unknown,
        }
    }

    /// Where values of a type come from. The outermost type decides: a
    /// `Vec<Order>` has the methods of `Vec`.
    pub(super) fn type_origin(&self, node: Node<'t>) -> Origin {
        self.trace(|| self.find_type_origin(node))
    }

    fn find_type_origin(&self, node: Node<'t>) -> Origin {
        match node.kind() {
            _ if is_name(node) => self.origin(node).value(),
            "qualified_type" | "nested_type_identifier" | "attribute" | "qualified_identifier" | "scoped_type_identifier"
            | "scoped_identifier" => self.origin(node).value(),
            "primitive_type" | "predefined_type" | "integral_type" | "floating_point_type" | "boolean_type"
            | "sized_type_specifier" | "function_type" | "channel_type" => LibraryValue,
            "lifetime" | "mutable_specifier" | "type_qualifier" | "auto" => Unknown,
            _ => {
                let mut cursor = node.walk();
                node.named_children(&mut cursor)
                    .filter(|n| !matches!(n.kind(), "lifetime" | "mutable_specifier" | "type_qualifier"))
                    .map(|n| self.type_origin(n))
                    .next()
                    .unwrap_or(Unknown)
            }
        }
    }

    /// The origin of a newly declared variable, from its type or its first value.
    pub(super) fn value_origin(&self, path: &[Step<'t>]) -> Origin {
        let mut from_value = Unknown;
        for pair in path.windows(2).rev() {
            let (node, inside) = (pair[0].node, pair[1].node);
            let kind = node.kind();
            let binds = ["_declarator", "_declaration", "_pattern", "_spec", "parameter", "assignment", "_definition", "_signature"]
                .iter()
                .any(|end| kind.ends_with(end))
                || matches!(kind, "expression_list" | "pattern_list" | "named_expression" | "resource" | "as_pattern" | "as_pattern_target" | "instanceof_expression");
            let loops = matches!(
                kind,
                "enhanced_for_statement" | "for_range_loop" | "range_clause" | "for_statement" | "for_in_clause"
                    | "for_in_statement" | "for_expression"
            );
            if !binds && !loops {
                break;
            }
            if kind.ends_with("_list") || kind.ends_with("_pattern") {
                continue; // several names that share what comes next
            }
            let other = |field| node.child_by_field_name(field).filter(|n| n.id() != inside.id());
            if let Some(annotation) = other("type") {
                match self.type_origin(annotation) {
                    Unknown => {}
                    known => return known,
                }
            }
            if let Some(value) = other("value").or_else(|| other("right")) {
                from_value = match self.origin(value) {
                    // The items of a library's list can be anything.
                    LibraryValue if loops => Unknown,
                    origin => origin,
                };
            }
            if loops {
                break;
            }
        }
        from_value
    }

    fn name_origin(&self, node: Node<'t>) -> Origin {
        let name = self.text(node);
        if matches!(name, "self" | "cls" | "Self") {
            return self.self_origin(node);
        }
        if let Some(binding) = self.bindings.get(name) {
            return binding.origin;
        }
        if self.html.contains(&node.id()) || self.is_library(name) {
            Library
        } else if name.starts_with(char::is_uppercase) || node.kind() == "type_identifier" {
            Own // a type from another file
        } else {
            Unknown
        }
    }

    /// Unknown members of `self` are the user's, unless the class inherits from a
    /// library.
    fn self_origin(&self, node: Node<'t>) -> Origin {
        // Classes are listed by where they start, so the last match is the innermost.
        let around = |class: &&Node| class.start_byte() <= node.start_byte() && node.end_byte() <= class.end_byte();
        let Some(class) = self.classes.iter().rev().find(around) else { return Own };
        if let Some(&inherits) = self.inherits.borrow().get(&class.id()) {
            return if inherits { Unknown } else { Own };
        }
        let inherits = self.heritage(*class).any(|origin| origin == Library);
        self.inherits.borrow_mut().insert(class.id(), inherits);
        if inherits { Unknown } else { Own }
    }

    /// The origins of the types a class extends or implements.
    pub(super) fn heritage(&self, class: Node<'t>) -> impl Iterator<Item = Origin> {
        let mut cursor = class.walk();
        let clauses: Vec<Node> = class
            .children(&mut cursor)
            .filter(|n| {
                matches!(
                    n.kind(),
                    "argument_list" | "class_heritage" | "superclass" | "super_interfaces" | "base_class_clause"
                )
            })
            .collect();
        let mut origins = Vec::new();
        for clause in clauses {
            self.collect_origins(clause, &mut origins, 0);
        }
        origins.into_iter()
    }

    fn collect_origins(&self, node: Node<'t>, origins: &mut Vec<Origin>, depth: usize) {
        if is_name(node) || matches!(node.kind(), "attribute" | "member_expression" | "qualified_identifier" | "scoped_type_identifier") {
            origins.push(self.origin(node));
            return;
        }
        if node.kind().ends_with("arguments") || node.kind() == "keyword_argument" || depth > MAX_TRACE {
            return;
        }
        let mut cursor = node.walk();
        for child in node.named_children(&mut cursor) {
            self.collect_origins(child, origins, depth + 1);
        }
    }

    fn member_origin(&self, object: Node<'t>, name: Node<'t>) -> Origin {
        let base = self.origin(object);
        if matches!(base, Library | LibraryValue) {
            return base;
        }
        let text = self.text(name);
        match self.bindings.get(text) {
            Some(binding) => binding.origin,
            // `billing.Order` or `Status::Pending`, where the left side is the user's.
            None if base == Own && text.starts_with(char::is_uppercase) => Own,
            None => Unknown,
        }
    }

    /// The origin of what a call returns.
    fn result_origin(&self, call: Node<'t>, callee: Node<'t>) -> Origin {
        match self.origin(callee) {
            Library | LibraryValue => LibraryValue,
            Own | Unknown if call.kind() == "new_expression" || self.is_constructor(callee) => Own,
            _ => Unknown,
        }
    }

    /// `Order(...)` in Python and C++, `Order::new(...)` in Rust.
    fn is_constructor(&self, callee: Node<'t>) -> bool {
        let named_type = match self.lang {
            Language::Rust => callee.child_by_field_name("path"),
            Language::Python | Language::Cpp => Some(callee),
            _ => None,
        };
        named_type.is_some_and(|node| {
            let name = self.text(node);
            let last = name.rsplit(|c: char| !super::is_name_char(c)).next().unwrap_or(name);
            match self.bindings.get(last) {
                Some(binding) => binding.category == Some(Category::Type),
                None => last.starts_with(char::is_uppercase),
            }
        })
    }
}
