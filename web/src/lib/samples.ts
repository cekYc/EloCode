// Example code with made-up secrets, for trying out the anonymizer.
export const SAMPLES: Record<string, string> = {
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
