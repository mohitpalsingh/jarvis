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

## v0.5 — horizon

### 1. TUI depth
- Async command execution with spinner states (sync/optimize currently block the input line)
- Markdown-lite briefing rendering: styled tier colors, headers, inline progress bars
- Split-pane drill mode: queue left, countdown timer right — grade input unlocks when the timer runs
- Session transcript auto-journaling

### 2. Scheduler intelligence
- True FSRS E-M loop: re-reconstruct review chains under fitted weights each round (removes the veteran-card approximation)
- Per-domain weight sets (math vs dsa memory models differ measurably)
- Load-aware due shifting: nudge items across days to flatten over-budget forecasts within retention targets

### 3. Live integrations (IMAP-first stance — OAuth stays rejected)
- Gmail IMAP hardening: folder/label filters, persistent since-cursor, backoff, `X-GM-LABELS` pipeline round-trip over IMAP (no API needed)
- LinkedIn digest via saved mailbox exports (no scraping, no auth surface)
- CF/LC/GitHub collectors refreshed inside long-running TUI sessions on a timer

### 4. Ecosystem
- OSS packaging: `go install github.com/mohitpalsingh/jarvis@latest`, homebrew tap, seed packs per goal (FAANG-DSA, systems-mastery, language-learning)
- Anki `.apkg` import → recall/redo cards with scheduling migration
- Collector plugin protocol: small external binaries over a line protocol

### 5. Durability
- `doctor --deep`: frontmatter schema audit, JSONL parse-rate report, cross-file referential checks, weights sanity re-run
- Encrypted journal/review-history sync target (age or git-crypt)
- Self-heal: quarantine unparsable items automatically with a repair prompt

## Known approximations (accepted, revisit triggers)

- Optimizer replay restarts items whose logs begin mid-history as new cards — veteran cards get init-stability predictions for their first logged interval. Revisit when `ReviewEntry` carries pre-review state.
- Direct `grade` / MCP `jarvis_grade` bypass the redo effort timer (no session clock exists offline); both print an honesty warning instead of blocking.
- FSRS weight fitting uses finite differences rather than exact gradients — slower per iteration, but correct-by-construction against the real engine.

## Non-goals

- Cloud service / server component — jarvis stays local-first, file-based, single-user
- LLM inside the core loop — scheduling and capture stay deterministic forever
- Multi-user anything
