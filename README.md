# 🏆 EloCode — Privacy-First Competitive Code Review & Debugging Platform

[![Go Version](https://img.shields.io/github/go-mod/go-version/cekYc/EloCode?filename=backend%2Fgo.mod)](https://golang.org)
[![Rust Version](https://img.shields.io/badge/rustc-1.70+-orange.svg)](https://www.rust-lang.org)
[![React](https://img.shields.io/badge/frontend-React%20%2B%20Vite%20%2B%20TS-blue)](https://react.dev)
[![License](https://img.shields.io/badge/license-MIT-green.svg)](LICENSE)

**EloCode** is a privacy-focused, competitive code-review and debugging ecosystem. Unlike traditional platforms (which either require sharing entire proprietary repositories or posting isolated, contextless code snippets that cannot be tested), EloCode leverages AST-based anonymization to mask sensitive data while preserving logical structure. Problems are routed to developers of corresponding skill levels using an **Elo-driven matchmaking algorithm** in real-time.

---

## 📐 System Architecture

EloCode is designed as a modular monorepo consisting of high-performance components:

```mermaid
graph TD
    Client[React Web Dashboard / CLI] -->|1. Submit raw code| Gateway[Go Backend API Gateway]
    Gateway -->|2. Proxy raw code| Anonymizer[Rust AST Anonymizer Engine]
    Anonymizer -->|3. AST parsing & Redaction| Anonymizer
    Anonymizer -->|4. Return masked code| Gateway
    Gateway -->|5. Matchmaking / Store| DB[(PostgreSQL & Redis)]
    Gateway -->|6. Broadcast updates via WebSocket| Client
```

---

## 🚀 Key Features

*   **🔒 The Anonymizer (Rust Engine)**: High-speed AST parser powered by `tree-sitter`. Automatically redacts credentials (API keys, connection strings, IPs) and obfuscates local identifiers without breaking compilation or logic.
*   **⚡ Real-Time Matchmaking & WebSocket Hub**: Goroutine-backed WebSocket server in Go that instantly pushes new questions to eligible reviewers based on their language-specific Elo rating.
*   **📊 Elo-Driven MMR System**: Tracks developer ratings (similar to Glicko-2) per language, ensuring complex concurrency bugs route to seniors (Diamond/Radiant) and basic syntax fixes route to juniors.
*   **💻 Modern Developer Dashboard**: Rich UI built with React + Vite + TypeScript, featuring a live **Arena** feed, code editor views, real-time submission diffs, interactive **Leaderboards**, and developer profiles with ELO progress graphs.

---

## 🛠️ Technology Stack

| Layer | Technologies | Role / Rationale |
| :--- | :--- | :--- |
| **API Gateway & Routing** | Go (Fiber) | High throughput, lightweight routing, and WebSocket support |
| **AST Anonymizer Engine** | Rust (Actix-web + tree-sitter) | CPU-intensive parsing, safety, and performance |
| **Web Dashboard** | React + Vite + TypeScript | Blazing fast client-side application |
| **Communication** | REST API & WebSockets | Low-latency state sync and notifications |
| **Data & Cache** | PostgreSQL / Redis | Relational statistics storage, WebSocket hub registry, and leaderboard cache |

---

## 📂 Project Structure

```
EloCode/
├── backend/                   # Go API Service
│   ├── cmd/server/            # App entry point
│   ├── internal/
│   │   ├── api/               # Fiber HTTP/WebSocket handlers
│   │   ├── auth/              # JWT authentication & claims
│   │   ├── database/          # In-memory mock database store
│   │   ├── matchmaker/        # Elo calculations & rating formulas
│   │   ├── models/            # Domain models (User, Question, Answer, EloHistory)
│   │   └── ws/                # WebSocket Hub registry
│   ├── go.mod                 # Go module definition
│   └── go.sum
│
├── anonymizer/                # Rust AST Anonymizer Engine
│   ├── src/
│   │   ├── parser/            # tree-sitter language integrations
│   │   ├── rules/             # Secret detection & Identifier obfuscation rules
│   │   ├── lib.rs             # Core anonymization library
│   │   └── main.rs            # Actix-web server configuration
│   └── Cargo.toml             # Rust package manifest
│
└── web/                       # React Web Dashboard
    ├── src/
    │   ├── components/        # Reusable UI components (e.g. Navbar)
    │   ├── hooks/             # React Context Hooks (e.g. Auth, WebSocket)
    │   ├── pages/             # Landing, Arena, Profile, Leaderboard, Anonymizer, Auth
    │   └── lib/               # API clients and helpers
    ├── package.json           # Node.js dependencies
    └── vite.config.ts         # Vite configuration
```

---

## 🚦 Getting Started

### Prerequisites

*   [Go](https://go.dev/doc/install) (v1.20+)
*   [Rust & Cargo](https://doc.rust-lang.org/cargo/getting-started/installation.html) (v1.70+)
*   [Node.js & npm](https://nodejs.org/en/download) (v18+)

---

### Run Instructions

#### 1. Start the Rust Anonymizer Engine
```bash
cd anonymizer
cargo run --release
```
*The engine will start on `http://localhost:8090`.*

#### 2. Start the Go Backend Server
```bash
cd backend
go run cmd/server/main.go
```
*The API gateway and WebSocket server will start on `http://localhost:8080`.*

#### 3. Run the React Web Dashboard
```bash
cd web
npm install
npm run dev
```
*The frontend development server will be available at `http://localhost:5173`.*

---

## 🔒 Security & Privacy

EloCode prioritizes the protection of sensitive files and configurations. 
*   All environment variables, secrets (`.env`), build directories (`target/`, `dist/`), and compiled outputs are excluded via [.gitignore](.gitignore).
*   The AST Anonymizer works purely in-memory and does not persist original user source code.

---

## 📜 License

Distributed under the MIT License. See `LICENSE` for more information.
