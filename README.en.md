# parsing-sessions: Let AI Read Every Past Coding Session

[![CI](https://github.com/AcaiHi/parsing-sessions/actions/workflows/ci.yml/badge.svg)](https://github.com/AcaiHi/parsing-sessions/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/AcaiHi/parsing-sessions)](https://github.com/AcaiHi/parsing-sessions/releases)
[![Go](https://img.shields.io/badge/Go-1.24-00ADD8?logo=go&logoColor=white)](src/go.mod)
[![License: MIT](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)

[繁體中文](README.md) | **English**

Every day you make dozens of design decisions, bug fixes, and course corrections across Claude Code and Antigravity. All of that context sits on disk (`~/.claude/projects/` and `~/.gemini/antigravity*/brain/`, or archived `.zip` bundles), scattered across hundreds of raw `.jsonl` logs that are too bloated to feed directly into an LLM.

`parsing-sessions` is a **zero-dependency Go CLI** and **cross-engine Agent Skill** designed with the Unix philosophy: **let your current agent discover, filter, search, and slice past sessions across engines without blowing up its context window**.

**Contents**: [What It Can Do](#what-it-can-do) · [How It Works](#how-it-works) · [Evidence-Driven Evolution & Benchmarks](#evidence-driven-evolution--benchmarks) · [CLI Quick Reference](#cli-quick-reference) · [Project Layout](#project-layout) · [Installation](#installation) · [Changelog](CHANGELOG.md)

---

## What It Can Do

| Goal | Ask your agent naturally |
|---|---|
| Cross-agent handoff | "Read the latest Claude Code session and summarize where we left off." |
| Weekly / sprint recap | "Summarize what I worked on and which files changed over the past 7 days." |
| Decision archaeology | "Search the last 30 days of sessions for why we changed `config.yaml`." |
| Rescue an overloaded session | "Extract the key requirements, pivots, and edited files from this long session so we can start fresh." |
| Focused error triage | "Pull every tool failure from this session and tell me the root cause." |
| In-flight alignment | "Show my last 15 prompts in session `afb612a9` and check if anything was missed." |

---

## How It Works

Raw LLM transcripts are packed with chain-of-thought blocks, repeated system prompts (`api-request-blob`), injected skill listings (`skill_listing`), and massive tool outputs. Feeding them straight into an agent wastes tokens and buries signal under noise.

`parsing-sessions` separates **fast deterministic plumbing** (a single ~2.7 MB static Go binary) from **high-level workflows** (modular prompt recipes under `examples/`):

```mermaid
flowchart LR
    subgraph Sources["Multi-Engine Transcripts"]
        CC["Claude Code (~/.claude/projects)"]
        AGY["Antigravity (~/.gemini/antigravity*/brain)"]
        ZIP["Archived ZIPs (session_*.zip / brain.zip)"]
    end

    subgraph Core["Go Unix Core (parse-session)"]
        SCAN["scan (sort by last active / engine & project filters)"]
        GREP["grep (noise filtering / centered UTF-8 snippets)"]
        DUMP["dump (clean NDJSON / --tail / --from..to / --with-args)"]
    end

    subgraph Output["Clean Streams & Recipes"]
        NDJSON["Normalized NDJSON Stream"]
        RECIPES["examples/ Modular Recipes"]
        AGENT["Agent Consumes Focused Context"]
    end

    CC --> Core
    AGY --> Core
    ZIP --> Core
    SCAN --> NDJSON
    GREP --> NDJSON
    DUMP --> NDJSON
    NDJSON --> AGENT
    RECIPES --> AGENT
```

### Noise Filtered Automatically
- **System injections**: strips `thinking`, `api-request-blob`, `skill_listing`, `queue-operation`, `<system-reminder>`, `<agent-message>`, and `<local-command-*>`.
- **Empty subagent shells**: hides `message_count == 0` Antigravity worker shells by default so multi-agent runs do not flood `scan` listings (opt in anytime with `--include-subagents`).
- **Sorting & UTF-8 safety**: sorts merged sessions by last active timestamp (`end`), normalizes Windows/Unix paths cleanly across platforms, and truncates titles/snippets by Unicode rune count rather than raw bytes.

---

## Evidence-Driven Evolution & Benchmarks

This project evolved iteratively across five milestones (`v0.1.0` Claude-only Python -> `v0.2.0` Antigravity support -> `v1.0.0` Go Unix Core rewrite + ZIP + recipes -> `v1.1.0` Claude `--errors-only` attribution & unit tests -> `v1.2.0` empirical workflow hardening). See [CHANGELOG.md](CHANGELOG.md) for the full narrative.

For `v1.2.0`, we audited **106 real-world agent sessions (420 CLI invocations)** over 30 days to uncover recurring failures and ad-hoc Python/shell workarounds, locked every defect behind Red -> Green end-to-end tests (`src/main_test.go`), and validated the release on a **fresh, zero-context lightweight agent** ([evals/eval-record.json](evals/eval-record.json)):

| Metric | v1.1.0 (Baseline) | v1.2.0 (Candidate) | Improvement |
|---|---|---|---|
| Commands needed by a fresh agent for 3 real queries | 8 (1 path error, multiple retries) | **3** (0 errors, 0 retries) | **-62.5%** |
| `grep "<kw>" --session <SID>` accuracy | Flag after pattern silently ignored (leaked 4 other sessions); 0/136 snippets showed keyword | Isolated target 8-char session in 1 call; centered valid-UTF8 snippets | Eliminated silent data bug |
| 14-day Antigravity session discovery | Capped at 20 items & flooded by 385 empty subagent shells | Single command returns all real conversations sorted by last activity | Zero manual post-filtering |

### Micro-Benchmarks

Measured on Intel Core i7-14700F (Windows amd64, Go 1.24). Reproduce via `cd src && go test -run='^$' -bench=. -benchmem ./engines`:

| Benchmark | Workload | Latency | Throughput |
|---|---|---|---|
| `BenchmarkDumpClaudeStream` | 1,000 turns (~2,200 JSONL lines w/ CJK text, tool calls & noise) + `--tools-only --with-args --tail 20` | **6.58 ms/op** | **91.81 MB/s** |
| `BenchmarkCenteredSnippet` | ~4 KB multi-byte UTF-8 line centered regex snippet extraction | **35.4 us/op** | **198.48 MB/s** (5 allocs/op) |
| Stripped binary size (`-ldflags "-s -w"`) | Single static Windows amd64 executable | **2.70 MB** | — |

---

## CLI Quick Reference

All subcommands accept flags either before or after positional arguments:

```bash
# 1. scan: list sessions sorted by last active time
parse-session scan                                         # latest 20 real sessions
parse-session scan --since 14d --engine antigravity        # all Antigravity sessions in 14d (uncapped)
parse-session scan --since 30d --project my-app --json     # project filter + NDJSON output
parse-session scan --since 7d --include-subagents          # include MSGS=0 subagent shells
parse-session scan --zip path/to/archive.zip               # inspect zipped transcripts

# 2. dump: stream clean NDJSON with native slicing
parse-session dump afb612a9 --user-only --tail 15          # last 15 human prompts
parse-session dump afb612a9 --from 460 --to 510 --max-chars 300
parse-session dump afb612a9 --tools-only --with-args       # tool names + compact paths/commands
parse-session dump afb612a9 --errors-only                  # failed tool calls & errors only

# 3. grep: case-insensitive regex search with centered UTF-8 snippets
parse-session grep "keyword" --session afb612a9            # single session (system noise excluded)
parse-session grep "keyword" --since 30d                   # across all sessions in 30d
parse-session grep "pattern" --zip path/to/archive.zip
parse-session grep "pattern" --session afb612a9 --include-system

# Version info
parse-session --version
```

See [SKILL.md](SKILL.md) for the complete JSON field schema (`id`, `message_count`, `files_changed`, `tool_args`, etc.) and agent usage guide.

---

## Project Layout

```text
parsing-sessions/
├── README.md              Traditional Chinese guide
├── README.en.md           English guide (this file)
├── CHANGELOG.md           Full evolution history (v0.1.0 -> v1.2.0)
├── LICENSE                MIT License
├── SKILL.md               Agent skill definition & JSON schemas
├── .github/workflows/     CI (Ubuntu + Windows + 4-target build) & automated Releases
├── src/                   Zero-dependency Go core, E2E regression tests & benchmarks
│   ├── main.go
│   ├── main_test.go
│   ├── model/
│   └── engines/           Claude Code, Antigravity, and ZIP parsers
├── examples/              Six decoupled workflow recipes
└── evals/                 Regression scenarios & archived fresh-context eval evidence
```

---

## Installation

### Option 1: Prebuilt Binary from GitHub Releases (No Go Required)

1. Clone into your agent skills directory:
   ```bash
   git clone https://github.com/AcaiHi/parsing-sessions.git ~/.claude/skills/parsing-sessions
   ```
2. Download the binary for your OS/arch from [GitHub Releases](https://github.com/AcaiHi/parsing-sessions/releases) and place it at `~/.claude/skills/parsing-sessions/bin/parse-session` (`parse-session.exe` on Windows).

### Option 2: Build from Source (Go 1.24+)

```bash
git clone https://github.com/AcaiHi/parsing-sessions.git ~/.claude/skills/parsing-sessions
cd ~/.claude/skills/parsing-sessions/src
go build -ldflags "-s -w -X main.version=v1.2.0" -o ../bin/parse-session .   # append .exe on Windows

# Optional: run full test suite with race detector
go test -race -v ./...
```
