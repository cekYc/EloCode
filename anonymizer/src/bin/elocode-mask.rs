//! Masks code on this computer before you give it to an AI, and turns the answer back
//! into your own names. It never uses the network.

use clap::{Args, Parser, Subcommand};
use elocode_anonymizer::language::Language;
use elocode_anonymizer::names::NameMapping;
use elocode_anonymizer::restore::restore;
use elocode_anonymizer::{anonymize, AnonymizeConfig};
use serde::{Deserialize, Serialize};
use std::collections::HashSet;
use std::error::Error;
use std::io::{Read, Write};
use std::path::{Path, PathBuf};
use std::{env, fs, io, process};

type Result<T> = std::result::Result<T, Box<dyn Error>>;

#[derive(Parser)]
#[command(name = "elocode-mask", version, about = "Mask code before an AI sees it, and restore the answer. Works offline.")]
struct Cli {
    #[command(subcommand)]
    command: Command,
}

#[derive(Subcommand)]
enum Command {
    /// Replace secrets and your own names
    Mask(MaskArgs),
    /// Put your own names back into an answer
    Restore(RestoreArgs),
    /// Read all code in a folder first, so that names from other files are recognised
    Learn {
        /// The folder to read
        #[arg(default_value = ".")]
        folder: PathBuf,
    },
    /// List which name stands for what in this project
    Names,
}

#[derive(Args)]
struct MaskArgs {
    /// The file to mask. Without it, the code is read from standard input
    file: Option<PathBuf>,
    /// Read the code from the clipboard
    #[arg(long, conflicts_with = "file")]
    paste: bool,
    /// Put the result on the clipboard instead of printing it
    #[arg(long)]
    copy: bool,
    /// The language, when it cannot be told from the file name
    #[arg(long)]
    lang: Option<String>,
    /// Only these lines, such as 10-40
    #[arg(long, value_parser = parse_lines)]
    lines: Option<(usize, usize)>,
    /// Words to hide inside names and texts too, such as your company. Remembered for this project
    #[arg(long, value_delimiter = ',')]
    words: Vec<String>,
    /// Hide only secrets and --words, and leave all other names readable. The AI understands
    /// more, but your names show what the code is about
    #[arg(long)]
    only_words: bool,
    /// Names to hide that would stay readable
    #[arg(long, value_delimiter = ',')]
    hide: Vec<String>,
    /// Names to leave readable
    #[arg(long, value_delimiter = ',')]
    keep: Vec<String>,
    /// Remove comments
    #[arg(long)]
    no_comments: bool,
    /// Start with a line that tells the AI to keep the replaced names as they are
    #[arg(long)]
    note: bool,
}

#[derive(Args)]
struct RestoreArgs {
    /// The file with the answer. Without it, standard input is read
    file: Option<PathBuf>,
    /// Read the answer from the clipboard
    #[arg(long, conflicts_with = "file")]
    paste: bool,
    /// Put the result on the clipboard instead of printing it
    #[arg(long)]
    copy: bool,
}

fn main() {
    let result = match Cli::parse().command {
        Command::Mask(args) => mask(args),
        Command::Restore(args) => restore_answer(args),
        Command::Learn { folder } => learn(&folder),
        Command::Names => list_names(),
    };
    if let Err(error) = result {
        eprintln!("error: {error}");
        process::exit(1);
    }
}

/// Without this, an AI may "improve" the placeholders, and they cannot be restored.
/// web/src/pages/MaskCode.tsx uses the same text.
const NOTE: &str = "Some names in this code were replaced with placeholders such as func_N, Type_N or OrgN. \
    Keep them exactly as they are in your answer.\n\n";

fn mask(args: MaskArgs) -> Result<()> {
    let mut project = Project::open()?;
    for word in args.words {
        if !project.words.contains(&word) {
            project.words.push(word);
        }
    }
    if args.only_words && project.words.is_empty() {
        return Err("--only-words needs words to hide, for example --words acme,falcon".into());
    }

    let mut code = read_input(args.file.as_deref(), args.paste)?;
    if let Some((from, to)) = args.lines {
        code = code.lines().skip(from - 1).take(to - from + 1).map(|line| format!("{line}\n")).collect();
        if code.is_empty() {
            return Err(format!("there is nothing in lines {from}-{to}").into());
        }
    }
    let language = match (&args.lang, &args.file) {
        (Some(name), _) => Some(Language::from_name(name).ok_or_else(|| format!("{name} is not supported"))?),
        (None, Some(file)) => Language::from_path(file),
        (None, None) => return Err("say which language this is, for example --lang go".into()),
    };

    let config = AnonymizeConfig {
        anonymize_names: !args.only_words,
        strip_comments: args.no_comments,
        include_mappings: true,
        keep_names: args.keep,
        hide_names: args.hide,
        hide_words: project.words.clone(),
        known_names: project.names.clone(),
        ..AnonymizeConfig::default()
    };
    let result = anonymize(&code, language.map_or("text", Language::name), &config)?;
    project.add(&result.name_mappings);
    // First the names, then the code: without them the answer cannot be restored.
    project.save()?;
    let note = if args.note { NOTE } else { "" };
    write_output(&format!("{note}{}", result.anonymized_code), args.copy)?;

    eprintln!("{} secret(s) and {} name(s) replaced.", result.secrets_redacted, result.identifiers_anonymized);
    if language.is_none() {
        eprintln!("The language is not supported, so only secrets, --words and --hide were replaced.");
    }
    if !result.visible_names.is_empty() {
        eprintln!("Still readable: {}\nIf any of these are yours, add --hide name1,name2", result.visible_names.join(", "));
    }
    if project.words.is_empty() {
        eprintln!("Tip: --words yourcompany also hides that word inside texts and longer names.");
    }
    Ok(())
}

fn restore_answer(args: RestoreArgs) -> Result<()> {
    let project = Project::open()?;
    if !project.file.exists() {
        return Err(format!("no names are saved in {}; mask a file in this project first", project.file.display()).into());
    }
    let answer = read_input(args.file.as_deref(), args.paste)?;
    let restored = restore(&answer, &project.names);
    write_output(&restored.text, args.copy)?;

    if !restored.unknown.is_empty() {
        eprintln!("Not one of your names, so left as it is: {}", restored.unknown.join(", "));
    }
    if restored.text.contains("REDACTED") || restored.text.contains("user:pass@host") {
        eprintln!("The answer contains placeholders for secrets. Put your real values back yourself.");
    }
    Ok(())
}

fn learn(folder: &Path) -> Result<()> {
    let mut project = Project::open()?;
    let before = project.names.len();
    let (mut read, mut skipped) = (0, 0);
    for file in source_files(folder)? {
        let (Some(language), Ok(code)) = (Language::from_path(&file), fs::read_to_string(&file)) else { continue };
        if code.len() > MAX_LEARNED_FILE {
            skipped += 1;
            continue;
        }
        let config = AnonymizeConfig {
            include_mappings: true,
            known_names: project.names.clone(),
            ..AnonymizeConfig::default()
        };
        match anonymize(&code, language.name(), &config) {
            Ok(result) => {
                project.add(&result.name_mappings);
                read += 1;
            }
            Err(_) => skipped += 1,
        }
    }
    project.save()?;
    eprintln!("Read {read} file(s) and learned {} new name(s).", project.names.len() - before);
    if skipped > 0 {
        eprintln!("Skipped {skipped} file(s) that are too large or too complex.");
    }
    Ok(())
}

/// Generated code is large and says little about the project.
const MAX_LEARNED_FILE: usize = 500_000;

/// What git tracks or would track, or else everything outside of the usual folders
/// for dependencies and build results.
fn source_files(folder: &Path) -> Result<Vec<PathBuf>> {
    let git = process::Command::new("git")
        .args(["ls-files", "-z", "--cached", "--others", "--exclude-standard"])
        .current_dir(folder)
        .output();
    if let Ok(output) = git
        && output.status.success()
    {
        let list = String::from_utf8_lossy(&output.stdout).into_owned();
        return Ok(list.split('\0').filter(|f| !f.is_empty()).map(|f| folder.join(f)).collect());
    }

    const SKIPPED: [&str; 6] = ["node_modules", "target", "vendor", "dist", "build", "venv"];
    let mut files = Vec::new();
    let mut folders = vec![folder.to_path_buf()];
    while let Some(folder) = folders.pop() {
        for entry in fs::read_dir(&folder).map_err(|e| format!("cannot read {}: {e}", folder.display()))? {
            let entry = entry?;
            let name = entry.file_name().to_string_lossy().into_owned();
            let kind = entry.file_type()?; // does not follow links, so there are no loops
            if kind.is_file() {
                files.push(entry.path());
            } else if kind.is_dir() && !name.starts_with('.') && !SKIPPED.contains(&name.as_str()) {
                folders.push(entry.path());
            }
        }
    }
    files.sort();
    Ok(files)
}

fn list_names() -> Result<()> {
    let project = Project::open()?;
    if !project.words.is_empty() {
        println!("Words always hidden: {}\n", project.words.join(", "));
    }
    for NameMapping { original, anonymized } in &project.names {
        println!("{anonymized:<14} {original}");
    }
    Ok(())
}

/// What is remembered between runs, so that a name gets the same replacement in every
/// file and an answer can be restored later.
#[derive(Default, Serialize, Deserialize)]
struct Project {
    #[serde(skip)]
    file: PathBuf,
    #[serde(default)]
    words: Vec<String>,
    #[serde(default)]
    names: Vec<NameMapping>,
}

impl Project {
    /// Uses the folder that holds `.elocode` or `.git`, or else the current one.
    fn open() -> Result<Self> {
        let here = env::current_dir()?;
        let root = here.ancestors().find(|dir| dir.join(".elocode").is_dir() && !is_home(dir) || dir.join(".git").exists());
        let file = root.unwrap_or(&here).join(".elocode").join("names.json");
        let saved = match fs::read_to_string(&file) {
            Ok(text) => serde_json::from_str(&text).map_err(|e| format!("cannot read {}: {e}", file.display()))?,
            Err(error) if error.kind() == io::ErrorKind::NotFound => Self::default(),
            Err(error) => return Err(format!("cannot read {}: {error}", file.display()).into()),
        };
        Ok(Self { file, ..saved })
    }

    fn add(&mut self, names: &[NameMapping]) {
        let known: HashSet<&String> = self.names.iter().map(|n| &n.original).collect();
        let new: Vec<_> = names.iter().filter(|n| !known.contains(&n.original)).cloned().collect();
        self.names.extend(new);
    }

    fn save(&self) -> Result<()> {
        let folder = self.file.parent().expect("the file is in .elocode");
        fs::create_dir_all(folder)?;
        // The list undoes the masking, so it must not end up in a repository.
        fs::write(folder.join(".gitignore"), "*\n")?;
        let unfinished = self.file.with_extension("tmp");
        fs::write(&unfinished, serde_json::to_string_pretty(self)?)?;
        fs::rename(&unfinished, &self.file)?;
        Ok(())
    }
}

/// `~/.elocode` holds the login of the `elocode` command and is not a project.
fn is_home(dir: &Path) -> bool {
    env::home_dir().is_some_and(|home| home == dir)
}

fn read_input(file: Option<&Path>, paste: bool) -> Result<String> {
    if paste {
        return Ok(arboard::Clipboard::new()?.get_text()?);
    }
    let Some(file) = file else {
        let mut text = String::new();
        io::stdin().read_to_string(&mut text)?;
        return Ok(text);
    };
    fs::read_to_string(file).map_err(|e| format!("cannot read {}: {e}", file.display()).into())
}

fn write_output(text: &str, copy: bool) -> Result<()> {
    if copy {
        arboard::Clipboard::new()?.set_text(text)?;
        eprintln!("Copied to the clipboard.");
    } else {
        io::stdout().write_all(text.as_bytes())?;
    }
    Ok(())
}

fn parse_lines(text: &str) -> std::result::Result<(usize, usize), String> {
    let (from, to) = text.split_once('-').unwrap_or((text, text));
    match (from.trim().parse(), to.trim().parse()) {
        (Ok(from), Ok(to)) if 0 < from && from <= to => Ok((from, to)),
        _ => Err("write it like 10-40".into()),
    }
}
