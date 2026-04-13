# C20 – Autonomous Git Workflow Demo

> **Proof of concept:** full autonomous Git workflow executed by a single Go script.

## 📋 Overview

This repository demonstrates a complete, professional Git workflow:

| Step | Action |
|------|--------|
| 1 | Clean repo initialisation |
| 2 | Structured project scaffold |
| 3 | Feature branch + meaningful commits |
| 4 | Bug-fix branch + patch commit |
| 5 | Simulated Pull Request merge |
| 6 | Semantic version tag **v1.0.0** |

## 🚀 Quick Start

```bash
# Clone
git clone https://github.com/Fake-Mahdi/C20.git
cd C20

# Run the calculator
go run main.go
```

## 🗂 Project Structure

```
C20/
├── main.go          # Entry point – simple calculator REPL
├── calc/
│   └── calc.go      # Core arithmetic logic
├── automate.go      # This workflow automation script
└── README.md
```

## 🌿 Branch Strategy

```
main
 └── feature/calculator   →  merged via PR #1
 └── fix/division-by-zero →  merged via PR #2
```

## 📦 Releases

| Tag | Description |
|-----|-------------|
| v1.0.0 | Initial stable release – calculator with safe division |

## 🛠 Tech Stack

- **Language:** Go 1.22
- **VCS:** Git
- **CI ready:** GitHub Actions compatible

---
*Generated autonomously – 2026-04-13*
