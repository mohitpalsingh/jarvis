# jarvis

A terminal-native personal companion: scheduler, second brain, and job-hunt tracker in one deterministic binary. No AI required at runtime — but any AI can plug into it.

```
☀ Good morning Sat Aug 22 · 80/90 min committed

UPCOMING ACTIONS
 ◦ Mon 18:00 — Salesforce callback — Riya (MTS base >= 28 LPA) [hunt]

DUE
 → Derive scaled dot-product attention by hand    30m · new
 → LC 421 Maximum XOR pair via trie               30m · new
 … slips to tomorrow: Why divide attention scores by sqrt… (10m)

CADENCE  referral outreach… due today · weekly floor —… due today
⏳ Stability initiative — …: 24d · First blog post — Build…: 70d
```

## Principles

1. **AI-optional, never AI-dependent.** Every feature is deterministic and works forever offline.
2. **Markdown is the source of truth.** Items are `.md` files with YAML frontmatter — Obsidian-readable, greppable, git-versioned. JSONL append-only logs hold review history.
3. **CLI-as-API.** `jarvis mcp` exposes the same core as MCP tools over stdio, so any frontier model (or local Ollama) can read your status, capture notes, and schedule on your behalf.

## Quickstart

```bash
go build -o jarvis ./cmd/jarvis
./jarvis seed          # populate starter items for your real pipeline
./jarvis               # opens the terminal UI (JARVIS_TUI=0 for plain REPL)
```

For a known Engineering checkout, import explicitly with `./jarvis sync repo --root /path/to/engineering`.
Use a dedicated `JARVIS_DATA_DIR` for experiments. Archive import requires a fresh data directory; export refuses to replace an existing archive.

Talk to it like a person:

```
jarvis> how are we doing today
jarvis> what now
jarvis> add redo dsa "LC 648 Replace Words" 30m
jarvis> add sla hunt due mon "follow up with Riya" 15m
jarvis> review                      # graded session over due items
jarvis> note FSRS decays by power law #idea
jarvis> remember attention          # everything it knows about a topic
jarvis> hunt                        # application pipeline
jarvis> week                        # weekly report
```

## The two hearts

**Retention (FSRS).** `recall` and `redo` items are scheduled by the FSRS algorithm (official Go implementation) with per-domain desired retention (math 0.90, dsa 0.85 by default). `redo` items are *recall-by-doing*: blank file, timer, produce the artifact — graded fail/hard/pass.

**Action (SLA/cadence/milestone).** Plain time logic: deadlines with escalation tiers, periodic items with streaks and a 1-day grace window, dated gates with countdowns. The daily queue is time-budgeted: what doesn't fit *visibly slips to tomorrow* — no silent pileup.

## Second brain

- `note <text>` → capture to inbox with inline `#tags`
- `find <query>` → full-text search over items, notes, journal, reports, pipeline
- `remember <topic>` → grouped knowledge with `[[wikilink]]` neighbors
- `inbox` / `promote <line> <domain>` → triage captures into recall cards
- `index <dirs>` → index external markdown corpora (e.g. `../notes/concepts`) read-only

## Hunt sync

`sync` pulls Gmail (IMAP, app password) and classifies ATS email deterministically — rejects, acks, human replies, offers — into `data/pipeline/applications.md`, which stays hand-editable. Unclassifiable job emails are logged for manual triage, never dropped silently.

**Gmail setup:** enable 2FA → create an app password → put it in `.env` (see `.env.example`). The IMAP path is written but not runtime-tested; verify with `jarvis sync` on first use.

## MCP mode

```bash
jarvis mcp
```

Speaks newline-delimited JSON-RPC 2.0. Tools: `jarvis_briefing`, `jarvis_what_now`, `jarvis_add`, `jarvis_done`, `jarvis_grade`, `jarvis_capture`, `jarvis_search`, `jarvis_remember`, `jarvis_inbox_promote`, `jarvis_pipeline`, `jarvis_sync`. Point Claude Desktop, any MCP client, or a local agent at it and the model gets structured read/write access to your entire second brain and schedule.

## Config

`.env` (gitignored) — resolution: `$JARVIS_CONFIG` → `./.env` → `~/.config/jarvis/.env`. Data dir: `$JARVIS_DATA_DIR` → `./data` when run from the repo → `~/.jarvis`. Missing keys degrade features gracefully.

## Data layout

```
data/
├── items/<domain>/*.md      # source of truth (recall/redo/sla/cadence/milestone)
├── pipeline/applications.md # job tracker, hand-editable markdown table
├── journal/YYYY-MM-DD.md    # auto-written daily log
├── reports/                 # weekly rollups
├── notes/                   # inbox + promoted notes (wikilinks welcome)
└── state/*.jsonl            # review log + events (append-only history)
```

## v0.2 additions

- `event add <name> on <date>` / `cram <event>` — decay forecasting before interviews and deadlines
- `tune [apply]` — adaptive retention from your own grading history
- `cal [file.ics]` — calendar view + milestone import
- `metrics` — Codeforces/GitHub/LeetCode collectors (httptest-verified)
- `doctor` — config and data health check
- Cross-process locking — safe alongside MCP mode

See ROADMAP.md for the v0.3 horizon.

## v0.3 additions

- `ask "..."` — AI plugin over any OpenAI-compatible endpoint; your briefing + related notes are the context. Unconfigured = pure CLI.
- `optimize` — fits all 17 FSRS weights to YOUR grading history (replay + gradient descent, hard guardrails, persists to state/fsrs-weights.json)
- Redo effort guard — sub-60%-estimate passes need confirmation or auto-downgrade
- Weekly report now includes an empirical retention curve; `scoreboard` aggregates recall/streaks/milestones/funnel
- `export <file.tar.gz>` — full data snapshot

See ROADMAP.md for the v0.4 horizon.

## v0.4 additions

- Bubbletea TUI (alt-screen, chat panes) with session bridging — pipes/non-TTY auto-fall back to the plain REPL; `JARVIS_TUI=0` to force it
- Interleaved review ordering + event-domain priority boost
- `day` single-scroll view · 14-day workload forecast with over-budget warnings · SLA bell in plain modes
- IMAP auth retained for Gmail by design — OAuth rejected

See ROADMAP.md for the v0.5 horizon.

## v0.6 additions

- `export <f.tar.gz.age> --age age1...` / `import <f> --identity <key>` — encrypted snapshots via the reference age library
- `funnel` — weekly pipeline movement, outcome mix, response-latency medians, warm channels
- doctor --deep integrity audit · seed packs (`seed --pack=personal|faang-dsa|systems`) · OSS module path

See ROADMAP.md for the v0.7 horizon.

## v0.7 additions

- Stack audit: latest charm stack, 20–40ms cold starts, Ghostty/zsh-first (completions in `contrib/jarvis.zsh`)
- Markdown-lite styled one-shot output (NO_COLOR/pipes stay plain)
- Opt-in SLA notifications (`JARVIS_NOTIFY=1`)
- Fuzz-hardened frontmatter + ICS parsers (1.9M+ execs)
- `rebalance` diff/apply due-shifting with retention floors

See ROADMAP.md for the v0.8 horizon.

## v0.8 additions

- `sprint start <event>` / `sprint stop` — exam-sprint retention boost, auto-expiry
- `optimize --full` — weights + retention in one pass
- `anki <deck.apkg> --domain dsa` — import Anki decks as recall cards
- Plugin collectors: drop executables in data/plugins/, they feed `metrics`
- Makefile + GitHub Actions CI + p10k prompt segment in contrib/

See ROADMAP.md for the v0.9 horizon (TUI v2 migration headline).

## v0.9 additions

- MCP is now AI-first: Resources read state directly, Prompts ship coaching workflows, `jarvis_context_pack` gives any model full awareness in one call
- `debrief <company> <round> <grade> missed: a; b` — every real interview round feeds weakness drills back into the queue
- `offer add ...` / `offers` — India comp modeling with negotiation-leverage ranking

See ROADMAP.md for the v1.0 polish plan.

## Development

```bash
go test ./...     # 60+ tests, all deterministic, no network
go vet ./...
```

Known gaps (v0.2 candidates): FSRS parameter optimization once ~400 reviews accumulate, event-aware decay forecasting ("what will I forget before Monday"), calendar reader, Codeforces/LeetCode/GitHub metric collectors, cross-process file locking.
