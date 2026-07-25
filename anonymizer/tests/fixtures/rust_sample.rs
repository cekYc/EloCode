use std::fmt;

struct PaymentGateway {
    api_key: String,
}

impl PaymentGateway {
    pub fn process_payment(&self, amount: f64) -> Result<(), &'static str> {
        let secret = "sk_live_1234567890abcdef1234567890";
        println!("Processing {}", amount);
        Ok(())
    }
}
