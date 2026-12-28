//! Mask a file from the command line: cargo run --example mask -- go < main.go
use elocode_anonymizer::{anonymize, AnonymizeConfig};
use std::io::Read;

fn main() {
    let language = std::env::args().nth(1).expect("usage: mask <language> < file");
    let mut code = String::new();
    std::io::stdin().read_to_string(&mut code).expect("input must be UTF-8");
    let result = anonymize(&code, &language, &AnonymizeConfig::default()).expect("code can be masked");
    print!("{}", result.anonymized_code);
    eprintln!("visible: {}", result.visible_names.join(", "));
}
