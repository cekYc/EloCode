use super::*;

fn mask_with(lang: Language, code: &str, choices: &Choices) -> Masked {
    mask_names(code, lang, choices, &[], &[]).unwrap()
}

fn mask(lang: Language, code: &str) -> String {
    mask_with(lang, code, &Choices::default()).code
}

/// Checks pairs of input and expected output.
fn check(lang: Language, cases: &[(&str, &str)]) {
    for (code, expected) in cases {
        assert_eq!(&mask(lang, code), expected, "input: {code}");
    }
}

/// What the CLI does with a reviewer's answer.
fn restore(masked: &Masked, code: &str) -> String {
    let originals: HashMap<&str, &str> =
        masked.mappings.iter().map(|m| (m.anonymized.as_str(), m.original.as_str())).collect();
    let mut result = String::new();
    let mut rest = code;
    while let Some(first) = rest.chars().next() {
        let same = |c| is_name_char(c) == is_name_char(first);
        let (word, tail) = rest.split_at(rest.find(|c| !same(c)).unwrap_or(rest.len()));
        result.push_str(originals.get(word).unwrap_or(&word));
        rest = tail;
    }
    result
}

/// One realistic file per language.
const FILES: [(Language, &str); 8] = [
    (Language::Go, include_str!("../../tests/fixtures/names/refund.go")),
    (Language::Python, include_str!("../../tests/fixtures/names/refund.py")),
    (Language::TypeScript, include_str!("../../tests/fixtures/names/refund.ts")),
    (Language::JavaScript, include_str!("../../tests/fixtures/names/refund.jsx")),
    (Language::Rust, include_str!("../../tests/fixtures/names/refund.rs")),
    (Language::Java, include_str!("../../tests/fixtures/names/refund.java")),
    (Language::C, include_str!("../../tests/fixtures/names/refund.c")),
    (Language::Cpp, include_str!("../../tests/fixtures/names/refund.cpp")),
];

#[test]
fn no_own_name_survives_unreported() {
    // Every name in the fixtures that belongs to the made-up company contains one of these.
    const OWN: [&str; 9] =
        ["refund", "merchant", "acme", "ledger", "settle", "amount", "chargeback", "budget", "gateway"];

    for (lang, code) in FILES {
        let masked = mask_with(lang, code, &Choices::default());
        for word in masked.code.split(|c: char| !is_name_char(c)) {
            let own = OWN.iter().any(|own| word.to_lowercase().contains(own));
            // Single words are left in strings and comments, where they read as prose.
            let prose = !word.contains('_') && !word.chars().skip(1).any(char::is_uppercase);
            let reported = masked.visible.iter().any(|v| v.contains(word));
            assert!(!own || prose || reported, "{lang:?}: {word} is readable but not reported\n{}", masked.code);
        }
    }
}

#[test]
fn masked_code_still_parses() {
    for (lang, code) in FILES {
        assert!(!lang.parse(code).unwrap().root_node().has_error(), "{lang:?} fixture must be valid");
        let masked = mask(lang, code);
        assert!(!lang.parse(&masked).unwrap().root_node().has_error(), "{lang:?}:\n{masked}");
    }
}

#[test]
fn mappings_restore_the_original() {
    for (lang, code) in FILES {
        let masked = mask_with(lang, code, &Choices::default());
        assert_eq!(restore(&masked, &masked.code), code, "{lang:?}");
    }
}

#[test]
fn masking_masked_code_again_changes_only_numbers() {
    for (lang, code) in FILES {
        let once = mask_with(lang, code, &Choices::default());
        let twice = mask_with(lang, &once.code, &Choices::default());
        assert_eq!(once.mappings.len(), twice.mappings.len(), "{lang:?}\n{}\n{}", once.code, twice.code);
    }
}

#[test]
fn parameters_and_fields_are_masked() {
    check(Language::Go, &[(
        "func pay(riskScore int) { s := Order{TaxRate: riskScore}; use(s.TaxRate) }",
        "func func_1(arg_1 int) { s := Type_1{Field_1: arg_1}; func_2(s.Field_1) }",
    )]);
    check(Language::Python, &[(
        "def pay(risk_score, *, tax_rate=1):\n    return risk_score * tax_rate\npay(1, tax_rate=2)",
        "def func_1(arg_1, *, arg_2=1):\n    return arg_1 * arg_2\nfunc_1(1, arg_2=2)",
    )]);
    check(Language::Rust, &[(
        "struct Order { tax_rate: u8 } fn pay(order: &Order) -> u8 { let Order { tax_rate } = order; *tax_rate }",
        "struct Type_1 { field_1: u8 } fn func_1(arg_1: &Type_1) -> u8 { let Type_1 { field_1 } = arg_1; *field_1 }",
    )]);
    check(Language::Java, &[(
        "class Order { int taxRate; void pay(Order shop) { shop.taxRate = 1; } }",
        "class Type_1 { int field_1; void func_1(Type_1 arg_1) { arg_1.field_1 = 1; } }",
    )]);
    check(Language::C, &[(
        "struct order { int tax_rate; }; int pay(struct order *shop) { return shop->tax_rate; }",
        "struct type_1 { int field_1; }; int func_1(struct type_1 *arg_1) { return arg_1->field_1; }",
    )]);
}

#[test]
fn names_from_other_files_are_masked() {
    check(Language::Go, &[
        ("x := chargeCustomer(id)", "x := func_1(id)"),
        ("func f(o MerchantOrder) { o.Settle() }", "func f(o Type_1) { o.Func_1() }"),
        ("func f(xs []Shop) { for _, s := range xs { s.TaxRate++ } }", "func f(arg_1 []Type_1) { for _, s := range arg_1 { s.Field_1++ } }"),
    ]);
    check(Language::Python, &[("x = charge_customer(id)", "x = func_1(id)")]);
    check(Language::Rust, &[("fn f(o: MerchantOrder) { charge(RefundState::Settled) }", "fn f(o: Type_1) { func_1(Type_2::Variant_1) }")]);
}

#[test]
fn library_calls_stay_readable() {
    check(Language::Go, &[
        ("resp, err := http.Get(url)", "resp, err := http.Get(url)"),
        ("srv := &http.Server{ReadTimeout: 5}", "var_1 := &http.Server{ReadTimeout: 5}"),
    ]);
    check(Language::Python, &[
        ("import numpy as np\nx = np.linalg.norm(v, axis=0)", "import numpy as np\nx = np.linalg.norm(v, axis=0)"),
        ("import requests\nrequests.get(url, timeout=5, verify=False)", "import requests\nrequests.get(url, timeout=5, verify=False)"),
    ]);
    check(Language::JavaScript, &[
        ("const express = require('express'); express.static('x')", "const express = require('express'); express.static('x')"),
        ("fetch(url, { method: 'POST', headers })", "fetch(url, { method: 'POST', headers })"),
    ]);
    check(Language::Rust, &[(
        "use std::sync::mpsc::channel; let (a, b) = channel(); tokio::time::sleep(d).await;",
        "use std::sync::mpsc::channel; let (a, b) = channel(); tokio::time::sleep(d).await;",
    )]);
    check(Language::Cpp, &[("std::vector<int> v; v.push_back(1); glBegin(x);", "std::vector<int> v; v.push_back(1); glBegin(x);")]);
}

#[test]
fn own_modules_are_masked_and_known_ones_are_not() {
    check(Language::Go, &[
        ("import \"acme.com/core/billing\"\nvar x = billing.Charge()", "import \"path_1/pkg_1\"\nvar x = pkg_1.Func_1()"),
        ("import \"github.com/jackc/pgx/v5\"", "import \"github.com/jackc/pgx/v5\""),
    ]);
    check(Language::Python, &[
        ("from acme.billing import charge\ncharge()", "from pkg_1.pkg_2 import func_1\nfunc_1()"),
        ("import acme_tools as at\nat.run_all()", "import pkg_1 as pkg_2\npkg_2.func_1()"),
    ]);
    check(Language::TypeScript, &[
        ("import { charge } from '../billing/api';\ncharge();", "import { func_1 } from '../path_1';\nfunc_1();"),
        ("import React, { useState } from 'react';", "import React, { useState } from 'react';"),
    ]);
    check(Language::Rust, &[("use crate::billing::charge; fn f() { charge() }", "use crate::pkg_1::func_1; fn f() { func_1() }")]);
    check(Language::Java, &[
        ("package com.acme.billing;", "package com.pkg_1.pkg_2;"),
        ("import com.acme.Ledger;", "import com.pkg_1.Type_1;"),
        ("import java.util.concurrent.Phaser;", "import java.util.concurrent.Phaser;"),
    ]);
    check(Language::C, &[
        ("#include \"acme/ledger.h\"\n", "#include \"path_1.h\"\n"),
        ("#include <openssl/ssl.h>\n", "#include <openssl/ssl.h>\n"),
    ]);
}

#[test]
fn an_alias_of_a_library_does_not_hide_the_library() {
    check(Language::Python, &[("import requests as acme_http\nacme_http.get(url)", "import requests as pkg_1\npkg_1.get(url)")]);
    check(Language::Go, &[("import acmedb \"github.com/jackc/pgx/v5\"\nvar c = acmedb.ConnectConfig()", "import pkg_1 \"github.com/jackc/pgx/v5\"\nvar c = pkg_1.ConnectConfig()")]);
}

#[test]
fn shorthand_keeps_the_key_a_library_expects() {
    check(Language::Rust, &[(
        "use reqwest::Request; fn f(riskScore: u8) { let r = Request { riskScore }; }",
        "use reqwest::Request; fn f(arg_1: u8) { let r = Request { riskScore: arg_1 }; }",
    )]);
    check(Language::JavaScript, &[("const taxRate = 1; const row = { taxRate };", "const var_1 = 1; const row = { var_1 };")]);
}

#[test]
fn text_follows_the_code() {
    check(Language::Go, &[
        // The JSON key belongs to the field, whatever its spelling.
        ("type T struct { RiskScore int `json:\"risk_score,omitempty\"` }", "type T struct { Field_1 int `json:\"field_1,omitempty\"` }"),
        // Compound names are replaced in comments, ordinary words are not.
        ("// chargeOrder handles an order\nfunc chargeOrder(order int) {}", "// func_1 handles an order\nfunc func_1(arg_1 int) {}"),
    ]);
    check(Language::Python, &[
        ("merchant = row['merchant']", "var_1 = row['var_1']"),
        ("risk = 1\nprint(f'{risk:.2f}\\nrisk')", "var_1 = 1\nprint(f'{var_1:.2f}\\nrisk')"),
    ]);
    check(Language::Rust, &[("fn f(risk: u8) { println!(\"{risk} {risk:?}\") }", "fn f(arg_1: u8) { println!(\"{arg_1} {arg_1:?}\") }")]);
    check(Language::C, &[("#define TWICE(amount) ((amount) * 2)\n", "#define Func_1(arg_1) ((arg_1) * 2)\n")]);
}

#[test]
fn title_and_description_use_the_same_names() {
    let texts = ["chargeOrder fails".to_string(), "The order in `chargeOrder` is late, see `order`".to_string()];
    let masked = mask_names("func chargeOrder(order int) {}", Language::Go, &Choices::default(), &[], &texts).unwrap();
    assert_eq!(masked.texts, ["func_1 fails", "The order in `func_1` is late, see `arg_1`"]);
}

#[test]
fn doubtful_names_are_reported() {
    let code = "def f(client):\n    client.charge_customer()\n    client.get()\n    log('see https://api.acme.com/x and https://github.com/x')";
    let masked = mask_with(Language::Python, code, &Choices::default());
    assert_eq!(masked.visible, ["charge_customer", "api.acme.com"]);
}

#[test]
fn choices_override_the_rules() {
    let code = "import acme\ndef f(client):\n    client.charge()\n    return risk_score # Acme at api.acme.com\n";
    let choices = Choices {
        keep: vec!["risk_score".into()],
        hide: vec!["charge".into(), "acme".into(), "api.acme.com".into()],
    };
    let masked = mask_with(Language::Python, code, &choices);
    assert_eq!(
        masked.code,
        "import pkg_1\ndef f(client):\n    client.func_1()\n    return risk_score # Hidden_1 at hidden_2\n"
    );
    assert_eq!(masked.visible, [] as [&str; 0]);

    // Keeping an import path makes the module a library.
    let code = "import \"github.com/acme/tool\"\nvar x = tool.RunAll()";
    let keep = Choices { keep: vec!["github.com/acme".into()], hide: vec![] };
    assert_eq!(mask_with(Language::Go, code, &keep).code, code);
}

#[test]
fn methods_required_by_a_library_keep_their_name() {
    check(Language::Rust, &[(
        "impl std::fmt::LowerHex for Order { fn fmt_hex(&self) {} }",
        "impl std::fmt::LowerHex for Type_1 { fn fmt_hex(&self) {} }",
    )]);
    check(Language::Java, &[(
        "class Order extends Thread { @Override public void onSpinWait2() {} }",
        "class Type_1 extends Thread { @Override public void onSpinWait2() {} }",
    )]);
}

#[test]
fn incomplete_and_odd_input_is_handled() {
    for lang in Language::ALL {
        for code in ["", "\n", "(((", "}} else {", "şifre = değer", "\u{feff}x", "a.b.c.", "\"unclosed", "/* unclosed"] {
            mask(lang, code);
        }
    }
    assert_eq!(mask(Language::Python, "müşteri = 1\nprint(müşteri)"), "var_1 = 1\nprint(var_1)");
}

#[test]
fn summary_counts_declarations() {
    let summary = summarize("type T struct{}\nfunc f() { if x { if y { a := 1 } } }", Language::Go).unwrap();
    assert_eq!((summary.types, summary.functions, summary.variables), (1, 1, 1));
    assert_eq!((summary.max_depth, summary.cyclomatic_complexity), (3, 3));
}

#[test]
fn hostile_nesting_ends_quickly() {
    for lang in Language::ALL {
        for shape in ["(", "{", "[", ".a", "::a", "a(", "if(a)", "class A{", "\""] {
            // Either masked or refused; never a crash or an endless wait.
            let _ = mask_names(&format!("a{}", shape.repeat(700)), lang, &Choices::default(), &[], &[]);
        }
    }
}
