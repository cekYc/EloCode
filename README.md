# 🏆 EloCode — Privacy-First Competitive Code Review & Debugging Platform

[![Go Version](https://img.shields.io/badge/Go-1.22+-00ADD8?style=for-the-badge&logo=go)](https://golang.org)
[![Rust Version](https://img.shields.io/badge/Rust-1.75+-F74C00?style=for-the-badge&logo=rust)](https://www.rust-lang.org)
[![React Version](https://img.shields.io/badge/React%2018%20%2B%20Vite-61DAFB?style=for-the-badge&logo=react)](https://react.dev)
[![PostgreSQL](https://img.shields.io/badge/PostgreSQL%2016-336791?style=for-the-badge&logo=postgresql)](https://www.postgresql.org)
[![License](https://img.shields.io/badge/License-MIT-green?style=for-the-badge)](LICENSE)

**EloCode** is a disruptive, privacy-first competitive code review, live collaborative debugging, and intelligent engineering matchmaking platform. Built specifically for enterprise developers and zero-trust engineering environments, EloCode breaks the historical deadlock between total repository exposure (GitHub) and contextless, untestable code snippets (Stack Overflow).

Using a high-performance **Rust AST Anonymizer Engine** powered by Tree-sitter and semantic tokenization, EloCode scrubs sensitive credentials (API keys, connection strings, internal IPs, proprietary identifiers) before code ever leaves the corporate boundary, while strictly preserving compilation validity and logic flow. Problems are routed instantly to peer developers based on their language-specific **Glicko-2 Elo Rating** over real-time WebSockets and automated zero-leak terminal workflows.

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
        ANON[Rust Actix AST Anonymizer & Leak Shield]
        BOX[Sandbox Execution & Log Scrubbing Engine]
        DB[(PostgreSQL 16 ACID Storage / In-Memory Fallback)]
    end

    subgraph Expert Arena [Competitive Arena & Dashboard]
        WEB[React + Vite Collaborative Studio]
        REVIEWER[Expert Reviewer Pool<br/>Diamond / Legend Tier]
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

## 🌟 Complete Phase Accomplishments & Feature Set

### 1. 🛡️ The Anonymizer (Rust AST Engine)
* **High-Speed Parsing & Tokenization:** Supports 8 main languages (Go, Rust, Python, JavaScript, TypeScript, C, C++, Java) using hybrid regex & optional Tree-sitter AST analysis.
* **Deep Secret Redaction:** Automates zero-leak interception of cloud keys (AWS, GCP, Azure, Docker Auth, Slack Tokens) and private network ranges (`10.x.x.x`, `172.16-31.x.x`).
* **Context-Aware Suppression:** Intelligently ignores test fixtures and mock values (`localhost`, `127.0.0.1`, `example.com`) to prevent false-positive redaction.

### 2. ⚡ Real-Time Matchmaking & WebSocket Collaborative Hub
* **Glicko-2 Elo Engine:** Dynamically calibrates developer volatility (K-factors between 10.0 and 64.0) per language. Concurrency deadlocks route exclusively to seniors (Diamond/Legend tiers); syntax fixes route to developing engineers.
* **Live Collaborative Studio:** Room-based WebSocket synchronization (`rooms[roomID][userID]`) allows interactive pair-programming and real-time typing notifications without sharing git access.

### 3. 🧪 Zero-Leak Sandboxed Execution Motor
* **Time-Bounded Isolation:** Securely compiles and executes user code in temporary containerized directories with automated timeouts and memory guards.
* **Console Log Shield:** Passes all execution output (`stdout` / `stderr`) through the Rust Anonymizer before displaying in the interface—ensuring accidentally printed database passwords or runtime secrets are scrubbed at the terminal line.

### 4. 💻 Frictionless Developer CLI (`elocode fix`)
* **Never Leave Your Terminal:** The ultimate frictionless engineering workflow. Submit a failing file directly from your terminal:
  ```bash
  elocode fix server.py --bounty 100 --apply
  ```
* **Real-Time Auto-Patching:** The command watches the arena in real-time. As soon as a verified reviewer submits a successful patch, your local IDE file is overwritten and repaired instantly.

### 5. 👑 Seasonal Leaderboards & Super Pools
* **Seasonal Soft Reset:** At the dawn of each competitive season, Elo ratings above baseline (1200) undergo a 25% compression toward the mean (`CalibrateSeasonElo`), ensuring continuous ladder engagement and fairness.
* **Legend Super Pool:** Players with 2000+ MMR unlock high-stake enterprise challenge pools with up to **1.5x Token & Bounty Multipliers**.

---

## 🛠️ Monorepo Structure

```
d:/EcoCode/
├── anonymizer/       # Rust (Actix-web, Tree-sitter, Regex) Anonymizer Engine
│   ├── src/          # AST parsers, secret rules, naming scrubbers & API server
│   └── tests/        # Multi-language integration tests & fixtures
├── backend/          # Go (Fiber, pgx/v5, WebSockets) API Gateway & Hub
│   ├── cmd/server/   # Main application bootstrapping & routing
│   └── internal/     # api/, auth/, database/, matchmaker/, queue/, sandbox/, ws/
├── cli/              # Go (Cobra, Pflag) Frictionless Terminal Developer CLI
│   └── cmd/          # root, push, fix, list, auth commands
├── web/              # React 18 + Vite + TypeScript Dark Glassmorphism Frontend
│   ├── src/pages/    # Arena, QuestionDetail (Live Studio), MatchQueue, Anonymizer
│   └── src/lib/      # API wrappers, WebSocket handlers, and interfaces
├── dokuman.txt       # Turkish System & Architecture Reference Manual
├── SUNUM.md          # Executive Showcase & Technical Presentation Raporu
└── README.md         # This repository overview
```

---

## 🚀 Getting Started (Zero-Config Development)

### 1. Start the Backend & Anonymizer Ecosystem
```bash
# Start Docker containers for PostgreSQL, Redis, Rust Anonymizer, and Go Backend:
docker-compose up -d --build

# Alternatively, run services locally with instantaneous in-memory DB fallback:
cd backend && go run ./cmd/server
```

### 2. Launch the Web Dashboard
```bash
cd web
npm install && npm run dev
# Visit http://localhost:5173 to open The Arena!
```

### 3. Install & Build the EloCode CLI
```bash
cd cli
go build -o elocode.exe ./cmd/elocode
# Move to PATH and run:
elocode help
elocode login
elocode fix your_buggy_file.go --apply
```

---

## 📝 License & Contribution
Distributed under the **MIT License**. Created with peerless engineering precision and architecture excellence. See `LICENSE` for details.
