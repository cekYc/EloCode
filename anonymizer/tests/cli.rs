//! Runs the real `elocode-mask` program in a temporary project.
#![cfg(feature = "cli")]

use std::fs;
use std::io::Write;
use std::path::PathBuf;
use std::process::{Command, Stdio};

struct Project(PathBuf);

impl Project {
    fn new(name: &str) -> Self {
        let folder = std::env::temp_dir().join(format!("elocode-mask-{name}-{}", std::process::id()));
        let _ = fs::remove_dir_all(&folder);
        // `.elocode` marks the project, so nothing outside of the folder is touched.
        fs::create_dir_all(folder.join(".elocode")).unwrap();
        Self(folder)
    }

    fn write(&self, name: &str, text: &str) {
        fs::write(self.0.join(name), text).unwrap();
    }

    /// Returns standard output, standard error and whether it succeeded.
    fn run(&self, args: &[&str], input: &str) -> (String, String, bool) {
        let mut child = Command::new(env!("CARGO_BIN_EXE_elocode-mask"))
            .args(args)
            .current_dir(&self.0)
            .stdin(Stdio::piped())
            .stdout(Stdio::piped())
            .stderr(Stdio::piped())
            .spawn()
            .unwrap();
        child.stdin.take().unwrap().write_all(input.as_bytes()).unwrap();
        let output = child.wait_with_output().unwrap();
        let text = |bytes| String::from_utf8(bytes).unwrap();
        (text(output.stdout), text(output.stderr), output.status.success())
    }
}

impl Drop for Project {
    fn drop(&mut self) {
        let _ = fs::remove_dir_all(&self.0);
    }
}

#[test]
fn an_answer_gets_the_original_names_back() {
    let project = Project::new("restore");
    project.write("refund.go", "package shop\n\nfunc refundOrder(orderTotal int) int {\n\treturn orderTotal\n}\n");

    let (masked, _, ok) = project.run(&["mask", "refund.go"], "");
    assert!(ok);
    assert!(masked.contains("func func_1(arg_1 int) int"), "{masked}");

    // The note for the AI must not contain anything that looks like a name to restore.
    let (with_note, _, _) = project.run(&["mask", "refund.go", "--note"], "");
    assert!(with_note.starts_with("Some names") && with_note.ends_with(&masked), "{with_note}");
    let (restored, notes, _) = project.run(&["restore"], &with_note);
    assert!(restored.starts_with(with_note.lines().next().unwrap()) && !notes.contains("Not one"), "{restored}{notes}");

    let answer = "Rename func_1 and return arg_1 * 2. Also see func_9.";
    let (restored, notes, ok) = project.run(&["restore"], answer);
    assert!(ok);
    assert_eq!(restored, "Rename refundOrder and return orderTotal * 2. Also see func_9.");
    assert!(notes.contains("func_9"), "{notes}");
}

#[test]
fn names_stay_the_same_across_files() {
    let project = Project::new("files");
    project.write("a.py", "def refund_order(order_total):\n    return order_total\n");
    project.write("b.py", "from a import refund_order\nprint(refund_order(5))\n");
    project.run(&["mask", "a.py"], "");
    let (masked, _, _) = project.run(&["mask", "b.py"], "");
    assert!(masked.contains("print(func_1(5))"), "{masked}");
}

#[test]
fn learning_finds_names_of_other_files() {
    let project = Project::new("learn");
    project.write("use.go", "package shop\n\nfunc settleAll(s *Store) { s.Ledger.Settle() }\n");
    project.write("store.go", "package shop\n\ntype Store struct{ Ledger *Book }\n\ntype Book struct{}\n\nfunc (b *Book) Settle() {}\n");
    let (_, notes, ok) = project.run(&["learn"], "");
    assert!(ok && notes.contains("Read 2 file(s)"), "{notes}");
    let (masked, notes, _) = project.run(&["mask", "use.go"], "");
    assert!(!masked.contains("Ledger") && !masked.contains("Settle"), "{masked}");
    assert!(!notes.contains("Still readable"), "{notes}");
}

#[test]
fn only_words_leaves_other_names_and_remembers_the_words() {
    let project = Project::new("words");
    project.write("a.ts", "export const refundAcmeOrder = (id: string) => fetch('https://api.acme.com/' + id);\n");
    let (masked, _, _) = project.run(&["mask", "a.ts", "--only-words", "--words", "acme"], "");
    assert_eq!(masked, "export const refundOrg1Order = (id: string) => fetch('https://api.org1.com/' + id);\n");
    let (masked, _, _) = project.run(&["mask", "--lang", "ts", "--only-words"], "acmeTotal");
    assert_eq!(masked, "org1Total");
}

#[test]
fn mistakes_are_explained() {
    let project = Project::new("mistakes");
    for (args, expected) in [
        (vec!["restore"], "mask a file in this project first"),
        (vec!["mask"], "--lang"),
        (vec!["mask", "missing.go"], "cannot read missing.go"),
        (vec!["mask", "--lang", "go", "--only-words"], "--words"),
    ] {
        let (output, error, ok) = project.run(&args, "x");
        assert!(!ok && output.is_empty(), "{args:?}");
        assert!(error.contains(expected), "{args:?}: {error}");
    }
}

#[test]
fn the_list_of_names_is_kept_out_of_git() {
    let project = Project::new("git");
    project.run(&["mask", "--lang", "go"], "func refundOrder() {}");
    assert_eq!(fs::read_to_string(project.0.join(".elocode/.gitignore")).unwrap(), "*\n");
    assert!(fs::read_to_string(project.0.join(".elocode/names.json")).unwrap().contains("refundOrder"));
}
