# jarvis v1.0.0 — release notes

**The stability stamp.** jarvis is a local-first personal operating system for
one user's interview prep, job hunt, learning, and memory — deterministic at
its core, AI-optional everywhere.

## Highlights across 0.x

- **Scheduler** — FSRS memory model (official implementation) with per-domain
  retention targets, adaptive tuning from your own grading history, and a
  weight optimizer (finite-difference fit over replayed chains, guarded)
- **Two hearts** — spaced recall/redo drills + SLA/cadence/milestone actions
  in one time-budgeted daily queue that interleaves domains and boosts toward
  registered events
- **Decay forecasting** — "what will I have forgotten before Monday" with
  targeted cram sessions; exam-sprint mode sharpens event domains
- **Hunt CRM** — Gmail IMAP sync (app-password, no OAuth) → deterministic ATS
  classification → pipeline + funnel analytics with response-latency medians
- **Interview debrief loop** — real rounds generate weakness drills
  automatically; repeated misses surface across companies
- **Offer modeler** — India comp math (Y1 vs steady-state), negotiation
  leverage ranking, in-hand estimates
- **Second brain** — capture/inbox triage, full-text search, wikilinks,
  corpus indexing of external note folders
- **AI-first MCP** — 15 tools + resources + coaching prompts +
  one-call context pack; any frontier or local model plugs in
- **Surfaces** — Bubbletea TUI (session-bridged grading), plain REPL,
  one-shot CLI with styled output, macOS notifications (opt-in)
- **Durability** — markdown source-of-truth, JSONL history, atomic writes,
  cross-process locking, encrypted age snapshots, doctor --deep self-heal,
  fuzz-hardened parsers, CI with coverage gates

## Known deferred items

- bubbletea v2 migration (v2 changes the View contract; scoped in ROADMAP)
- Anki FSRS state seeding (import currently starts cards fresh)
- Interleaving A/B needs N≥2 mixed sessions before first verdict

## Compatibility

macOS (darwin/arm64) primary. Go 1.27+. No network required at runtime except
explicitly configured sync/metrics.

## v1.2.0: version bump

This version includes the runnable CLI, fixes, and regression checks shipped in v1.0.1. No behavior changes were added.

## v1.0.1: runnable CLI

Restores the documented executable, adds isolated CLI smoke tests for seed and synced recall, and produces a checksummed macOS CI build. Archive import requires an unused data directory and export does not overwrite existing archives.
