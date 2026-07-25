use lazy_static::lazy_static;
use regex::Regex;

/// Categories of sensitive data that the anonymizer detects and redacts
#[derive(Debug, Clone, PartialEq)]
pub enum SecretCategory {
    ConnectionString,
    ApiKey,
    JwtToken,
    IpAddress,
    Email,
    Url,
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

impl std::fmt::Display for SecretCategory {
    fn fmt(&self, f: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
        match self {
            SecretCategory::ConnectionString => write!(f, "connection_string"),
            SecretCategory::ApiKey => write!(f, "api_key"),
            SecretCategory::JwtToken => write!(f, "jwt_token"),
            SecretCategory::IpAddress => write!(f, "ip_address"),
            SecretCategory::Email => write!(f, "email"),
            SecretCategory::Url => write!(f, "url"),
            SecretCategory::Password => write!(f, "password"),
            SecretCategory::PrivateKey => write!(f, "private_key"),
            SecretCategory::AwsCredential => write!(f, "aws_credential"),
            SecretCategory::GenericSecret => write!(f, "generic_secret"),
            SecretCategory::GoogleCloudKey => write!(f, "gcp_key"),
            SecretCategory::AzureConnectionString => write!(f, "azure_conn_str"),
            SecretCategory::SlackToken => write!(f, "slack_token"),
            SecretCategory::DockerRegistryAuth => write!(f, "docker_auth"),
            SecretCategory::PrivateIPRange => write!(f, "private_ip"),
        }
    }
}

/// A detected secret with its location and replacement
#[derive(Debug, Clone)]
pub struct DetectedSecret {
    pub category: SecretCategory,
    pub original: String,
    pub replacement: String,
    pub start_byte: usize,
    pub end_byte: usize,
    pub line: usize,
}

/// Rule definition for regex-based secret detection
struct SecretRule {
    category: SecretCategory,
    pattern: Regex,
    replacement_template: &'static str,
}

lazy_static! {
    static ref SECRET_RULES: Vec<SecretRule> = vec![
        // --- Connection Strings ---
        SecretRule {
            category: SecretCategory::ConnectionString,
            pattern: Regex::new(
                r#"(?i)(postgres|mysql|mongodb|redis|amqp|mssql)://[^\s"'`\)]+"#
            ).unwrap(),
            replacement_template: "driver://user:pass@host:port/db",
        },
        SecretRule {
            category: SecretCategory::ConnectionString,
            pattern: Regex::new(
                r#"(?i)Data\s*Source\s*=\s*[^;]+;\s*(?:Initial\s*Catalog|Database)\s*=\s*[^;]+"#
            ).unwrap(),
            replacement_template: "Data Source=HOST;Initial Catalog=DB;User ID=USER;Password=PASS",
        },
        SecretRule {
            category: SecretCategory::ConnectionString,
            pattern: Regex::new(
                r#"(?i)(?:jdbc|odbc):[^\s"'`\)]+[^\s"'`]*"#
            ).unwrap(),
            replacement_template: "jdbc:driver://host:port/db",
        },

        // --- API Keys & Tokens ---
        SecretRule {
            category: SecretCategory::ApiKey,
            pattern: Regex::new(
                r#"(?i)(?:api[_-]?key|apikey|api[_-]?token)\s*[:=]\s*["']?[A-Za-z0-9_\-\.]{16,}["']?"#
            ).unwrap(),
            replacement_template: "API_KEY=REDACTED_API_KEY",
        },
        SecretRule {
            category: SecretCategory::ApiKey,
            pattern: Regex::new(
                r#"(?i)(?:bearer|token)\s+[A-Za-z0-9_\-\.]{20,}"#
            ).unwrap(),
            replacement_template: "Bearer REDACTED_TOKEN",
        },
        SecretRule {
            category: SecretCategory::ApiKey,
            pattern: Regex::new(
                r#"sk[-_](?:live|test)[-_][A-Za-z0-9]{24,}"#
            ).unwrap(),
            replacement_template: "sk_test_REDACTED_STRIPE_KEY",
        },
        SecretRule {
            category: SecretCategory::ApiKey,
            pattern: Regex::new(
                r#"ghp_[A-Za-z0-9]{36,}"#
            ).unwrap(),
            replacement_template: "ghp_REDACTED_GITHUB_TOKEN",
        },

        // --- JWT Tokens ---
        SecretRule {
            category: SecretCategory::JwtToken,
            pattern: Regex::new(
                r#"eyJ[A-Za-z0-9_-]+\.eyJ[A-Za-z0-9_-]+\.[A-Za-z0-9_-]+"#
            ).unwrap(),
            replacement_template: "REDACTED_JWT_TOKEN",
        },

        // --- AWS Credentials ---
        SecretRule {
            category: SecretCategory::AwsCredential,
            pattern: Regex::new(
                r#"AKIA[0-9A-Z]{16}"#
            ).unwrap(),
            replacement_template: "AKIA_REDACTED_AWS_KEY",
        },
        SecretRule {
            category: SecretCategory::AwsCredential,
            pattern: Regex::new(
                r#"(?i)aws[_-]?(?:secret[_-]?access[_-]?key|secret[_-]?key)\s*[:=]\s*["']?[A-Za-z0-9/+=]{32,}["']?"#
            ).unwrap(),
            replacement_template: "AWS_SECRET_KEY=REDACTED",
        },

        // --- IP Addresses ---
        SecretRule {
            category: SecretCategory::IpAddress,
            pattern: Regex::new(
                r#"\b(?:(?:25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?)\.){3}(?:25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?)\b"#
            ).unwrap(),
            replacement_template: "0.0.0.0",
        },

        // --- Email Addresses ---
        SecretRule {
            category: SecretCategory::Email,
            pattern: Regex::new(
                r#"[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}"#
            ).unwrap(),
            replacement_template: "user@example.com",
        },

        // --- Private Keys ---
        SecretRule {
            category: SecretCategory::PrivateKey,
            pattern: Regex::new(
                r#"-----BEGIN\s+(?:RSA\s+)?PRIVATE\s+KEY-----[\s\S]*?-----END\s+(?:RSA\s+)?PRIVATE\s+KEY-----"#
            ).unwrap(),
            replacement_template: "REDACTED_PRIVATE_KEY",
        },

        // --- Passwords in assignments ---
        SecretRule {
            category: SecretCategory::Password,
            pattern: Regex::new(
                r#"(?i)(?:password|passwd|pwd|secret)\s*[:=]\s*["'][^"']{4,}["']"#
            ).unwrap(),
            replacement_template: r#"password = "REDACTED""#,
        },

        // --- Generic high-entropy strings (hex/base64 ≥32 chars in assignments) ---
        SecretRule {
            category: SecretCategory::GenericSecret,
            pattern: Regex::new(
                r#"(?i)(?:secret|token|key|hash|salt|credential)\s*[:=]\s*["'][A-Za-z0-9+/=_\-]{32,}["']"#
            ).unwrap(),
            replacement_template: r#"secret = "REDACTED_SECRET""#,
        },

        // --- New Secrets ---
        SecretRule {
            category: SecretCategory::GoogleCloudKey,
            pattern: Regex::new(r#"AIza[0-9A-Za-z\-_]{35}"#).unwrap(),
            replacement_template: "REDACTED_GCP_KEY",
        },
        SecretRule {
            category: SecretCategory::GoogleCloudKey,
            pattern: Regex::new(r#"ya29\.[0-9A-Za-z\-_]+"#).unwrap(),
            replacement_template: "REDACTED_GCP_OAUTH",
        },
        SecretRule {
            category: SecretCategory::AzureConnectionString,
            pattern: Regex::new(r#"(?i)DefaultEndpointsProtocol=https;AccountName=[^;]+;AccountKey=[^;]+"#).unwrap(),
            replacement_template: "DefaultEndpointsProtocol=https;AccountName=REDACTED;AccountKey=REDACTED",
        },
        SecretRule {
            category: SecretCategory::SlackToken,
            pattern: Regex::new(r#"xox[bpras]-[0-9A-Za-z-]+"#).unwrap(),
            replacement_template: "REDACTED_SLACK_TOKEN",
        },
        SecretRule {
            category: SecretCategory::DockerRegistryAuth,
            pattern: Regex::new(r#"(?i)\\?"auths\\?"\s*:\s*\{\s*\\?"[^"\\]+\\?"\s*:\s*\{\s*\\?"auth\\?"\s*:\s*\\?"[^"\\]+\\?""#).unwrap(),
            replacement_template: r#""auths": { "registry": { "auth": "REDACTED" "#,
        },
        SecretRule {
            category: SecretCategory::PrivateIPRange,
            pattern: Regex::new(r#"\b10\.\d{1,3}\.\d{1,3}\.\d{1,3}\b"#).unwrap(),
            replacement_template: "10.0.0.0",
        },
        SecretRule {
            category: SecretCategory::PrivateIPRange,
            pattern: Regex::new(r#"\b172\.(?:1[6-9]|2[0-9]|3[0-1])\.\d{1,3}\.\d{1,3}\b"#).unwrap(),
            replacement_template: "172.16.0.0",
        },
    ];
}

/// Scan source code for secrets using regex patterns
pub fn detect_secrets(source: &str) -> Vec<DetectedSecret> {
    let mut secrets: Vec<DetectedSecret> = Vec::new();

    for rule in SECRET_RULES.iter() {
        for mat in rule.pattern.find_iter(source) {
            // Calculate line number
            let line = source[..mat.start()].matches('\n').count() + 1;

            // Check if this match overlaps with an already-detected secret
            let overlaps = secrets.iter().any(|s| {
                mat.start() < s.end_byte && mat.end() > s.start_byte
            });

            if !overlaps {
                let detected = DetectedSecret {
                    category: rule.category.clone(),
                    original: mat.as_str().to_string(),
                    replacement: rule.replacement_template.to_string(),
                    start_byte: mat.start(),
                    end_byte: mat.end(),
                    line,
                };
                
                if !crate::rules::context::should_skip_secret(source, &detected) {
                    secrets.push(detected);
                }
            }
        }
    }

    // Sort by position (descending) so we can replace from end to start
    secrets.sort_by(|a, b| b.start_byte.cmp(&a.start_byte));
    secrets
}

/// Apply secret replacements to source code
pub fn redact_secrets(source: &str, secrets: &[DetectedSecret]) -> String {
    let mut result = source.to_string();

    // Secrets are sorted descending by start_byte, so replacing from end preserves offsets
    for secret in secrets {
        if secret.start_byte < result.len() && secret.end_byte <= result.len() {
            result.replace_range(secret.start_byte..secret.end_byte, &secret.replacement);
        }
    }

    result
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn test_detect_postgres_connection() {
        let code = r#"db_conn = sql.Open("postgres://admin:superSecret@192.168.1.1/prod")"#;
        let secrets = detect_secrets(code);
        assert!(!secrets.is_empty());
        assert!(secrets.iter().any(|s| s.category == SecretCategory::ConnectionString));
    }

    #[test]
    fn test_detect_api_key() {
        let code = r#"api_key = "sk_live_1234567890abcdef1234567890""#;
        let secrets = detect_secrets(code);
        assert!(!secrets.is_empty());
    }

    #[test]
    fn test_detect_ip_address() {
        let code = r#"server := "192.168.1.100:8080""#;
        let secrets = detect_secrets(code);
        assert!(secrets.iter().any(|s| s.category == SecretCategory::IpAddress));
    }

    #[test]
    fn test_detect_jwt() {
        let code = r#"token := "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxMjM0NTY3ODkwIn0.dozjgNryP4J3jVmNHl0w5N_XgL0n3I9PlFUP0THsR8U""#;
        let secrets = detect_secrets(code);
        assert!(secrets.iter().any(|s| s.category == SecretCategory::JwtToken));
    }

    #[test]
    fn test_redact_preserves_structure() {
        let code = r#"
func connect() {
    db := sql.Open("postgres://admin:secret@10.0.0.1/mydb")
    key := "api_key=abc123def456ghi789jkl012mno345"
    fmt.Println("connecting...")
}
"#;
        let secrets = detect_secrets(code);
        let redacted = redact_secrets(code, &secrets);

        // Structure preserved
        assert!(redacted.contains("func connect()"));
        assert!(redacted.contains("fmt.Println"));
        // Secrets removed
        assert!(!redacted.contains("admin:secret"));
        assert!(!redacted.contains("10.0.0.1"));
    }
}
