//! Secret detection and redaction.
//!
//! Every rule matches some surrounding context (`password = "..."`) but only the
//! sensitive part is replaced, so quotes, operators and names stay intact and the
//! code still parses after redaction. The sensitive part is the capture group
//! named `v`; a rule without that group redacts its whole match.

use crate::rules::context::is_harmless;
use lazy_static::lazy_static;
use regex::Regex;

/// Categories of sensitive data that the anonymizer detects and redacts.
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum SecretCategory {
    ConnectionString,
    ApiKey,
    JwtToken,
    IpAddress,
    Email,
    Password,
    PrivateKey,
    AwsCredential,
    GenericSecret,
    GoogleCloudKey,
    AzureConnectionString,
    SlackToken,
    DockerRegistryAuth,
    PrivateIPRange,
}

impl SecretCategory {
    pub fn as_str(self) -> &'static str {
        match self {
            Self::ConnectionString => "connection_string",
            Self::ApiKey => "api_key",
            Self::JwtToken => "jwt_token",
            Self::IpAddress => "ip_address",
            Self::Email => "email",
            Self::Password => "password",
            Self::PrivateKey => "private_key",
            Self::AwsCredential => "aws_credential",
            Self::GenericSecret => "generic_secret",
            Self::GoogleCloudKey => "gcp_key",
            Self::AzureConnectionString => "azure_conn_str",
            Self::SlackToken => "slack_token",
            Self::DockerRegistryAuth => "docker_auth",
            Self::PrivateIPRange => "private_ip",
        }
    }

    /// Addresses may be left alone when they are obviously harmless (loopback,
    /// example.com, test fixtures). Credentials never are: a real password next to
    /// a test, or one pointing at localhost, is still a real password.
    pub fn is_address(self) -> bool {
        matches!(self, Self::IpAddress | Self::PrivateIPRange | Self::Email)
    }
}

impl std::fmt::Display for SecretCategory {
    fn fmt(&self, f: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
        f.write_str(self.as_str())
    }
}

/// A detected secret with its location and replacement.
#[derive(Debug, Clone)]
pub struct DetectedSecret {
    pub category: SecretCategory,
    pub original: String,
    pub replacement: String,
    pub start_byte: usize,
    pub end_byte: usize,
    pub line: usize,
}

struct SecretRule {
    category: SecretCategory,
    pattern: Regex,
    replacement: &'static str,
}

/// What may sit between a name and its value: a closing quote (`"password": `),
/// a type annotation (`: &str`, `: string`), then an assignment or a comparison.
const ASSIGN: &str = r#"["'`]?\s*(?::\s*&?(?:'?[\w.]+\s*)+(?:\[[^\]]*\]|<[^>]*>)?\s*)?(?::=|=>|={1,3}|!={1,2}|:)\s*"#;

fn rule(category: SecretCategory, pattern: &str, replacement: &'static str) -> SecretRule {
    let pattern = pattern.replace("{ASSIGN}", ASSIGN);
    SecretRule {
        category,
        pattern: Regex::new(&pattern).expect("secret rule must be a valid regex"),
        replacement,
    }
}

lazy_static! {
    /// Ordered from most to least specific: the first rule to claim a span wins.
    static ref SECRET_RULES: Vec<SecretRule> = {
        use SecretCategory::*;
        vec![
            rule(PrivateKey,
                r"-----BEGIN\s+(?:[A-Z]+\s+)*PRIVATE\s+KEY-----[\s\S]*?-----END\s+(?:[A-Z]+\s+)*PRIVATE\s+KEY-----",
                "REDACTED_PRIVATE_KEY"),

            // Connection strings
            rule(ConnectionString,
                r#"(?i)\b(?:postgres(?:ql)?|mysql|mariadb|mongodb(?:\+srv)?|rediss?|amqps?|mssql|sqlserver)://[^\s"'`]+"#,
                "driver://user:pass@host:port/db"),
            rule(ConnectionString,
                r#"(?i)(?:Data\s*Source|Server)\s*=\s*[^;"'`]+;\s*(?:Initial\s*Catalog|Database)\s*=\s*[^"'`\n]+"#,
                "Data Source=HOST;Initial Catalog=DB;User ID=USER;Password=PASS"),
            rule(ConnectionString,
                r#"(?i)\b(?:jdbc|odbc):[^\s"'`]+"#,
                "jdbc:driver://host:port/db"),
            rule(AzureConnectionString,
                r#"(?i)DefaultEndpointsProtocol=https?;AccountName=[^;]+;AccountKey=[^;"'`\s]+"#,
                "DefaultEndpointsProtocol=https;AccountName=REDACTED;AccountKey=REDACTED"),

            // Provider tokens with a recognisable shape
            rule(JwtToken,
                r"eyJ[A-Za-z0-9_-]+\.eyJ[A-Za-z0-9_-]+\.[A-Za-z0-9_-]+",
                "REDACTED_JWT_TOKEN"),
            rule(ApiKey, r"\b[sr]k[-_](?:live|test)[-_][A-Za-z0-9]{16,}", "sk_test_REDACTED_STRIPE_KEY"),
            rule(ApiKey, r"\bsk-[A-Za-z0-9_\-]{20,}", "REDACTED_API_KEY"),
            rule(ApiKey, r"\bgh[pousr]_[A-Za-z0-9]{36,}", "ghp_REDACTED_GITHUB_TOKEN"),
            rule(ApiKey, r"\bgithub_pat_[A-Za-z0-9_]{20,}", "ghp_REDACTED_GITHUB_TOKEN"),
            rule(AwsCredential, r"\b(?:AKIA|ASIA)[0-9A-Z]{16}\b", "AKIA_REDACTED_AWS_KEY"),
            rule(GoogleCloudKey, r"AIza[0-9A-Za-z\-_]{35}", "REDACTED_GCP_KEY"),
            rule(GoogleCloudKey, r"ya29\.[0-9A-Za-z\-_]+", "REDACTED_GCP_OAUTH"),
            rule(SlackToken, r"xox[abeoprs]-[0-9A-Za-z-]+", "REDACTED_SLACK_TOKEN"),
            rule(DockerRegistryAuth,
                r#"(?i)\\?"auth\\?"\s*:\s*\\?"(?P<v>[^"\\]+)\\?""#,
                "REDACTED"),

            // Values recognised by the name they are assigned to
            rule(AwsCredential,
                r#"(?i)aws[_-]?secret[_-]?(?:access[_-]?)?key{ASSIGN}["'`]?(?P<v>[A-Za-z0-9/+=]{32,})"#,
                "REDACTED_AWS_SECRET"),
            rule(ApiKey,
                r#"(?i)api[_-]?(?:key|token|secret){ASSIGN}["'`](?P<v>[A-Za-z0-9_\-\.]{16,})"#,
                "REDACTED_API_KEY"),
            // Unquoted, as in URLs and .env files: api_key=abc123...
            rule(ApiKey,
                r"(?i)api[_-]?(?:key|token|secret)=(?P<v>[A-Za-z0-9_\-]{16,})",
                "REDACTED_API_KEY"),
            rule(ApiKey,
                r#"(?i)(?:\bbearer|["'`]token)\s+(?P<v>[A-Za-z0-9_\-\.=]{16,})"#,
                "REDACTED_TOKEN"),
            rule(Password,
                r#"(?i)(?:password|passwd|passphrase|pwd|secret){ASSIGN}"(?P<v>[^"\n]{4,})""#,
                "REDACTED"),
            rule(Password,
                r#"(?i)(?:password|passwd|passphrase|pwd|secret){ASSIGN}'(?P<v>[^'\n]{4,})'"#,
                "REDACTED"),
            rule(Password,
                r#"(?i)(?:password|passwd|passphrase|pwd|secret){ASSIGN}`(?P<v>[^`\n]{4,})`"#,
                "REDACTED"),
            rule(GenericSecret,
                r#"(?i)(?:secret|token|key|hash|salt|credential)s?{ASSIGN}["'`](?P<v>[A-Za-z0-9+/=_\-]{32,})["'`]"#,
                "REDACTED_SECRET"),

            // Addresses
            rule(PrivateIPRange, r"\b10\.\d{1,3}\.\d{1,3}\.\d{1,3}\b", "10.0.0.0"),
            rule(PrivateIPRange, r"\b172\.(?:1[6-9]|2[0-9]|3[0-1])\.\d{1,3}\.\d{1,3}\b", "172.16.0.0"),
            rule(PrivateIPRange, r"\b192\.168\.\d{1,3}\.\d{1,3}\b", "192.168.0.0"),
            rule(IpAddress,
                r"\b(?:(?:25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?)\.){3}(?:25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?)\b",
                "0.0.0.0"),
            rule(Email,
                r"[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}",
                "user@example.com"),
        ]
    };
}

/// Scan source code for secrets. Results are ordered by position in the source.
pub fn detect_secrets(source: &str) -> Vec<DetectedSecret> {
    let mut secrets: Vec<DetectedSecret> = Vec::new();

    for rule in SECRET_RULES.iter() {
        for captures in rule.pattern.captures_iter(source) {
            let Some(found) = captures.name("v").or_else(|| captures.get(0)) else {
                continue;
            };
            let claimed = secrets
                .iter()
                .any(|s| found.start() < s.end_byte && found.end() > s.start_byte);
            // An already-masked value is not a new secret; this keeps redaction idempotent.
            if claimed || is_placeholder(found.as_str()) {
                continue;
            }

            let detected = DetectedSecret {
                category: rule.category,
                original: found.as_str().to_string(),
                replacement: rule.replacement.to_string(),
                start_byte: found.start(),
                end_byte: found.end(),
                line: source[..found.start()].matches('\n').count() + 1,
            };
            if !is_harmless(source, &detected) {
                secrets.push(detected);
            }
        }
    }

    secrets.sort_by_key(|s| s.start_byte);
    secrets
}

fn is_placeholder(value: &str) -> bool {
    SECRET_RULES.iter().any(|rule| rule.replacement == value)
}

/// Replace every detected secret in the source with its placeholder.
/// Expects the ordered, non-overlapping spans returned by [`detect_secrets`].
pub fn redact_secrets(source: &str, secrets: &[DetectedSecret]) -> String {
    let mut result = String::with_capacity(source.len());
    let mut cursor = 0;
    for secret in secrets {
        result.push_str(&source[cursor..secret.start_byte]);
        result.push_str(&secret.replacement);
        cursor = secret.end_byte;
    }
    result.push_str(&source[cursor..]);
    result
}

#[cfg(test)]
mod tests {
    use super::*;

    fn redact(code: &str) -> String {
        redact_secrets(code, &detect_secrets(code))
    }

    fn categories(code: &str) -> Vec<SecretCategory> {
        detect_secrets(code).iter().map(|s| s.category).collect()
    }

    #[test]
    fn detects_common_secret_shapes() {
        use SecretCategory::*;
        let cases = [
            (r#"db = open("postgres://admin:superSecret@192.168.1.1/prod")"#, ConnectionString),
            (r#"api_key = "abcdef1234567890abcd""#, ApiKey),
            (r#"server := "192.168.1.100:8080""#, PrivateIPRange),
            (r#"server := "8.8.4.4:53""#, IpAddress),
            (r#"t := "eyJhbGciOiJIUzI1NiJ9.eyJzdWIiOiIxMjM0In0.dozjgNryP4J3jVmNHl0w5N""#, JwtToken),
            (r#"aws_secret_access_key = "wJalrXUtnFEMIK7MDENGbPxRfiCYzzzzzzzzKEYS""#, AwsCredential),
            (r#"to = "cto@acme-corp.com""#, Email),
        ];
        for (code, expected) in cases {
            assert_eq!(categories(code), vec![expected], "{code}");
        }
    }

    #[test]
    fn redacts_passwords_in_every_assignment_style() {
        let cases = [
            r#"password := "hunter2222""#,
            r#"cfg = {"password": "hunter2222"}"#,
            r#"const DB_PASSWORD: &str = "hunter2222";"#,
            r#"const DB_PASSWORD: &'static str = "hunter2222";"#,
            r#"let password: string = 'hunter2222';"#,
            r#"String dbPassword = "hunter2222";"#,
            "pwd := `hunter2222`",
            r#"{ "secret" => "hunter2222" }"#,
            r#"if password == "hunter2222" { return }"#,
        ];
        for code in cases {
            let redacted = redact(code);
            assert!(!redacted.contains("hunter2222"), "leaked: {redacted}");
            assert_eq!(redacted, code.replace("hunter2222", "REDACTED"), "syntax must survive");
        }
    }

    #[test]
    fn credentials_are_redacted_even_in_tests_and_on_localhost() {
        assert!(!redact(r#"db = "postgres://admin:realpass99@localhost/prod""#).contains("realpass99"));
        assert!(!redact(r#"password = "my_real_pass_99""#).contains("my_real_pass_99"));
        assert!(!redact("def test_x():\n    pass\nkey = \"AKIAIOSFODNN7ABCDEFG\"").contains("AKIAIOSFODNN7"));
    }

    #[test]
    fn harmless_addresses_are_kept() {
        for code in [
            r#"host = "127.0.0.1""#,
            r#"mail = "someone@example.com""#,
            "def test_ping():\n    ping(\"10.1.2.3\")",
        ] {
            assert_eq!(redact(code), code);
        }
    }

    #[test]
    fn redacts_all_private_key_types() {
        for kind in ["", "RSA ", "EC ", "OPENSSH ", "ENCRYPTED "] {
            let code = format!("k = \"-----BEGIN {kind}PRIVATE KEY-----\nabc\n-----END {kind}PRIVATE KEY-----\"");
            assert_eq!(redact(&code), "k = \"REDACTED_PRIVATE_KEY\"", "{kind}");
        }
    }

    #[test]
    fn ordinary_code_is_left_alone() {
        for code in [
            "if password == other { return }",
            "let token = next_token(input);",
            "self.api_key = api_key",
            "secret: String,",
            "key := cache.Key(id)",
        ] {
            assert_eq!(redact(code), code);
        }
    }

    #[test]
    fn redaction_is_idempotent() {
        let code = r#"password = "hunter2222"; url = "mysql://a:b@10.0.0.4/x"; key = "AIzaSyB1234567890abcdef1234567890abcdef""#;
        let once = redact(code);
        assert_eq!(redact(&once), once);
    }

    #[test]
    fn surrounding_code_is_preserved() {
        let code = "func connect() {\n\tdb := sql.Open(\"postgres://admin:secret@10.0.0.1/mydb\")\n\tfmt.Println(\"ok\")\n}";
        assert_eq!(redact(code), code.replace("postgres://admin:secret@10.0.0.1/mydb", "driver://user:pass@host:port/db"));
    }
}
