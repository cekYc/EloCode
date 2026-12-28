use std::{collections::HashMap, fmt::{self, Display}};
use crate::ledger::{self, Merchant, settle_all};
use acme_core::Audit as AcmeAudit;
use serde::Serialize;

const ACME_LIMIT: u32 = 3;

#[derive(Debug, Clone, Serialize)]
pub struct RefundOrder<'a> {
    pub amount_due: f64,
    merchant: &'a Merchant,
    totals: HashMap<String, f64>,
}

enum RefundState { Waiting, Settled { score: u8 }, Failed(String) }

impl Display for RefundOrder<'_> {
    fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result { write!(f, "{} due", self.amount_due) }
}

impl<'a> RefundOrder<'a> {
    pub fn charge_back(&mut self, merchant_code: &str, retry_budget: u32) -> Result<f64, LedgerError> {
        let RefundOrder { amount_due, totals: sums } = self;
        let mut refunded = 0.0;
        if let Some(found) = sums.get(merchant_code) { refunded += found; }
        for (idx, tries) in (0..retry_budget).enumerate() { println!("{idx} {tries} {}", merchant_code.len()); }
        let state = RefundState::Settled { score: 1 };
        match state {
            RefundState::Waiting => {}
            RefundState::Settled { score } if score > 1 => settle_all(score),
            RefundState::Failed(reason) => acme_log!("failed {reason} {}", self.merchant.name),
            _ => {}
        }
        let scaled: Vec<f64> = sums.values().map(|cents| cents * 100.0).collect();
        AcmeAudit::track(scaled.len(), ledger::VERSION);
        tokio::spawn(async move { notify_team(refunded).await });
        Ok(*amount_due + refunded)
    }
}
