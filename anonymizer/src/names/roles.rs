//! What each name in a syntax tree is used for.

use super::naming::Category;
use crate::language::Language;
use tree_sitter::Node;

/// One level on the way from the root to a name.
#[derive(Clone, Copy)]
pub struct Step<'t> {
    pub node: Node<'t>,
    /// The field this node fills in its parent, or "".
    pub field: &'static str,
    /// The named sibling in front of this node.
    pub before: Option<Node<'t>>,
}

#[derive(Clone, Copy)]
pub enum Role<'t> {
    /// The place where a name is introduced.
    Declare(Category),
    /// `x.name`, `x::name`. `of` is unknown inside Rust macros.
    Member { of: Option<Node<'t>>, call: bool },
    /// A named argument or a field in a literal. `of` is the function or type that
    /// defines it, or `None` when the literal has a shape of its own.
    Key { of: Option<Node<'t>> },
    /// `{ total }`: the key `total` and the variable `total` at once.
    Shorthand { of: Option<Node<'t>> },
    /// `{ total }` on the receiving side: a key that becomes a variable.
    Destructure { of: Option<Node<'t>> },
    Use { call: bool },
    /// Attributes such as `#[derive(Debug)]`: only the user's own if declared here.
    Attribute,
    /// Never a name of interest: a label, a lifetime, an HTML tag.
    Fixed,
}

pub fn is_name(node: Node) -> bool {
    node.is_named()
        && matches!(
            node.kind(),
            "identifier"
                | "type_identifier"
                | "field_identifier"
                | "package_identifier"
                | "namespace_identifier"
                | "property_identifier"
                | "private_property_identifier"
                | "shorthand_field_identifier"
                | "shorthand_property_identifier"
                | "shorthand_property_identifier_pattern"
        )
}

/// The role of the name at the end of `path`.
pub fn role<'t>(lang: Language, path: &[Step<'t>], source: &str) -> Role<'t> {
    let at = At { path, source };
    match lang {
        Language::Go => go(&at),
        Language::Rust => rust(&at),
        Language::Python => python(&at),
        Language::JavaScript | Language::TypeScript => javascript(&at),
        Language::Java => java(&at),
        Language::C | Language::Cpp => cpp(&at),
    }
}

/// Access to the levels above a name: 0 is the name itself, 1 its parent, and so on.
struct At<'a, 't> {
    path: &'a [Step<'t>],
    source: &'a str,
}

impl<'t> At<'_, 't> {
    fn step(&self, up: usize) -> Option<Step<'t>> {
        self.path.len().checked_sub(up + 1).map(|i| self.path[i])
    }

    fn kind(&self, up: usize) -> &'static str {
        self.step(up).map_or("", |s| s.node.kind())
    }

    fn field(&self, up: usize) -> &'static str {
        self.step(up).map_or("", |s| s.field)
    }

    fn child(&self, up: usize, field: &str) -> Option<Node<'t>> {
        self.step(up)?.node.child_by_field_name(field)
    }

    fn text(&self) -> &str {
        self.step(0).map_or("", |s| &self.source[s.node.byte_range()])
    }

    fn before(&self) -> Option<Node<'t>> {
        self.step(0)?.before
    }

    fn capitalized(&self) -> bool {
        self.text().starts_with(char::is_uppercase)
    }

    /// How many levels up the first node with one of these kinds is.
    fn find(&self, kinds: &[&str]) -> Option<usize> {
        (1..self.path.len().min(MAX_DISTANCE)).find(|&up| kinds.contains(&self.kind(up)))
    }

    /// Climb while the parent is one of `kinds`. Returns the last level reached.
    fn climb(&self, kinds: &[&str]) -> usize {
        let mut up = 0;
        while up < MAX_DISTANCE && kinds.contains(&self.kind(up + 1)) {
            up += 1;
        }
        up
    }

    /// The member expression one level up is what gets called.
    fn calls(&self, up: usize) -> bool {
        matches!(self.field(up), "function" | "constructor" | "macro")
            || (self.kind(up + 1) == "generic_function" && self.field(up + 1) == "function")
    }

    fn used(&self) -> Role<'t> {
        Role::Use { call: self.calls(0) }
    }

    fn member(&self, object: &str) -> Role<'t> {
        match self.child(1, object) {
            Some(of) => Role::Member { of: Some(of), call: self.calls(1) },
            None => self.used(),
        }
    }
}

/// How far up a name's surroundings are searched.
const MAX_DISTANCE: usize = 100;

use Category::*;
use Role::*;

fn go<'t>(at: &At<'_, 't>) -> Role<'t> {
    match (at.kind(1), at.field(0)) {
        ("package_clause", _) => Declare(Package),
        ("function_declaration" | "method_declaration" | "method_elem" | "method_spec", "name") => Declare(Function),
        ("type_spec" | "type_alias" | "type_parameter_declaration", "name") => Declare(Type),
        ("parameter_declaration" | "variadic_parameter_declaration", "name") => Declare(Parameter),
        ("var_spec" | "const_spec", "name") => Declare(Variable),
        ("field_declaration", "name") => Declare(Field),
        ("expression_list", _)
            if matches!(at.field(1), "left" | "alias")
                && matches!(
                    at.kind(2),
                    "short_var_declaration" | "range_clause" | "receive_statement" | "type_switch_statement"
                ) =>
        {
            Declare(Variable)
        }
        ("selector_expression", "field") => at.member("operand"),
        ("qualified_type", "name") => at.member("package"),
        ("literal_element", _) if at.field(1) == "key" => match go_literal_type(at) {
            Some(of) if of.kind() == "map_type" => at.used(),
            of => Key { of },
        },
        _ => at.used(),
    }
}

/// The type of the literal around a key. In `[]Order{{ID: 1}}` that is `Order`.
fn go_literal_type<'t>(at: &At<'_, 't>) -> Option<Node<'t>> {
    let mut nested = 0;
    for up in 3..at.path.len().min(MAX_DISTANCE) {
        match at.kind(up) {
            "literal_value" => nested += 1,
            "composite_literal" => {
                let mut of = at.child(up, "type")?;
                for _ in 1..nested {
                    of = of.child_by_field_name("element").or_else(|| of.child_by_field_name("value"))?;
                }
                return Some(of);
            }
            "literal_element" | "keyed_element" => {}
            _ => return None,
        }
    }
    None
}

fn rust<'t>(at: &At<'_, 't>) -> Role<'t> {
    const PATTERNS: [&str; 9] = [
        "tuple_pattern", "tuple_struct_pattern", "ref_pattern", "mut_pattern", "slice_pattern",
        "captured_pattern", "or_pattern", "reference_pattern", "field_pattern",
    ];

    if at.find(&["attribute_item", "inner_attribute_item"]).is_some() {
        return Attribute;
    }
    match (at.kind(1), at.field(0)) {
        ("lifetime" | "label", _) => return Fixed,
        ("function_item" | "function_signature_item" | "macro_definition", "name") => return Declare(Function),
        (
            "struct_item" | "enum_item" | "union_item" | "trait_item" | "type_item" | "associated_type"
            | "type_parameter" | "const_parameter",
            "name",
        ) => return Declare(Type),
        ("enum_variant", "name") => return Declare(Variant),
        ("field_declaration", "name") => return Declare(Field),
        ("const_item" | "static_item", "name") => return Declare(Variable),
        ("mod_item", "name") => return Declare(Package),
        ("closure_parameters", _) => return Declare(Parameter),
        ("field_pattern", "name") => {
            let of = at.child(2, "type");
            return if at.kind(0) == "shorthand_field_identifier" { Destructure { of } } else { Key { of } };
        }
        ("field_initializer", "field") => return Key { of: at.child(3, "name") },
        ("shorthand_field_initializer", _) => return Shorthand { of: at.child(3, "name") },
        ("field_expression", "field") => return at.member("value"),
        ("scoped_identifier" | "scoped_type_identifier", "name") => return at.member("path"),
        ("tuple_struct_pattern", "type") => return at.used(),
        ("token_tree", _) => return in_macro(at),
        _ => {}
    }

    let top = at.climb(&PATTERNS);
    let binds = at.field(top) == "pattern" || at.kind(top + 1) == "match_pattern";
    // `Pending` in a pattern is an existing constant or variant, `pending` is new.
    if binds && !at.capitalized() {
        let parameter = at.kind(top + 1) == "parameter";
        return Declare(if parameter { Parameter } else { Variable });
    }
    at.used()
}

/// Macro arguments are plain tokens, so the tokens before a name tell its role.
fn in_macro<'t>(at: &At<'_, 't>) -> Role<'t> {
    let Some(name) = at.step(0) else { return Fixed };
    let call = at.source[name.node.end_byte()..].trim_start().starts_with('(');
    let start = at.before().map_or(name.node.start_byte(), |b| b.end_byte());
    match at.source[start..name.node.start_byte()].trim() {
        "." => Member { of: None, call },
        "::" => Member { of: at.before().filter(|n| is_name(*n)), call },
        _ => Use { call },
    }
}

fn python<'t>(at: &At<'_, 't>) -> Role<'t> {
    const PATTERNS: [&str; 5] =
        ["pattern_list", "tuple_pattern", "list_pattern", "list_splat_pattern", "dictionary_splat_pattern"];

    match (at.kind(1), at.field(0)) {
        ("function_definition", "name") => return Declare(Function),
        ("class_definition", "name") => return Declare(Type),
        ("default_parameter" | "typed_default_parameter", "name") => return Declare(Parameter),
        ("typed_parameter", "") => return Declare(Parameter),
        ("named_expression", "name") => return Declare(Variable),
        ("attribute", "attribute") => {
            let on_self = at.child(1, "object").is_some_and(|o| &at.source[o.byte_range()] == "self");
            let top = at.climb(&["attribute", "pattern_list", "tuple_pattern"]);
            if on_self && at.field(top) == "left" && at.kind(top + 1) == "assignment" {
                return Declare(Field);
            }
            return at.member("object");
        }
        ("keyword_argument", "name") => {
            // Inside `class Order(Base, metaclass=M)` there is no function to ask.
            return match at.kind(3) {
                "call" => Key { of: at.child(3, "function") },
                _ => Fixed,
            };
        }
        ("keyword_pattern", _) if at.before().is_none() => {
            let class = at.find(&["class_pattern"]).and_then(|up| at.step(up)?.node.named_child(0));
            return Key { of: class };
        }
        ("dotted_name", _) => {
            return match (at.before(), at.kind(2)) {
                (Some(of), _) => Member { of: Some(of), call: false },
                (None, "case_pattern" | "keyword_pattern" | "as_pattern") => Declare(Variable),
                (None, _) => at.used(),
            };
        }
        ("splat_pattern", _) => return Declare(Variable),
        _ => {}
    }

    let top = at.climb(&PATTERNS);
    match (at.kind(top + 1), at.field(top)) {
        ("parameters" | "lambda_parameters", _) | ("typed_parameter", "") => Declare(Parameter),
        ("assignment" | "augmented_assignment" | "for_statement" | "for_in_clause", "left") => {
            // assignment < expression_statement < block < class_definition
            Declare(if at.kind(top + 4) == "class_definition" { Field } else { Variable })
        }
        ("as_pattern_target", _) => Declare(Variable),
        _ => at.used(),
    }
}

fn javascript<'t>(at: &At<'_, 't>) -> Role<'t> {
    match (at.kind(1), at.field(0)) {
        (
            "function_declaration" | "generator_function_declaration" | "function_expression" | "generator_function"
            | "function_signature",
            "name",
        ) => return Declare(Function),
        (
            "class_declaration" | "class" | "abstract_class_declaration" | "interface_declaration"
            | "type_alias_declaration" | "enum_declaration" | "type_parameter",
            "name",
        ) => return Declare(Type),
        ("internal_module" | "module", "name") => return Declare(Package),
        ("method_definition", "name") if at.kind(2) == "object" => return Key { of: object_owner(at, 2) },
        ("method_definition" | "method_signature" | "abstract_method_signature", "name") => return Declare(Function),
        ("public_field_definition" | "property_signature", "name") | ("field_definition", "property") => {
            return Declare(Field);
        }
        ("enum_body" | "enum_assignment", "name") => return Declare(Variant),
        ("member_expression", "property") => {
            let on_this = at.child(1, "object").is_some_and(|o| o.kind() == "this");
            if on_this && at.field(1) == "left" && at.kind(2) == "assignment_expression" {
                return Declare(Field);
            }
            return at.member("object");
        }
        ("nested_type_identifier", "name") => return at.member("module"),
        ("pair", "key") => return Key { of: object_owner(at, 2) },
        ("object", _) => return Shorthand { of: object_owner(at, 1) },
        ("object_pattern", _) | ("object_assignment_pattern", "left")
            if at.kind(0) == "shorthand_property_identifier_pattern" =>
        {
            return Destructure { of: pattern_source(at) };
        }
        ("pair_pattern", "key") => return Key { of: pattern_source(at) },
        ("jsx_attribute", _) => return Key { of: at.child(2, "name") },
        ("jsx_opening_element" | "jsx_closing_element" | "jsx_self_closing_element", "name") => {
            return if at.capitalized() { at.used() } else { Fixed };
        }
        _ => {}
    }

    let top = at.climb(&[
        "array_pattern", "object_pattern", "pair_pattern", "rest_pattern", "object_assignment_pattern",
        "assignment_pattern",
    ]);
    match (at.kind(top + 1), at.field(top)) {
        // The default in `{ limit = MAX }` is a use, not a new name.
        _ if (0..top).any(|up| at.field(up) == "right") => at.used(),
        ("variable_declarator", "name") => {
            let function = top == 0
                && at.child(1, "value").is_some_and(|v| matches!(v.kind(), "arrow_function" | "function_expression"));
            Declare(if function { Function } else { Variable })
        }
        ("formal_parameters", _)
        | ("required_parameter" | "optional_parameter", "pattern")
        | ("arrow_function", "parameter") => Declare(Parameter),
        ("catch_clause", "parameter") | ("for_in_statement", "left") => Declare(Variable),
        _ => at.used(),
    }
}

/// The function an object literal is passed to, or the component it configures.
/// `None` when the object stands on its own, so its keys are the user's.
fn object_owner<'t>(at: &At<'_, 't>, object: usize) -> Option<Node<'t>> {
    // Functions that take any data say nothing about its keys.
    const ANY_DATA: [&str; 4] = ["JSON.stringify", "structuredClone", "Object.freeze", "Object.assign"];
    for up in object + 1..at.path.len().min(MAX_DISTANCE) {
        match at.kind(up) {
            "pair" | "object" | "array" | "parenthesized_expression" | "arguments" | "jsx_expression" => {}
            "call_expression" => {
                return at.child(up, "function").filter(|f| !ANY_DATA.contains(&&at.source[f.byte_range()]));
            }
            "new_expression" => return at.child(up, "constructor"),
            "jsx_attribute" => return at.child(up + 1, "name"),
            "variable_declarator" => return at.child(up, "type"),
            _ => return None,
        }
    }
    None
}

/// What `const { a } = source` or `({ a }: Type)` takes its values from.
fn pattern_source<'t>(at: &At<'_, 't>) -> Option<Node<'t>> {
    let up = at.find(&["variable_declarator", "required_parameter", "optional_parameter", "formal_parameters"])?;
    at.child(up, "type").or_else(|| at.child(up, "value"))
}

fn java<'t>(at: &At<'_, 't>) -> Role<'t> {
    match (at.kind(1), at.field(0)) {
        (
            "class_declaration" | "interface_declaration" | "enum_declaration" | "record_declaration"
            | "annotation_type_declaration" | "constructor_declaration" | "compact_constructor_declaration",
            "name",
        )
        | ("type_parameter", _) => Declare(Type),
        ("method_declaration" | "annotation_type_element_declaration", "name") => Declare(Function),
        ("formal_parameter", "name") | ("inferred_parameters", _) | ("lambda_expression", "parameters") => {
            Declare(Parameter)
        }
        ("variable_declarator", "name") => Declare(match at.kind(2) {
            "field_declaration" | "constant_declaration" => Field,
            "spread_parameter" => Parameter,
            _ => Variable,
        }),
        ("catch_formal_parameter" | "enhanced_for_statement" | "resource" | "instanceof_expression", "name")
        | ("type_pattern" | "record_pattern_component", _)
            if at.kind(0) == "identifier" =>
        {
            Declare(Variable)
        }
        ("enum_constant", "name") => Declare(Variant),
        ("method_invocation", "name") => match at.child(1, "object") {
            Some(of) => Member { of: Some(of), call: true },
            None => Use { call: true },
        },
        ("field_access", "field") => at.member("object"),
        ("scoped_identifier", "name") => at.member("scope"),
        ("scoped_type_identifier" | "method_reference", _) => {
            match at.before() {
                Some(of) => Member { of: Some(of), call: at.kind(1) == "method_reference" },
                None => at.used(),
            }
        }
        ("element_value_pair", "key") => Key { of: at.child(3, "name") },
        ("labeled_statement" | "break_statement" | "continue_statement", _) => Fixed,
        _ => at.used(),
    }
}

fn cpp<'t>(at: &At<'_, 't>) -> Role<'t> {
    match (at.kind(1), at.field(0)) {
        ("struct_specifier" | "union_specifier" | "enum_specifier" | "class_specifier", "name") => {
            return if at.child(1, "body").is_some() { Declare(Type) } else { at.used() };
        }
        ("enumerator", "name") => return Declare(Variant),
        ("preproc_def", "name") => return Declare(Variable),
        ("preproc_function_def", "name") => return Declare(Function),
        ("preproc_params", _) => return Declare(Parameter),
        ("alias_declaration", "name")
        | ("type_parameter_declaration" | "variadic_type_parameter_declaration", _)
        | ("optional_type_parameter_declaration", "name") => return Declare(Type),
        ("namespace_definition" | "namespace_alias_definition", "name") | ("nested_namespace_specifier", _) => {
            return Declare(Package);
        }
        ("field_expression", "field") => return at.member("argument"),
        ("field_designator", _) => {
            let up = at.find(&["declaration", "compound_literal_expression", "field_declaration"]);
            return Key { of: up.and_then(|up| at.child(up, "type")) };
        }
        ("qualified_identifier", "name") if declared_as(at).is_none() => return at.member("scope"),
        _ => {}
    }
    declared_as(at).map_or_else(|| at.used(), Declare)
}

/// C declarations wrap the name: `int *(*handlers[4])(int)`. Unwrap it to see what
/// is being declared, if the name is what is declared at all.
fn declared_as(at: &At) -> Option<Category> {
    let mut up = 0;
    while match at.kind(up + 1) {
        "function_declarator" | "init_declarator" | "array_declarator" | "pointer_declarator" => {
            at.field(up) == "declarator"
        }
        "parenthesized_declarator" | "reference_declarator" | "attributed_declarator"
        | "structured_binding_declarator" => true,
        // `void Refund::pay()` defines pay; the scope in front of it is a use.
        "qualified_identifier" => at.field(up) == "name",
        _ => false,
    } && up < MAX_DISTANCE
    {
        up += 1;
    }
    let wrapped = at.kind(up) == "reference_declarator" || at.kind(up) == "structured_binding_declarator";
    if at.field(up) != "declarator" && !wrapped {
        return None;
    }

    // In `int (*callback)(int)` the parentheses make it a variable.
    let function = (1..=up).any(|u| at.kind(u) == "function_declarator" && at.kind(u - 1) != "parenthesized_declarator");
    match at.kind(up + 1) {
        "function_definition" => Some(Function),
        "declaration" | "field_declaration" if function => Some(Function),
        "field_declaration" => Some(Field),
        "parameter_declaration" | "optional_parameter_declaration" | "variadic_parameter_declaration" => Some(Parameter),
        "type_definition" => Some(Type),
        "declaration" | "for_range_loop" | "condition_clause" => Some(Variable),
        _ => None,
    }
}
