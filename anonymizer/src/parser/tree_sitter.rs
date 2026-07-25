#![cfg(feature = "tree-sitter")]

use crate::parser::languages::{SupportedLanguage, IdentifierInfo, AstSummary};
use crate::rules::naming::NameCategory;
use tree_sitter::{Parser, Language, Node, Tree};

pub fn get_language(lang: SupportedLanguage) -> Option<Language> {
    match lang {
        SupportedLanguage::Rust => Some(tree_sitter_rust::LANGUAGE.into()),
        SupportedLanguage::Go => Some(tree_sitter_go::LANGUAGE.into()),
        SupportedLanguage::Python => Some(tree_sitter_python::LANGUAGE.into()),
        SupportedLanguage::JavaScript => Some(tree_sitter_javascript::LANGUAGE.into()),
        SupportedLanguage::TypeScript => Some(tree_sitter_typescript::LANGUAGE_TYPESCRIPT.into()),
        SupportedLanguage::C => Some(tree_sitter_c::LANGUAGE.into()),
        SupportedLanguage::Cpp => Some(tree_sitter_cpp::LANGUAGE.into()),
        SupportedLanguage::Java => Some(tree_sitter_java::LANGUAGE.into()),
    }
}

pub fn parse(source: &str, lang: SupportedLanguage) -> Option<Tree> {
    let mut parser = Parser::new();
    let language = get_language(lang)?;
    parser.set_language(&language).ok()?;
    parser.parse(source, None)
}

pub fn analyze_tree(tree: &Tree, source: &str, _lang: SupportedLanguage) -> AstSummary {
    let mut cursor = tree.walk();
    let mut functions = 0;
    let mut types = 0;
    let mut variables = 0;
    let mut cyclomatic_complexity = 0;
    let mut max_depth = 0;
    
    // DFS traversal
    let mut depth = 0;
    let mut reached_root = false;
    
    while !reached_root {
        let node = cursor.node();
        let kind = node.kind();
        
        // Depth tracking
        if kind == "block" || kind == "statement_block" {
            if depth > max_depth {
                max_depth = depth;
            }
        }
        
        // Count branches for complexity
        if matches!(kind, "if_statement" | "if_expression" | "else_clause" | "match_expression" | "switch_statement" | "for_statement" | "while_statement" | "try_statement" | "catch_clause" | "loop_expression" | "case_statement") {
            cyclomatic_complexity += 1;
        }

        // Count declarations
        if kind.contains("function") || kind.contains("method") {
            functions += 1;
        } else if kind.contains("class") || kind.contains("struct") || kind.contains("interface") || kind.contains("enum_declaration") {
            types += 1;
        } else if kind.contains("variable") || kind.contains("let_declaration") || kind.contains("const_declaration") {
            variables += 1;
        }

        if cursor.goto_first_child() {
            depth += 1;
            continue;
        }

        while !cursor.goto_next_sibling() {
            if !cursor.goto_parent() {
                reached_root = true;
                break;
            }
            depth -= 1;
        }
    }

    AstSummary {
        total_identifiers: functions + types + variables,
        functions,
        types,
        variables,
        comments_stripped: 0,
        max_depth,
        cyclomatic_complexity,
    }
}

pub fn extract_identifiers(tree: &Tree, source: &str, _lang: SupportedLanguage) -> Vec<IdentifierInfo> {
    let mut identifiers = Vec::new();
    let mut cursor = tree.walk();
    let mut reached_root = false;

    while !reached_root {
        let node = cursor.node();
        let kind = node.kind();
        
        if kind == "identifier" || kind == "type_identifier" {
            if let Ok(name) = node.utf8_text(source.as_bytes()) {
                let parent_kind = node.parent().map(|n| n.kind()).unwrap_or("");
                
                let category = if parent_kind.contains("function") || parent_kind.contains("method") || parent_kind == "call_expression" {
                    NameCategory::Function
                } else if parent_kind.contains("class") || parent_kind.contains("struct") || parent_kind.contains("type") || kind == "type_identifier" {
                    NameCategory::Type
                } else {
                    NameCategory::Variable
                };
                
                identifiers.push(IdentifierInfo {
                    name: name.to_string(),
                    category,
                    line: node.start_position().row + 1,
                });
            }
        }

        if cursor.goto_first_child() {
            continue;
        }

        while !cursor.goto_next_sibling() {
            if !cursor.goto_parent() {
                reached_root = true;
                break;
            }
        }
    }

    identifiers
}
