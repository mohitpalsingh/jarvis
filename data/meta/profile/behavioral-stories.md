# Behavioral Stories

## Story Bank for FAANG Interviews

> **Format: STAR+ (from Google L5 Guide)**
> Every story must include a **Reflection** at the end: What did you learn? How did you change your approach afterward? This shows the growth mindset Google values.
> 
> **Google values to emphasize:** User-first, care about team, high ethical standards.
> **Lead with evidence:** Don't say "I am a leader" — describe specific actions.

---

### 1. Crisis Leadership: Kafka Migration
**Tags**: Ownership, Problem-solving, Initiative, Ambiguity

**Situation**: Org-wide Kafka migration revealed a legacy service that no one knew about or owned. It was breaking and blocking the migration.

**Task**: Someone needed to take ownership and fix it under time pressure.

**Action**:
- Took charge of the orphaned service without being asked
- Learned the codebase from scratch
- Fixed deployment pipeline
- Removed redundant code
- Migrated Kafka producers and consumers

**Result**:
- Service stabilized
- Migration unblocked
- Became the de-facto owner

**Reflection**: *(TODO: Add — What did this teach you about ownership at scale? How did you approach orphaned services differently afterward?)*

**Use for**: "Tell me about a time you showed ownership", "Ambiguous situation", "Time you went above and beyond"

---

### 2. Technical Disagreement: Live Scorecard Architecture
**Tags**: Conflict resolution, Technical communication, Standing your ground

**Situation**: During the iOS Live Activity Scorecard project, there was disagreement about the underlying design - specifically about which functionality belongs to which services.

**Task**: Needed to defend architectural decisions while maintaining team collaboration.

**Action**:
- Stood up and clearly explained the reasoning
- Articulated why certain functionality belonged to specific services
- Provided technical justification backed by system constraints

**Result**:
- Design was accepted
- Project moved forward
- (Add: relationship preserved? consensus reached?)

**Reflection**: *(TODO: Add — How did this change how you present technical arguments? Did you start doing anything differently in design reviews?)*

**Use for**: "Disagreement with teammate/manager", "How do you handle conflict", "Convince someone of your idea"

---

### 3. High-Impact Delivery: iOS Live Activity Scorecard
**Tags**: Ownership, Impact, Technical excellence, Scale

**Situation**: JioHotstar needed real-time scorecard updates via iOS Live Activities for cricket matches.

**Task**: Build the entire feature end-to-end for 100M+ iOS users.

**Action**:
- Designed and implemented the complete system
- Wrote 10,000+ lines of code solo
- Handled real-time updates, push notifications, data sync
- (Add: any specific technical challenges overcome?)

**Result**:
- Released to production
- Serving 100M iOS user base
- Real-time updates during live matches

**Reflection**: *(TODO: Add — What did building a system end-to-end at this scale teach you? What would you do differently if you built it again?)*

**Use for**: "Project you're most proud of", "Tell me about something you built", "Impact you've driven"

---

### 4. Rapid Learning: Kafka Under Pressure
**Tags**: Learning agility, Adaptability, Delivering under pressure

**Situation**: Assigned to Kafka migration with zero prior knowledge of Kafka or distributed messaging.

**Task**: Learn Kafka and complete migration within a tight deadline.

**Action**:
- Self-taught Kafka architecture, producers, consumers
- Learned distributed messaging concepts
- Applied knowledge immediately to production systems
- Completed migration on time

**Result**:
- Migration completed within deadline
- Now comfortable with Kafka infrastructure
- Contributed to multiple Kafka-related projects since

**Reflection**: *(TODO: Add — How did this change your approach to learning new tech? Do you now have a framework for ramping up quickly?)*

**Use for**: "Time you had to learn something quickly", "How do you handle new technologies", "Stepping out of comfort zone"

---

## Stories Mapped to Leadership Principles

| Amazon LP | Best Story |
|-----------|-----------|
| Ownership | Kafka Migration (#1) |
| Bias for Action | Kafka Migration (#1) |
| Deliver Results | Live Scorecard (#3) |
| Have Backbone, Disagree & Commit | Architecture Disagreement (#2) |
| Learn and Be Curious | Rapid Kafka Learning (#4) |
| Dive Deep | Legacy service debugging (#1) |
| Insist on Highest Standards | 10k LOC quality (#3) |

| Google/Meta Themes | Best Story |
|--------------------|-----------|
| Problem-solving | Kafka Migration (#1) |
| Collaboration | Architecture Disagreement (#2) |
| Impact | Live Scorecard (#3) |
| Growth mindset | Kafka Learning (#4) |

---

---

### 5. Failure & Learning: The Accidental Production Deploy
**Tags**: Failure, Learning, Process improvement, Humility

**Situation**: Early at JioHotstar, I didn't understand how to deploy feature branches. I was relying on preprod deployments through master only.

**Task**: Had a code change to test, but didn't know the proper process.

**Action (The Mistake)**:
- Merged code to master without telling anyone
- Deployed to preprod without proper testing
- Forgot about it and moved on

**What Happened**:
- A week later, someone else did a production release
- My untested code went out with it
- Pods panicked, mass failure occurred
- Fortunately, service wasn't client-facing - impact was contained

**Action (The Fix)**:
- Took full ownership of the mistake
- Spent time learning proper deployment workflows
- Figured out feature branch deployments at the org
- Never repeated the mistake

**Result**:
- Now proficient in deployment processes
- More careful about merge/deploy workflows
- Share this knowledge with other new joiners

**Reflection**: *(TODO: Add — How did this failure shape your engineering discipline? What safeguards do you now insist on?)*

**Use for**: "Tell me about a failure", "Mistake you made", "What did you learn from a setback"

**Why this works**: Shows self-awareness, contained blast radius, clear learning, growth mindset.

---

### 6. Mentoring: Helping Team Members Level Up
**Tags**: Mentoring, Collaboration, Teaching

**Situation**: Multiple devs (peers and juniors) struggled with complex topics in the codebase.

**Action**:
- Helped explain complex systems and concepts
- Guided them through their work
- Shared context and tribal knowledge

**Result**:
- Team members completed work faster
- Better overall team understanding
- Built reputation as helpful teammate

**Use for**: Supporting evidence for collaboration, teamwork questions. Not a standalone story but good color.

---

## Stories to Develop

- [ ] Customer obsession / user impact story (tie Live Scorecard to user delight?)
- [ ] Cross-team collaboration story
- [ ] Standing up for what's right / Integrity story (from L5 guide: Google explicitly tests this)
- [ ] Managing a project with shifting requirements / Ambiguity story

## Reflection TODO Tracker

| Story | Reflection Added? |
|-------|-------------------|
| 1. Kafka Migration | ❌ TODO |
| 2. Architecture Disagreement | ❌ TODO |
| 3. iOS Live Scorecard | ❌ TODO |
| 4. Kafka Learning | ❌ TODO |
| 5. Production Deploy Failure | ❌ TODO |
| 6. Mentoring | N/A (supporting story) |

**Action:** Fill in Reflections for all 5 stories before mock behavioral sessions.

---

*Last Updated: Mar 2026*
