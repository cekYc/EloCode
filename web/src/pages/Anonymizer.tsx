import { useState } from 'react';
import { api, type AnonymizeResult } from '../lib/api';
import { Shield, Zap, Eye, EyeOff, Code2, FileCode, AlertTriangle, CheckCircle } from 'lucide-react';
import './Anonymizer.css';

const SAMPLE_CODES: Record<string, string> = {
  go: `package main

import (
    "database/sql"
    "fmt"
    "net/http"
)

const API_KEY = "sk_live_4eC39HqLyjWDarjtT1zdp7dc"

func connectDatabase() (*sql.DB, error) {
    connStr := "postgres://admin:superSecret123@192.168.1.50:5432/production_db"
    db, err := sql.Open("postgres", connStr)
    if err != nil {
        return nil, fmt.Errorf("failed to connect: %w", err)
    }
    return db, nil
}

func calculateRevenue(orders []Order) float64 {
    total := 0.0
    for _, order := range orders {
        total += order.Amount * order.TaxRate
    }
    return total
}

type PaymentProcessor struct {
    secretKey   string
    merchantID  string
    endpoint    string
}

func (p *PaymentProcessor) processRefund(transactionID string, amount float64) error {
    client := &http.Client{}
    // Secret internal endpoint
    req, _ := http.NewRequest("POST", "https://10.0.0.42:8443/internal/refund", nil)
    req.Header.Set("Authorization", "Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxMjM0NTY3ODkwIn0.dozjgNryP4J3jVmNHl0w5N")
    req.Header.Set("X-Api-Key", API_KEY)
    resp, err := client.Do(req)
    if err != nil {
        return err
    }
    defer resp.Body.Close()
    return nil
}`,
  rust: `use std::collections::HashMap;

const AWS_ACCESS_KEY: &str = "AKIAIOSFODNN7EXAMPLE";
const DB_PASSWORD: &str = "password = \"my_super_secret_db_pass\"";

struct UserRepository {
    connection_string: String,
    cache: HashMap<String, UserProfile>,
}

impl UserRepository {
    fn new() -> Self {
        Self {
            connection_string: "mongodb://admin:secretPass@10.0.0.100:27017/users".to_string(),
            cache: HashMap::new(),
        }
    }

    fn calculate_risk_score(&self, transaction: &Transaction) -> f64 {
        let base_score = transaction.amount / 1000.0;
        let velocity = self.get_transaction_velocity(transaction.user_id);
        base_score * velocity * 0.85
    }

    fn get_transaction_velocity(&self, user_id: u64) -> f64 {
        // Business logic: proprietary risk algorithm
        42.0
    }
}`,
  python: `import asyncio
import aiohttp

API_TOKEN = "ghp_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx"
DB_URL = "postgres://root:admin123@192.168.0.10/myapp"
SECRET_KEY = "secret = \"a1b2c3d4e5f6g7h8i9j0k1l2m3n4o5p6\""

class RevenueAnalyzer:
    def __init__(self, api_key: str):
        self.api_key = api_key
        self.email = "cto@startup-company.com"
    
    async def fetch_financial_data(self, quarter: int):
        async with aiohttp.ClientSession() as session:
            headers = {"Authorization": f"Bearer {API_TOKEN}"}
            async with session.get(f"https://10.0.0.5:3000/api/finance/q{quarter}", headers=headers) as resp:
                return await resp.json()
    
    def calculate_burn_rate(self, expenses: list[float], months: int) -> float:
        total = sum(expenses)
        return total / months`,
};

const LANGUAGES = ['go', 'rust', 'python', 'javascript', 'typescript', 'c++', 'java', 'c'];

export default function Anonymizer() {
  const [code, setCode] = useState(SAMPLE_CODES.go);
  const [language, setLanguage] = useState('go');
  const [result, setResult] = useState<AnonymizeResult | null>(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');
  const [showOriginal, setShowOriginal] = useState(false);
  const [config, setConfig] = useState({ anonymize_names: true, redact_secrets: true, strip_comments: false });

  const handleAnonymize = async () => {
    setLoading(true);
    setError('');
    setResult(null);
    try {
      const res = await api.anonymize({ code, language, ...config });
      setResult(res);
    } catch (err: any) {
      setError(err.message || 'Anonymizer service unavailable');
    } finally {
      setLoading(false);
    }
  };

  const loadSample = (lang: string) => {
    setLanguage(lang);
    if (SAMPLE_CODES[lang]) setCode(SAMPLE_CODES[lang]);
  };

  return (
    <div className="anon-page">
      <div className="container">
        <div className="anon-header">
          <div className="anon-header-text">
            <h1 className="anon-title"><Shield size={28} /> The Anonymizer</h1>
            <p className="anon-subtitle">
              AST-powered code masking engine. Paste your code, and watch secrets vanish while structure stays intact.
            </p>
          </div>
        </div>

        {!result ? (
          <div className="anon-layout">
            {/* Input Form */}
            <div className="anon-panel" style={{ gridColumn: '1 / -1' }}>
              <div className="anon-panel-header">
                <h3><Code2 size={18} /> Source Code</h3>
                <div className="anon-lang-select">
                  <select value={language} onChange={e => loadSample(e.target.value)} className="input" style={{ width: 'auto', padding: '6px 12px' }}>
                    {LANGUAGES.map(l => <option key={l} value={l}>{l.toUpperCase()}</option>)}
                  </select>
                </div>
              </div>
              <textarea
                className="anon-editor"
                value={code}
                onChange={e => setCode(e.target.value)}
                spellCheck={false}
                placeholder="Paste your code here..."
              />
              <div className="anon-config">
                <label className="anon-toggle">
                  <input type="checkbox" checked={config.redact_secrets} onChange={e => setConfig({ ...config, redact_secrets: e.target.checked })} />
                  <span className="toggle-label">🔒 Redact Secrets</span>
                </label>
                <label className="anon-toggle">
                  <input type="checkbox" checked={config.anonymize_names} onChange={e => setConfig({ ...config, anonymize_names: e.target.checked })} />
                  <span className="toggle-label">🎭 Anonymize Names</span>
                </label>
                <label className="anon-toggle">
                  <input type="checkbox" checked={config.strip_comments} onChange={e => setConfig({ ...config, strip_comments: e.target.checked })} />
                  <span className="toggle-label">💬 Strip Comments</span>
                </label>
              </div>

              {error && (
                <div className="anon-error">
                  <AlertTriangle size={16} /> {error}
                </div>
              )}

              <button className="btn btn-primary btn-lg anon-run-btn" onClick={handleAnonymize} disabled={loading || !code.trim()}>
                <Zap size={18} /> {loading ? 'Anonymizing...' : 'Anonymize Code'}
              </button>
            </div>
          </div>
        ) : (
          <div className="anon-results animate-fade-in">
            <div className="anon-results-header">
              <button className="btn btn-ghost" onClick={() => setResult(null)}>
                &larr; Back to Editor
              </button>
              <button className="btn btn-primary" onClick={() => navigator.clipboard.writeText(result.anonymized_code)}>
                <CheckCircle size={16} /> Copy Anonymized
              </button>
            </div>

            <div className="anon-diff-layout">
              {/* Left: Original */}
              <div className="anon-panel">
                <div className="anon-panel-header">
                  <h3><Eye size={18} /> Original Code</h3>
                </div>
                <div className="anon-diff-content">
                  {code.split('\n').map((line, i) => {
                    const anonLine = result.anonymized_code.split('\n')[i] ?? '';
                    const changed = line !== anonLine;
                    return (
                      <div key={i} className={`diff-line ${changed ? 'diff-removed' : ''}`}>
                        <span className="diff-ln">{i + 1}</span>
                        <span className="diff-code">{line || ' '}</span>
                      </div>
                    );
                  })}
                </div>
              </div>

              {/* Right: Anonymized */}
              <div className="anon-panel">
                <div className="anon-panel-header">
                  <h3><Shield size={18} /> Anonymized Code</h3>
                </div>
                <div className="anon-diff-content">
                  {result.anonymized_code.split('\n').map((line, i) => {
                    const origLine = code.split('\n')[i] ?? '';
                    const changed = line !== origLine;
                    return (
                      <div key={i} className={`diff-line ${changed ? 'diff-added' : ''}`}>
                        <span className="diff-ln">{i + 1}</span>
                        <span className="diff-code">{line || ' '}</span>
                      </div>
                    );
                  })}
                </div>
              </div>
            </div>

            <div className="anon-stats glass-card" style={{ marginTop: 20 }}>
              <div className="anon-stat-item">
                <span className="anon-stat-icon">🔒</span>
                <span className="anon-stat-value">{result.secrets_redacted}</span>
                <span className="anon-stat-label">Secrets Redacted</span>
              </div>
              <div className="anon-stat-item">
                <span className="anon-stat-icon">🎭</span>
                <span className="anon-stat-value">{result.identifiers_anonymized}</span>
                <span className="anon-stat-label">Names Anonymized</span>
              </div>
              {result.ast_summary && (
                <>
                  <div className="anon-stat-item">
                    <span className="anon-stat-icon">ƒ</span>
                    <span className="anon-stat-value">{result.ast_summary.functions}</span>
                    <span className="anon-stat-label">Functions</span>
                  </div>
                  <div className="anon-stat-item">
                    <span className="anon-stat-icon">T</span>
                    <span className="anon-stat-value">{result.ast_summary.types}</span>
                    <span className="anon-stat-label">Types</span>
                  </div>
                  <div className="anon-stat-item">
                    <span className="anon-stat-icon">V</span>
                    <span className="anon-stat-value">{result.ast_summary.variables}</span>
                    <span className="anon-stat-label">Variables</span>
                  </div>
                </>
              )}
            </div>

            {result.secret_categories.length > 0 && (
              <div className="anon-categories glass-card" style={{ marginTop: 20 }}>
                <h4>Detected Secret Types:</h4>
                <div className="anon-category-tags">
                  {result.secret_categories.map(c => (
                    <span key={c} className="badge badge-warning">{c.replace(/_/g, ' ')}</span>
                  ))}
                </div>
              </div>
            )}
          </div>
        )}
      </div>
    </div>
  );
}
