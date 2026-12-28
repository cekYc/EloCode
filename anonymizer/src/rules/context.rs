//! Decides when a detected *address* is harmless enough to keep.
//!
//! This only ever applies to IPs and emails. Credentials are always redacted,
//! wherever they appear (see [`SecretCategory::is_address`]).

use crate::rules::secrets::DetectedSecret;

/// How many lines above and below are searched for a test marker.
const TEST_WINDOW: usize = 5;

pub fn is_harmless(source: &str, secret: &DetectedSecret) -> bool {
    secret.category.is_address()
        && (is_example_address(&secret.original) || is_test_context(source, secret.line))
}

/// Loopback, unspecified and documentation addresses.
pub fn is_example_address(value: &str) -> bool {
    let value = value.to_lowercase();
    value.starts_with("127.")
        || value == "0.0.0.0"
        || ["@example.com", "@example.org", "@example.net", "@localhost"]
            .iter()
            .any(|suffix| value.ends_with(suffix))
}

/// True when a test marker appears near the given 1-indexed line.
pub fn is_test_context(source: &str, line_num: usize) -> bool {
    const MARKERS: [&str; 6] = ["def test_", "func test", "fn test_", "@test", "it(", "describe("];

    let first = line_num.saturating_sub(TEST_WINDOW + 1);
    source
        .lines()
        .skip(first)
        .take(2 * TEST_WINDOW + 1)
        .map(|line| line.trim().to_lowercase())
        .any(|line| line.contains("#[test]") || MARKERS.iter().any(|m| line.starts_with(m)))
}
