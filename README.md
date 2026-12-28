# 🏆 EloCode — Privacy-First Competitive Code Review & Debugging Platform

[![Go Version](https://img.shields.io/badge/Go-1.26+-00ADD8?style=for-the-badge&logo=go)](https://golang.org)
[![Rust Version](https://img.shields.io/badge/Rust-1.85+-F74C00?style=for-the-badge&logo=rust)](https://www.rust-lang.org)
[![React Version](https://img.shields.io/badge/React%2019%20%2B%20Vite-61DAFB?style=for-the-badge&logo=react)](https://react.dev)
[![PostgreSQL](https://img.shields.io/badge/PostgreSQL%2016-336791?style=for-the-badge&logo=postgresql)](https://www.postgresql.org)
[![License](https://img.shields.io/badge/License-MIT-green?style=for-the-badge)](LICENSE)

**EloCode** is a code review platform for code you cannot show to everyone. Secrets and your own names are masked before anyone else sees a question, and each question is offered to an online reviewer whose rating in that language fits its difficulty. Solving questions earns bounties and raises your rating.

---

## 🏗️ Architectural Overview & Data Flow

```mermaid
graph TD
    subgraph Developer Workspace [Developer Workspace / CLI]
        CLI[EloCode Terminal CLI<br/>elocode fix / push]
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

## 🌟 What It Does

* **Anonymizer (Rust).** Redacts keys, tokens, passwords, connection strings, private keys and addresses, and renames the functions, types and variables you declare. Works for Go, Rust, Python, JavaScript, TypeScript, C, C++ and Java. Only the secret value is replaced, so quotes and operators stay valid. Loopback and `example.com` addresses are kept; credentials are always redacted, also in tests.
* **Matchmaking.** Ratings are kept per language. An open question goes to the best fitting expert who is online, and back in line if they leave.
* **Shared editor.** Everyone looking at a question can edit the masked code together and see who is there.
* **Running code (off by default).** Runs a snippet with time and output limits and redacts its output. See the warning below.
* **CLI.** `elocode push` shares part of a file. `elocode fix --apply` waits for the solution you accept, translates masked names back, and writes it to your file after making a backup.
* **Fair ratings.** The server rates the difficulty, repeated wins between the same two people are worth less, and everyone has one vote per answer.

### Known limits

* Masking matches declarations with regular expressions. Function parameters, struct fields and names from other files keep their names, and imported packages may be renamed. **Always check the preview before you post.**
* Submitted programs run as the user that started the server, **without a container**. Keep `SANDBOX_ENABLED` off on any server that strangers can sign up to.
* The season reset and the super pool multiplier exist as functions (`internal/matchmaker`) but nothing calls them yet. Redis Streams are written to, not read.

---

## 🛠️ Structure

```
anonymizer/   Rust service: secret rules, renaming, HTTP API
backend/      Go API
  cmd/server/     start-up and wiring
  internal/api/       HTTP and WebSocket handlers
  internal/database/  PostgreSQL and in-memory stores; shared rules in rules.go
  internal/queue/     matchmaking
  internal/ws/        live events and shared rooms
  internal/sandbox/   running code
  migrations/         SQL files, applied on every start
cli/          Go command line client
web/          React app
  src/pages/  src/components/  src/hooks/  src/lib/
  src/styles/tokens.css   all colors, for the light and dark theme
```

---

## 🚀 Getting Started

Run each part in its own terminal. Without a database the backend starts with demo data and forgets everything when it stops.

```bash
cd anonymizer && cargo run        # http://localhost:8090, needed to post questions
cd backend && go run ./cmd/server # http://localhost:8080
cd web && npm install && npm run dev # http://localhost:5173
```

Or start the backend with PostgreSQL and Redis in Docker, and only the web app by hand:

```bash
cp .env.example .env   # then set JWT_SECRET
docker compose up -d --build
```

All settings are described in [.env.example](.env.example). To build the CLI:

```bash
cd cli && go build -o elocode.exe .
./elocode.exe login
./elocode.exe push your_file.go --lines 10-40 --dry-run
```

### Tests

```bash
cd anonymizer && cargo test
cd backend && go test ./...
cd cli && go test ./...
cd web && npm run build
```

The storage tests also run against PostgreSQL when `TEST_DATABASE_URL` is set. They **empty that database**, so never point it at real data.

---

## 📝 License & Contribution
Distributed under the **MIT License**.
