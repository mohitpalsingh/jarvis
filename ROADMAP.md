# jarvis Roadmap

## v0.2 — shipped (Aug 2026)

- Cross-process locking (flock) — safe to run REPL + MCP simultaneously... one writer at a time
- Event registry + decay forecasting — "what will I have forgotten before Monday" + targeted `cram` sessions
- Adaptive retention tuner — empirical recall analysis per domain, bounded overrides (`tune apply`)
- Calendar ICS reader — `cal` view, import events as milestones
- Metric collectors — Codeforces / GitHub / LeetCode (httptest-verified parsing, live endpoints behind `.env`)
- `doctor` health check; explicit lock lifecycle; v0.2.0

## v0.3 — horizon

### 1. AI plugin layer (`ask`, behind provider interface)
- `JARVIS_AI_*` config already stubbed. `jarvis ask "..."` → OpenAI-compatible endpoint (OpenRouter, local Ollama, anything) with system prompt = your briefing + relevant `remember` context.
- The model becomes the conversation layer over the deterministic core — never a dependency. Absent config = pure CLI.
- MCP mode already gives any external agent full read/write; `ask` is for in-terminal convenience.

### 2. FSRS parameter optimization (real optimizer)
- ~400+ logged reviews unlock fitting the w[17] weights against Mohit's actual recall curve (log-loss minimization, batch SGD — the FSRS-4.5 recipe).
- `tune` currently adjusts desired retention from observed outcomes; the optimizer would personalize the underlying memory model itself.

### 3. Live integrations (verify-by-hand paths)
- Gmail: OAuth flow replacing app-password IMAP; label-based pipeline classification ("jarvis-hunt" label round-trips edits back to the mailbox)
- LinkedIn: inbound-recruiter message digest (cookie auth, deliberately manual refresh)
- Google Drive: sync `profile/` documents as corpus via `index`
- Codeforces: per-contest rating deltas + problem-type weakness feed into `reps` queue

### 4. Interface upgrades
- Bubbletea TUI: split-pane briefing, inline timers on redo items (blank-file drills with countdown), mouse-free navigation
- Redo timer enforcement: grade locked until elapsed >= est_minutes
- macOS notification surface for SLA breaches while a session sits open in tmux

### 5. Reporting depth
- Retention curves per domain (SVG/PNG render from review log)
- Funnel trends: week-over-week application conversion, channel ROI table
- Quarterly artifact report: blog posts, PRs merged, problems solved — the jeff-dean-path scoreboard

### 6. Portability
- `jarvis export` → single-file snapshot (tar of data/) for machine moves
- Optional encrypted sync target (git-crypt or age) for the journal/review history

## Non-goals

- Cloud service / server component — jarvis stays local-first, file-based, single-user
- LLM inside the core loop — scheduling and capture stay deterministic forever
- Multi-user anything
