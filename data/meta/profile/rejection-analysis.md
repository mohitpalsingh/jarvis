# Rejection Analysis — Referral & Non-Amazon Applications

> Created: Aug 21, 2026 | Source: Gmail scan of personal mailbox
> Purpose: Find patterns in why applications failed. We will grill on this later.

---

## Google — 3 referred applications, ALL rejected at resume review

| Date Applied | Role | Level | Referrer | Outcome |
|--------------|------|-------|----------|---------|
| Jul 13, 2026 | Software Engineer III, YouTube — Bengaluru | ~L5 | Vishvnath Dhakare | ❌ Jul 17 (4 days) |
| Jul 2026 | Software Engineer II, Google Ads — India | ~L4 | (via referral wave) | ❌ Jul 31 |
| Jul/Aug 2026 | Software Engineer, Cloud — Bengaluru | L3/L4 | (via referral wave) | ❌ Aug 13 |

**Rejection language (identical all 3):** *"We carefully reviewed your background and experience, and decided not to proceed with your application at this time."* — pure resume-screen, zero human contact, no recruiter call offered.

### Why these failed (ranked by confidence)

1. **Level mismatch (HIGH confidence).** SWE III (YouTube) = L5-equivalent, expects ~5-6+ YOE. Mohit: ~3 YOE. Auto-filtered before any human read the resume deeply. Even SWE II (L4) India is oversubscribed with 4-6 YOE candidates post-2024 layoffs.

2. **Domain mismatch (MEDIUM confidence).** His evidence: notifications/real-time comms (Kafka, APNS, FCAP, Redis). Applied roles: YouTube video delivery, Ads serving, Cloud infra. Zero overlap between headline projects and team domains. At resume-screen stage, relevance = survival.

3. **Referral ≠ advantage at screen stage (CONFIRMED pattern).** Referral gets you reviewed faster — it does not lower the bar. All 3 referrals were processed and rejected within days-weeks. Historical data: 7+ accepted Google referrals since 2021 (Joel Pinto ×5, Shipra Choudhary, Ashutosh Agrawal, Pranav Gaur, etc.) — never once reached a recruiter call. The referral pipeline is burned; same referrers re-inviting repeatedly adds no new signal.

4. **Resume signals calibrated for Indian IT market, not Google.** "SDE-II @ JioHotstar, Stellarnova Award, 400M users" reads well generically, but Google screeners look for: algorithmic signal (CP ratings ARE strong — CF 1337, LC 568 — are these ON the resume?), CS fundamentals, scope of ownership phrased in Google's language (led, designed, drove).

---

## Adobe — referred, rejected at screen

| Date | Role | Referrer | Outcome |
|------|------|----------|---------|
| Jul 9, 2026 | Member of Technical Staff II — Noida | Shivam | ❌ Aug 8 |
| (2nd app same window) | MTS II variant | — | ❌ Aug 18 |

MTS II ≈ 3-5 YOE band — closest-fit senior role he applied to. Still auto-rejected. Points to **resume-side filtering**, not just level math. Adobe MTS screens weigh: DSA strength proof, system design exposure, stack fit (Java/C++ heavy shop; his resume leads with Go).

---

## Non-referral ATS rejections (same period, for contrast)

| Company | Role | Days to reject |
|---------|------|----------------|
| CrowdStrike | Backend Engineer III - Cloud (senior req) | 8 |
| Twilio | SWE | 20 |
| Cloudflare | SWE Platforms & Productivity | 4 |
| Atlassian | Software Engineer | ~60 (Aug 18 verdict) |
| Notion | SWE AI Workflows / DevEx ×2 | personalized rejections |
| Amazon | 7 apps Jul 2026 batch | 1-5 (post-loop cooling flag) |

---

## THE PATTERN (condensed for grilling)

1. **Every rejection was pre-human.** Not one phone screen, recruiter chat, or hiring-manager review across ~16 rejections. The filter is the resume + ATS metadata (YOE field, level mapping, keywords).

2. **He's applying 1-2 levels above his YOE at strict-calibration companies** (Google SWE III, CrowdStrike BE III) AND getting filtered even at correct-level reqs (Adobe MTS II, Google SWE II). Conclusion: it's not only level math — the resume itself isn't converting screens.

3. **Human-channel conversion is dramatically better:** Salesforce recruiter inbound → HM shortlist + interview scheduling. Metaforms → cleared interview 1, takehome pending. Notion wrote personal notes. When a person reads his story, he advances. When an ATS reads his resume, he dies.

4. **Stack keyword risk:** Resume leads Go/Kafka/K8s. Target JDs frequently want Python/Java/React/TypeScript. ATS keyword matching may be failing him even where he has transferable skill.

5. **Amazon is cooling-off locked** until ~Dec 2026 after June loop no-hire. Stop spending referrals there.

6. **Google referral well is dry** — same referrers, repeated invites since 2021, zero conversion. Needs NEW referrers with teams actually matching his domain (notifications/messaging/real-time infra → e.g., Workspace comms, Firebase, Messages teams) OR a stronger resume first.

---

## Actionable Hypotheses (to test, in order)

- [ ] **H1: Resume fails 6-second screen.** A/B test: rewrite resume leading with algorithms/CP ratings + quantified ownership in Google verb style. Apply to 2 similar-level reqs, measure response.
- [ ] **H2: Keyword gap.** Create a Python/TS-flavored variant for full-stack-adjacent reqs; keep Go-primary for infra reqs.
- [ ] **H3: Level calibration.** Only apply where YOE band explicitly includes 3-4 years (L3/L4, SWE II, MTS I-II, E3-E4). Skip anything labeled III/Senior/L5 until 4.5+ YOE.
- [ ] **H4: Channel strategy.** Shift volume from cold ATS applies → recruiter conversations (Instahyre inbound is working — profile viewed multiple times Jul-Aug) + warm intros from NEW people.

---

*Grill session TODO: challenge each hypothesis, decide resume rewrite direction, pick next 5 target reqs.*
