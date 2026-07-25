use crate::rules::secrets::DetectedSecret;

pub fn is_test_context(source: &str, line_num: usize) -> bool {
    let lines: Vec<&str> = source.lines().collect();
    if line_num == 0 || line_num > lines.len() {
        return false;
    }

    // Check a window around the line (e.g. 5 lines up and down)
    let start = line_num.saturating_sub(5);
    let end = (line_num + 5).min(lines.len());

    for i in start..end {
        let line = lines[i].trim().to_lowercase();
        if line.contains("#[test]") 
            || line.starts_with("def test_") 
            || line.starts_with("func test")
            || line.starts_with("fn test_")
            || line.starts_with("@test")
            || line.starts_with("it(")
            || line.starts_with("describe(") {
            return true;
        }
    }
    
    false
}

pub fn is_example_value(value: &str) -> bool {
    let val_lower = value.to_lowercase();
    val_lower.contains("example.com") 
        || val_lower.contains("localhost") 
        || val_lower.contains("127.0.0.1") 
        || val_lower.contains("0.0.0.0")
        || val_lower.contains("your_")
        || val_lower.contains("my_")
        || val_lower.contains("dummy")
        || val_lower.contains("secret") && val_lower.contains("key") && val_lower.len() < 15
}

pub fn should_skip_secret(source: &str, secret: &DetectedSecret) -> bool {
    if is_example_value(&secret.original) {
        return true;
    }
    
    if is_test_context(source, secret.line) {
        return true;
    }

    false
}
