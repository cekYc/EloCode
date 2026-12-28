# 🏆 EloCode — Use AI on code you cannot share

[![Go Version](https://img.shields.io/badge/Go-1.26+-00ADD8?style=for-the-badge&logo=go)](https://golang.org)
[![Rust Version](https://img.shields.io/badge/Rust-1.95+-F74C00?style=for-the-badge&logo=rust)](https://www.rust-lang.org)
[![React Version](https://img.shields.io/badge/React%2019%20%2B%20Vite-61DAFB?style=for-the-badge&logo=react)](https://react.dev)
[![CI](https://img.shields.io/github/actions/workflow/status/cekYc/EloCode/ci.yml?branch=main&style=for-the-badge&label=CI)](https://github.com/cekYc/EloCode/actions/workflows/ci.yml)
[![License](https://img.shields.io/badge/License-MIT-green?style=for-the-badge)](LICENSE)

**EloCode** replaces the secrets and your own names in code before an AI sees it, and puts your names back into the answer. It reads the syntax tree, so library calls stay readable and masked code usually still compiles.

```go
func refundAcmeOrder(id int) error {                       func func_1(id int) error {
    dbUrl := "postgres://admin:Tr0ub4dor@10.4.2.17/acme"  →    var_1 := "driver://user:pass@host:port/db"
    conn, err := sql.Open("postgres", dbUrl)                   conn, err := sql.Open("postgres", var_1)
```

---

## 🚀 On your computer: `elocode-mask`

No server, no account, no network.

```bash
cargo install --path anonymizer --bin elocode-mask

elocode-mask learn                          # once per project: read all files, so names from other files are known
elocode-mask mask refund.go --note --copy   # paste this into any AI chat
elocode-mask restore --paste                # its answer, with your names
```

Without Rust: open the latest successful [CI run](https://github.com/cekYc/EloCode/actions/workflows/ci.yml) and download the program for Windows, Linux or macOS under "Artifacts" (needs a GitHub sign-in).

| Option of `mask` | What it does |
| --- | --- |
| `--words acme,falcon` | Also hides these words inside longer names, texts and addresses: `refundAcmeOrder` becomes `refundOrg1Order`. Remembered for the project. |
| `--only-words` | Hides only secrets and `--words`. The AI understands more, but your other names stay visible. |
| `--hide a,b` / `--keep a,b` | Hides or shows single names. |
| `--lines 10-40`, `--no-comments` | Shares less. |
| `--note` | Tells the AI to leave the placeholders alone. |

Names that might be yours but stayed readable are listed after every run. The list of names is kept in `.elocode/names.json` in your project. It undoes the masking, so it is ignored by git; do not share it.

**Which mode?** Studies find that AI models understand code less well when all names are replaced ([1](https://arxiv.org/pdf/2510.03178), [2](https://arxiv.org/html/2609.26102)). Use `--only-words` when only your company or product must stay secret, and full masking when the business logic must too.

### How well does it work?

Measured on 28 December 2026 by masking real open source code and compiling it again:

| Code | Still compiles after masking |
| --- | --- |
| 144 single-file Go packages, 31,693 lines | 133 (92%) |
| 24 single-file Rust crates, 16,671 lines | 21 (88%) |
| The 26 Go files of this backend, masked together after `learn` | all |

Every file without secrets came back byte for byte after `restore`. The other languages were only tried on small examples.

---

## 🌟 What it does

* **Secrets.** Redacts keys, tokens, passwords, connection strings, private keys and addresses. Only the secret value is replaced, so quotes and operators stay valid. Loopback and `example.com` addresses are kept; credentials are always redacted, also in tests.
* **Names.** Masks every name that does not come from the language or a known library: functions, parameters, fields, types, your own packages and import paths. The same names are replaced in strings, comments and JSON keys. Works for Go, Rust, Python, JavaScript, TypeScript, C, C++ and Java.
* **Restoring.** Turns text and code back into your names. In the web app this happens in the browser. Placeholders the AI made up are reported, not guessed.
* **Web app.** The same steps in the browser, with a list of names to hide or show with a click.
* **Ask a person.** When an AI is stuck too, share the masked code with an online developer whose rating in that language fits. Solving questions earns bounties. The `elocode` command does this from the terminal ([cli/README.md](cli/README.md)).
* **Running code (off by default).** Runs a snippet with time and output limits and redacts its output. See the warning below.

### Known limits

* **Masking is not anonymity.** The structure of the code stays the same, and someone who knows it can recognise it. Ordinary words in strings and comments stay unless you list them with `--words`. **Read the result before you share it.**
* It works on what you copy yourself. It does not watch coding agents such as Claude Code or Cursor, which read files on their own.
* Secrets cannot be restored. The answer contains placeholders where they belong.
* Methods and fields of values whose type is not visible in the code cannot be told apart from library ones. They are listed, not hidden. `learn` settles most of them.
* `--words` that are also part of library names, such as `data`, break the code.
* Libraries are recognised from word lists in `anonymizer/src/names/known`. An unknown one is masked like your own code; keep it readable with `--keep`.
* The web app sends code to its server for masking. It is not stored, but use `elocode-mask` for code that may not leave your computer.
* Submitted programs run as the user that started the server, **without a container**. Keep `SANDBOX_ENABLED` off on any server that strangers can sign up to.
* The season reset and the super pool multiplier exist as functions (`internal/matchmaker`) but nothing calls them yet. Redis Streams are written to, not read.

---

## 🛠️ Structure

```
anonymizer/   Rust: masking and restoring
  src/bin/elocode-mask.rs   local command line tool
  src/main.rs               HTTP service for the web app
  src/names/  src/words.rs  src/restore.rs  src/rules/
web/          React app
  src/pages/  src/components/  src/hooks/  src/lib/
  src/styles/tokens.css     all colors, for the light and dark theme
backend/      Go API: accounts, questions, matchmaking
  cmd/server/         start-up and wiring
  internal/api/       HTTP and WebSocket handlers
  internal/database/  PostgreSQL and in-memory stores; shared rules in rules.go
  internal/queue/     matchmaking
  internal/ws/        live events and shared rooms
  internal/sandbox/   running code
  migrations/         SQL files, applied on every start
cli/          Go command line client for asking a person
```

How a question to a person travels:

```mermaid
graph TD
    subgraph Developer Workspace [Developer Workspace / CLI]
        CLI[Terminal<br/>elocode fix / push]
        IDE[Local Files / IDE Studio]
    end

    subgraph Core Cloud Platform [EloCode Real-Time Core]
        API[Go Fiber API Gateway & WebSocket Hub]
        ANON[Rust Anonymizer]
        BOX[Code Runner & Output Redaction]
        DB[(PostgreSQL 16 ACID Storage / In-Memory Fallback)]
    end

    subgraph Expert Arena [Competitive Arena & Dashboard]
        WEB[React + Vite Collaborative Studio]
        REVIEWER[Online Experts]
    end

    CLI -->|1. Submit Buggy Code / Watch| API
    API -->|2. Scrub Secrets & Identifiers| ANON
    ANON -->|3. Return Anonymized Code| API
    API -->|4. Matchmake & Broadcast via WS| REVIEWER
    REVIEWER -->|5. Test Fixes in Real-Time| BOX
    BOX -->|6. Verified Solution & Output| API
    API -->|7. Auto-Patch Local File via CLI| IDE
```

---

## 💻 Running the web app

Run each part in its own terminal. Without a database the backend starts with demo data and forgets everything when it stops.

```bash
cd anonymizer && cargo run           # http://localhost:8090
cd backend && go run ./cmd/server    # http://localhost:8080
cd web && npm install && npm run dev # http://localhost:5173
```

Or start the backend with PostgreSQL and Redis in Docker, and only the web app by hand:

```bash
cp .env.example .env   # then set JWT_SECRET
docker compose up -d --build
```

All settings are described in [.env.example](.env.example). Signing in and creating accounts is limited to 10 tries a minute per address; behind a reverse proxy, set `TRUSTED_PROXIES`.

### Tests

Every push runs these on GitHub, together with the storage tests on PostgreSQL and the Docker setup.

```bash
cd anonymizer && cargo test
cd backend && go test ./...
cd cli && go test ./...
cd web && npm test && npm run build
```

The storage tests also run against PostgreSQL when `TEST_DATABASE_URL` is set. They **empty that database**, so never point it at real data.

---

## 📝 License
Distributed under the [MIT License](LICENSE).
