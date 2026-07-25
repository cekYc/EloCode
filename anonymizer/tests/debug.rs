use elocode_anonymizer::rules::secrets::detect_secrets;

fn main() {
    let python = r#"import os

class Database:
    def __init__(self):
        self.conn_str = "DefaultEndpointsProtocol=https;AccountName=prodaccount;AccountKey=abc123xyz"
        self.ip = "172.16.0.5"
"#;
    println!("Python secrets: {:#?}", detect_secrets(python));
}
