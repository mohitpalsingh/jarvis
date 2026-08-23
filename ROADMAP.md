# jarvis Roadmap

## v0.4 — shipped (Aug 2026)

- **Bubbletea TUI** — alt-screen chat-style panes (scrolling output, focused input, live status), session bridge so `review`/`cram` run interactively inside the TUI; automatic fallback to plain REPL for pipes/non-TTY, `JARVIS_TUI=0` escape hatch
- **Interleaved practice** — review queues alternate domains instead of blocking (learning-science default), risk order preserved within each domain
- **Event-aware boost** — items in domains referenced by events within 7 days surface first
- **Workload forecast** — 14-day scheduled-minutes projection; warns when days blow the daily budget
- **`day` view** — one scroll: briefing + full queue + pipeline + workload + journal tail
- **SLA bell** — audible alert on overdue actions in plain modes (suppressed inside TUI)
- Gmail stance: IMAP app-password auth retained by design; OAuth explicitly rejected

## v0.3 — shipped (Aug 2026)

- **AI plugin layer** — `ask "..."` speaks to any OpenAI-compatible endpoint (OpenRouter, local Ollama, whatever you run); system prompt carries your live briefing + related notes. Absent config = pure deterministic CLI, forever.
- **FSRS optimizer** — replays your entire review history, fits all 17 memory-model weights by finite-difference gradient descent on recall log-loss; guardrails (≥120 scored reviews, ≥0.5% improvement, bounded weights) before anything persists to `state/fsrs-weights.json`
- **Redo effort guard** — passing a timed blank-file drill in under 60% of its estimate demands confirmation, else auto-downgrades to hard
- **Reporting depth** — empirical retention curve (recall % by gap-since-last-review) in the weekly report; `scoreboard` command aggregating recall rate, streaks, milestones shipped, funnel state
- **`export`** — tar.gz snapshot of the entire data dir for machine moves

## v0.6 — shipped (Aug 2026)

- **Encrypted export/import** — `export <f.tar.gz.age> --age age1...` end-to-end X25519 encryption via the reference age implementation; `import <file> --identity <key>` restores with path-traversal hardening and live store reload
- **Funnel analytics** — `funnel` command: weekly movement table, outcome mix, median response latency, warm-channel list
- **doctor --deep** — frontmatter audit, JSONL self-heal quarantine, referential checks, weights sanity (landed late v0.5)
- **Seed packs** — `seed --pack=personal|faang-dsa|systems`
- **OSS-ready module path** — github.com/mohitpalsingh/jarvis; `go install` viable once public
- Gmail stance unchanged: IMAP app-password auth retained by design

## v0.7 — horizon

### 1. Scheduler intelligence
- True FSRS E-M loop across per-domain fits (re-reconstruct chains under fitted weights each round)
- Load-aware due shifting surfaced as interactive `rebalance` with diff preview
- Interleaving policy A/B-tested on your own recall log

### 2. Interface depth
- Split-pane drill countdowns gated by real elapsed time in plain REPL too
- macOS notification surface for SLA breaches during long sessions (opt-in)
- Markdown-lite rendering ported to one-shot output

### 3. Ecosystem
- Anki `.apkg` import → recall cards with FSRS state mapping
- Collector plugin protocol: external binaries over a line protocol
- Homebrew tap + release automation on tag

### 4. Durability
- Encrypted journal sync target (age-encrypted git remote)
- Fuzz harness for frontmatter/ICS parsers
- Coverage gates in CI

## Known approximations (accepted, revisit triggers)

- Optimizer replay restarts items whose logs begin mid-history as new cards — veteran cards get init-stability predictions for their first logged interval. Revisit when `ReviewEntry` carries pre-review state.
- Direct `grade` / MCP `jarvis_grade` bypass the redo effort timer (no session clock exists offline); both print an honesty warning instead of blocking.
- FSRS weight fitting uses finite differences rather than exact gradients — slower per iteration, but correct-by-construction against the real engine.

## Non-goals

- Cloud service / server component — jarvis stays local-first, file-based, single-user
- LLM inside the core loop — scheduling and capture stay deterministic forever
- Multi-user anything
