# jarvis in practice — real transcripts

## Morning briefing (one-shot)
```
$ jarvis "how are we doing today"
☀ Good morning Sat Aug 22 · 80/90 min committed

UPCOMING ACTIONS
 ◦ Mon 18:00 — Salesforce callback — Riya (MTS ≥28 LPA) [hunt]

DUE
 → Derive scaled dot-product attention by hand    30m · new
 → LC 208 Implement Trie from blank file          25m · new
 … slips to tomorrow: Why divide attention scores by sqrt… (10m)

CADENCE  referral outreach… due today · weekly floor —… due today
⏳ Stability initiative — …: 24d · First blog post — Build…: 70d
```

## Graded review session
```
$ jarvis review
review session · 4 items · grades: 1 fail / 2 hard / 3 pass / 4 easy

[1/4] LC 421 Maximum XOR pair via trie [dsa] · est 30m — produce it from a blank file
show hint? [y/N] n
grade: 3
graded pass → LC 421 Maximum XOR pair via trie · next Aug 26
```

## The hunt→learning loop
```
$ jarvis "debrief amazon dsa-1 2 missed: dp on trees; graph coloring"
debrief logged: amazon DSA-1 · self-grade 2/5
generated 2 weakness drill(s) — they enter the review queue immediately

$ jarvis debrief
DEBRIEFS (1)
 amazon       dsa-1              grade 2/5 · 2 missed
   ✗ dp on trees
   ✗ graph coloring
REPEATED WEAKNESSES (fix these first):   # appears once missed twice
```

## Offer negotiation leverage
```
$ jarvis "offer add salesforce 28 3 6"
salesforce · y1 31.0 LPA · steady 37.0 LPA · in-hand ≈ ₹2.1L/mo
$ jarvis offers
OFFERS (ranked by steady-state comp)
 ...
 ⚡ leverage: <other> is 4.0L (12%) behind salesforce — ask them to close this
```

## Decay forecast before an interview
```
$ jarvis "event add google loop on thu domains dsa,math"
$ jarvis cram google loop
CRAM for 'google loop' (Thu, 5d out) · 3 items decaying below 80%
[1/3] trie drill [dsa] · predicted 61% at event
```

## AI-first MCP (any frontier model connects)
```json
{"jsonrpc":"2.0","id":1,"method":"tools/call",
 "params":{"name":"jarvis_context_pack","arguments":{}}}
→ {"briefing":"...","funnel":"...","sprint":"none"}   // one call = full awareness
```
Resources: `jarvis://briefing`, `//funnel`, `//sprint`, `//journal`.
Prompts: `prep-me-for {event}`, `plan-my-week`, `weekly-review`.

## Ops
```
$ jarvis doctor            # config + data health
$ jarvis rebalance         # diff preview; add 'apply' to persist
$ jarvis export snap.tar.gz.age --age age1...   # encrypted snapshot
$ jarvis abreport          # interleaved vs blocked recall
```
