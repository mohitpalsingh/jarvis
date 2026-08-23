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

## v0.7 — shipped (Aug 2026)

- **Stack audit** — bubbletea 1.3.10 / lipgloss 1.1.0 / bubbles 1.0.0 all latest-stable; 20–40ms cold start; Ghostty-ready (lipgloss auto profile, no forced color); zsh completions in `contrib/`
- **Markdown-lite one-shot output** — styled briefings in terminal one-shots; NO_COLOR and pipes stay plain
- **SLA notifications** — opt-in (`JARVIS_NOTIFY=1`) macOS banners via osascript on tier-3 breaches, injectable + tested
- **Fuzz harnesses** — frontmatter and ICS parsers, 1.9M+ execs crash-free
- **rebalance verified** — diff/apply due-shifting with retention floors shipped late v0.6; REPL drill gating documented as deliberate soft-confirm divergence from TUI hard-gate

## v0.8 — shipped (Aug 2026)

- **Exam-sprint mode** — `sprint start <event>` raises retention +5% (clamped 0.95) for event domains, auto-expires at the event date; `sprint stop` restores
- **`optimize --full`** — weight fitting + retention tuning in one pass
- **Anki import** — `anki <deck.apkg> --domain math`: pure-Go sqlite read of collection.anki2, notes → recall cards, anki tags carried over
- **Plugin collector protocol** — executable files in `data/plugins/` feed `metrics` over a tab-separated line protocol, sandboxed by timeout
- **Release engineering** — Makefile (build/test/race/smoke/install), GitHub Actions CI (build+vet+fmt+test+race), p10k prompt segment (`contrib/jarvis-prompt.zsh`) fed by a session cache

## v0.9 — horizon

### 1. TUI v2 migration (headline, scoped and ready)
- v2 stack confirmed STABLE: charm.land/bubbletea/v2 v2.0.9 · bubbles/v2 v2.2.0 · lipgloss/v2 v2.0.6 (note: vanity paths, NOT github.com/charmbracelet/.../v2)
- Discovered API deltas from first-pass attempt: `tea.WithAltScreen` removed (option-model changed); viewport.New takes functional options, Width/Height no longer assignable fields; spinner style expects lipgloss/v2 Style; Model interface satisfaction rules differ
- Isolated to internal/ui + render.go; headless bridge tests are the acceptance gate — one focused session executes it mechanically

### 2. Learning-science loop closure
- Interleaving A/B instrumentation: tag review-log entries with session ordering policy, report recall deltas blocked-vs-interleaved once N sessions accumulate
- FSRS E-M across per-domain fits with shared-shape regularization
- Workload-aware scheduling inside the scheduler itself (rebalance proposals computed at queue-build time)

### 3. Surface expansion
- MCP tools for sprint/rebalance/optimize/funnel (parity with CLI)
- `jarvis day --json` machine output for external dashboards
- Ghostty config recipe + keybind map in contrib/

### 4. Durability
- Age-encrypted journal git remote with pull-on-start
- Coverage gates wired into CI workflow
- Structured error taxonomy for sync failures surfaced in doctor

## Known approximations (accepted, revisit triggers)

- Optimizer replay restarts items whose logs begin mid-history as new cards — veteran cards get init-stability predictions for their first logged interval. Revisit when `ReviewEntry` carries pre-review state.
- Direct `grade` / MCP `jarvis_grade` bypass the redo effort timer (no session clock exists offline); both print an honesty warning instead of blocking.
- FSRS weight fitting uses finite differences rather than exact gradients — slower per iteration, but correct-by-construction against the real engine.

## Non-goals

- Cloud service / server component — jarvis stays local-first, file-based, single-user
- LLM inside the core loop — scheduling and capture stay deterministic forever
- Multi-user anything
