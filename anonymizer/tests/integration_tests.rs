use elocode_anonymizer::{AnonymizeConfig, AnonymizeResult};
use std::fs;
use std::path::Path;

fn anonymize(code: &str, language: &str, config: &AnonymizeConfig) -> AnonymizeResult {
    elocode_anonymizer::anonymize(code, language, config).expect("code can be parsed")
}

fn read_fixture(name: &str) -> String {
    let path = Path::new("tests/fixtures").join(name);
    fs::read_to_string(path).expect("Could not read fixture")
}

#[test]
fn test_go_anonymization() {
    let code = read_fixture("go_sample.go");
    let result = anonymize(&code, "go", &AnonymizeConfig::default());
    
    assert!(result.ast_parsed);
    assert_eq!(result.secrets_redacted, 2);
    assert!(result.identifiers_anonymized > 0);
    assert!(!result.anonymized_code.contains("superSecret"));
    assert!(!result.anonymized_code.contains("abc123def456ghi789jkl012mno345"));
}

#[test]
fn test_rust_anonymization() {
    let code = read_fixture("rust_sample.rs");
    let result = anonymize(&code, "rust", &AnonymizeConfig::default());
    
    assert!(result.ast_parsed);
    assert_eq!(result.secrets_redacted, 1);
    assert!(!result.anonymized_code.contains("sk_live_1234567890abcdef1234567890"));
    assert!(result.anonymized_code.contains("REDACTED_STRIPE_KEY"));
}

#[test]
fn test_python_anonymization() {
    let code = read_fixture("python_sample.py");
    let result = anonymize(&code, "python", &AnonymizeConfig::default());
    
    println!("PYTHON SECRETS: {:?}", result.secret_categories);
    assert!(result.ast_parsed);
    assert!(result.secrets_redacted > 0); 
    assert!(!result.anonymized_code.contains("abc123xyz"));
    assert!(!result.anonymized_code.contains("172.16.0.5"));
}

#[test]
fn test_javascript_anonymization() {
    let code = read_fixture("js_sample.js");
    let result = anonymize(&code, "javascript", &AnonymizeConfig::default());
    
    assert!(result.ast_parsed);
    assert_eq!(result.secrets_redacted, 1);
    assert!(!result.anonymized_code.contains("xoxb-1234567890-abcdefg"));
}

#[test]
fn test_typescript_anonymization() {
    let code = read_fixture("ts_sample.ts");
    let result = anonymize(&code, "typescript", &AnonymizeConfig::default());
    
    assert!(result.ast_parsed);
    assert_eq!(result.secrets_redacted, 1);
}

#[test]
fn test_c_anonymization() {
    let code = read_fixture("c_sample.c");
    let result = anonymize(&code, "c", &AnonymizeConfig::default());
    
    assert!(result.ast_parsed);
    assert_eq!(result.secrets_redacted, 1);
}

#[test]
fn test_cpp_anonymization() {
    let code = read_fixture("cpp_sample.cpp");
    let result = anonymize(&code, "cpp", &AnonymizeConfig::default());
    
    assert!(result.ast_parsed);
    assert_eq!(result.secrets_redacted, 1);
}

#[test]
fn test_java_anonymization() {
    let code = read_fixture("java_sample.java");
    let result = anonymize(&code, "java", &AnonymizeConfig::default());
    
    println!("JAVA SECRETS: {:?}", result.secret_categories);
    assert!(result.ast_parsed);
    assert!(result.secrets_redacted > 0);
}

#[test]
fn test_empty_input() {
    let code = "";
    let result = anonymize(code, "rust", &AnonymizeConfig::default());
    assert_eq!(result.anonymized_code, "");
    assert_eq!(result.secrets_redacted, 0);
}

#[test]
fn test_unicode_input() {
    let code = "fn こんにちは() { let secret = \"sk_live_1234567890abcdef1234567890\"; }";
    let result = anonymize(code, "rust", &AnonymizeConfig::default());
    assert_eq!(result.secrets_redacted, 1);
    assert!(result.identifiers_anonymized > 0);
}

#[test]
fn test_stdlib_preserved() {
    let code = "import os\nprint('hello')\ndef my_func(): pass";
    let result = anonymize(code, "python", &AnonymizeConfig::default());
    assert!(result.anonymized_code.contains("print"));
    assert!(result.anonymized_code.contains("os"));
}

#[test]
fn mappings_are_only_returned_on_request() {
    let code = "func calculateRevenue() {}";
    assert!(anonymize(code, "go", &AnonymizeConfig::default()).name_mappings.is_empty());

    let config = AnonymizeConfig { include_mappings: true, ..Default::default() };
    let result = anonymize(code, "go", &config);
    assert_eq!(result.anonymized_code, "func func_1() {}");
    assert_eq!(result.name_mappings[0].original, "calculateRevenue");
    assert_eq!(result.name_mappings[0].anonymized, "func_1");
}

#[test]
fn redaction_keeps_the_code_valid() {
    let code = "const DB_PASSWORD: &str = \"hunter2222\";";
    let config = AnonymizeConfig { anonymize_names: false, ..Default::default() };
    assert_eq!(anonymize(code, "rust", &config).anonymized_code, "const DB_PASSWORD: &str = \"REDACTED\";");
}

#[test]
fn stripping_comments_does_not_shift_lines() {
    let code = "/* a\n b */\nfn total() {}\n";
    let config = AnonymizeConfig { strip_comments: true, anonymize_names: false, ..Default::default() };
    let result = anonymize(code, "rust", &config);
    assert_eq!(result.anonymized_code, "\n\nfn total() {}\n");
    assert_eq!(result.ast_summary.unwrap().comments_stripped, 1);
}

#[test]
fn texts_are_redacted_and_masked_with_the_code() {
    let config = AnonymizeConfig {
        texts: vec!["chargeOrder fails".into(), "password = \"hunter2222\" in chargeOrder".into()],
        ..Default::default()
    };
    let result = anonymize("func chargeOrder() {}", "go", &config);
    assert_eq!(result.texts, ["func_1 fails", "password = \"REDACTED\" in func_1"]);
    assert_eq!(result.secrets_redacted, 1);
}

#[test]
fn text_without_code_only_loses_secrets_and_what_the_user_hides() {
    let config = AnonymizeConfig { hide_names: vec!["acme".into()], ..Default::default() };
    let result = anonymize("Acme runs riskScore on 10.1.2.3", "text", &config);
    assert_eq!(result.anonymized_code, "Hidden_1 runs riskScore on 10.0.0.0");
}

#[test]
fn placeholders_of_secrets_are_not_reported_as_names() {
    let result = anonymize(r#"key := "sk_live_1234567890abcdef1234567890""#, "go", &AnonymizeConfig::default());
    assert_eq!(result.anonymized_code, r#"key := "sk_test_REDACTED_STRIPE_KEY""#);
    assert_eq!(result.visible_names, [] as [&str; 0]);
}
