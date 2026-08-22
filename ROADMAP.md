# jarvis Roadmap

## v0.3 — shipped (Aug 2026)

- **AI plugin layer** — `ask "..."` speaks to any OpenAI-compatible endpoint (OpenRouter, local Ollama, whatever you run); system prompt carries your live briefing + related notes. Absent config = pure deterministic CLI, forever.
- **FSRS optimizer** — replays your entire review history, fits all 17 memory-model weights by finite-difference gradient descent on recall log-loss; guardrails (≥120 scored reviews, ≥0.5% improvement, bounded weights) before anything persists to `state/fsrs-weights.json`
- **Redo effort guard** — passing a timed blank-file drill in under 60% of its estimate demands confirmation, else auto-downgrades to hard
- **Reporting depth** — empirical retention curve (recall % by gap-since-last-review) in the weekly report; `scoreboard` command aggregating recall rate, streaks, milestones shipped, funnel state
- **`export`** — tar.gz snapshot of the entire data dir for machine moves

## v0.4 — horizon

### 1. Live integrations (verify-by-hand)
- Gmail OAuth flow replacing app-password IMAP; `jarvis-hunt` label round-trips pipeline edits back to the mailbox
- LinkedIn recruiter-message digest (cookie auth, deliberately manual refresh)
- Google Drive corpus sync: `profile/` documents indexed automatically
- CF per-contest rating deltas feeding the reps queue

### 2. Interface upgrades
- Bubbletea TUI: split-pane briefing, inline countdown timers on redo drills (grade input locked until the timer runs), visual queue management
- macOS notification surface for SLA breaches while a tmux session sits open
- `jarvis day` — a single scrolling view: briefing + queue + pipeline + journal tail

### 3. Intelligence on top of the core
- Event-aware scheduling: auto-boost priority of items tagged to an event's domains as the date approaches
- Interleaving policy: mix domains within a session (math/dsa alternation beats blocking, per learning science)
- Workload forecasting: "next 14 days of scheduled minutes" chart, warns when the queue outgrows your budget

### 4. Ecosystem
- Publish as OSS with a generic installer (`go install`), sample seed packs per goal (FAANG-DSA, systems-mastery, language-learning)
- `jarvis import anki` — migrate existing decks into redo/recall cards
- Plugin registry: collectors as small external binaries speaking a line protocol

### 5. Durability
- Encrypted sync target (age/git-crypt) for journal + review history
- Integrity checker: `doctor --deep` verifies frontmatter schema, JSONL parseability, weight-file sanity, cross-file referential integrity

## Known approximations (accepted, revisit triggers)

- Optimizer replay restarts items whose logs begin mid-history as new cards — veteran cards get init-stability predictions for their first logged interval. Revisit when `ReviewEntry` carries pre-review state.
- Direct `grade` / MCP `jarvis_grade` bypass the redo effort timer (no session clock exists offline); both print an honesty warning instead of blocking.
- FSRS weight fitting uses finite differences rather than exact gradients — slower per iteration, but correct-by-construction against the real engine.

## Non-goals

- Cloud service / server component — jarvis stays local-first, file-based, single-user
- LLM inside the core loop — scheduling and capture stay deterministic forever
- Multi-user anything
