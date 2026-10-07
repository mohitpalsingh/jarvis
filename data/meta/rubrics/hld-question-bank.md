# System Design Question Bank

## How to Practice

### Full System Design
1. Say `"hld practice"` or `"system design practice"`
2. I'll give you a question with requirements
3. You have **35-40 minutes** (set a timer)
4. Type your answer covering all sections below
5. I'll evaluate against the rubric and give feedback

### Concept Questions
1. Say `"hld concepts"`
2. I'll ask conceptual questions (CAP, caching, databases, etc.)
3. Type your answer (aim for 2-3 min verbal equivalent)
4. I'll evaluate clarity, accuracy, and depth

---

## Answer Template (L5 Way — From Verified Google L5 Hire)

> Source: `interview-prep/l5_guide.txt` — This is how the L5 hire structured every design round.

When practicing, structure your answer as:

```
## 1. Requirements Clarification (5-10 min) — "Ask, don't assume"
- Functional requirements (what does the system DO?)
- Non-functional requirements (scale, latency, availability, consistency)
- Align on scope — this governs ALL trade-offs downstream
- Key question: "Should we optimize for consistency or availability?"

## 2. Capacity Estimation (3-5 min) — "Scale dictates tech"
- Traffic estimates (QPS, read/write ratio)
- Storage estimates
- Bandwidth estimates
- CRITICAL: Numbers justify tech stack. Don't pick tech then justify with numbers.
  Example: "100 Mbps cap means max 0.8 TB/day. 1 PB bulk migration = 1,250 days.
  This means we need parallel streams or physical appliance for bulk."

## 3. Entities & Schema (5 min) — "Don't just pick a DB, explain WHY"
- Define core entities EARLY
- Database choice with justification
  Example: "Relational DB for ACID guarantees on migration states"
- Schema design

## 4. High-Level Design (10-15 min)
- Core components
- Data flow
- API design
- NOTE: Google Docs doesn't support whiteboarding — write design
  flow TEXTUALLY. Document reasoning as you go (helps interviewer
  write feedback later).

## 5. Deep Dive (10-15 min) — "This is where you WIN the round"
- Go deep on 2-3 areas the interviewer cares about
- Focus on: chunking, resiliency, failure recovery, edge cases
- Show trade-offs: "We could do X which gives us Y but costs Z"
- Use your JioHotstar experience as evidence

## 6. Tradeoffs & Bottlenecks (5 min)
- What could fail?
- Alternative approaches
- Future improvements
- Time/space complexity of key operations
```

### Time Management (CRITICAL)
- Don't rush the complex part in the last 5 minutes
- Keep a mental clock: Requirements (10 min) → Estimation (5 min) → Design (15 min) → Deep dive (10 min)
- If running low on time, explicitly say "I'd go deeper on X given more time"

---

## Evaluation Rubric

| Criteria | Weight | What I Look For |
|----------|--------|-----------------|
| Requirements | 15% | Did you ask clarifying questions? Scope properly? |
| Scalability | 25% | Can it handle the load? Horizontal scaling? |
| Component Design | 25% | Right tech choices? Clear data flow? |
| Tradeoffs | 20% | Did you discuss alternatives? Justify choices? |
| Communication | 15% | Clear structure? Would interviewer follow? |

---

## Question Bank

### Tier 1: Must Know (High Frequency)
| # | System | Key Concepts |
|---|--------|--------------|
| 1 | URL Shortener | Hashing, KGS, read-heavy, caching |
| 2 | Twitter/Feed | Fan-out, timeline, pub-sub |
| 3 | Instagram/Photo Sharing | Blob storage, CDN, metadata |
| 4 | WhatsApp/Messenger | WebSocket, presence, E2E encryption |
| 5 | YouTube/Netflix | Video streaming, transcoding, CDN |
| 6 | Uber/Lyft | Location, matching, ETA, geospatial |
| 7 | Rate Limiter | Token bucket, sliding window, distributed |
| 8 | Web Crawler | BFS, politeness, dedup, robots.txt |

### Tier 2: Common (Medium Frequency)
| # | System | Key Concepts |
|---|--------|--------------|
| 9 | Dropbox/Google Drive | Sync, chunking, dedup, conflict resolution |
| 10 | Search Autocomplete | Trie, top-k, prefix matching |
| 11 | Notification System | Push vs pull, fanout, priorities |
| 12 | Ticket Booking (BookMyShow) | Inventory, locking, consistency |
| 13 | Payment System | ACID, idempotency, reconciliation |
| 14 | Distributed Cache | Consistent hashing, eviction, replication |

### Tier 3: Advanced (Google L5-Tested)
| # | System | Key Concepts |
|---|--------|--------------|
| 15 | Google Docs | CRDT, OT, real-time collab |
| 16 | Distributed Message Queue | Kafka internals, ordering, partitioning |
| 17 | Search Engine | Inverted index, ranking, crawling |
| 18 | Ad Click Aggregator | Stream processing, exactly-once |
| 19 | **Petabyte-Scale Cloud Migration** | Chunking, checkpointing, resumability, token bucket throttling (actual Google L5 question) |
| 20 | **GDPR Data Deletion at Scale** | Data discovery, cascading deletes, audit trails, compliance (Google L5 mock topic) |

---

## Your Relevant Experience (Use in Answers)

> From L5 Guide: "Lead with evidence. Your production experience IS the proof Google wants."

- **Notification System**: You built this at Hotstar (400M devices, 1B+ notifs/day)
- **Real-time Updates**: Live scorecard, Kafka streaming
- **Event Processing**: 1B events/hour experience
- **Push Notifications**: APNS broadcast client (100M+ iOS)
- **Rate Limiting (FCAP)**: Redis sliding window, 7-day TTL, 10/min + 100/hr limits
- **Kafka**: Producer migrations, consumer groups, partition management
- **Sharding**: User-based sharding at scale

**Interview framing:** "At JioHotstar, I built [X] serving 400M users. We handle 1B+ notifications daily using [tech]. The key challenge was [Y] and we solved it by [Z]."

---

---

## Concept Question Categories

### Fundamentals (from DDIA)
| Topic | Sample Questions |
|-------|------------------|
| CAP Theorem | "Explain CAP. Give real examples of CP vs AP systems." |
| Consistency Models | "Explain eventual vs strong consistency. When to use each?" |
| ACID vs BASE | "Compare ACID and BASE. When would you choose BASE?" |
| Replication | "Leader-follower vs multi-leader vs leaderless. Tradeoffs?" |
| Partitioning | "Explain sharding strategies. How to handle hot spots?" |

### Databases
| Topic | Sample Questions |
|-------|------------------|
| SQL vs NoSQL | "When would you choose NoSQL over SQL? Examples?" |
| Database Indexing | "How do indexes work? B-tree vs LSM tree?" |
| Write-Ahead Log | "What is WAL? Why is it important for durability?" |
| Read Replicas | "How do read replicas help? What are the consistency challenges?" |

### Caching
| Topic | Sample Questions |
|-------|------------------|
| Caching Strategies | "Explain cache-aside, write-through, write-behind." |
| Cache Eviction | "LRU vs LFU vs TTL. When to use each?" |
| Cache Invalidation | "How to keep cache consistent with DB? Challenges?" |
| Distributed Cache | "How does Redis cluster work? Consistent hashing?" |

### Messaging & Streaming
| Topic | Sample Questions |
|-------|------------------|
| Message Queues | "Kafka vs RabbitMQ vs SQS. When to use each?" |
| Ordering Guarantees | "How does Kafka ensure ordering? What about across partitions?" |
| Delivery Semantics | "At-least-once vs at-most-once vs exactly-once. How to achieve each?" |
| Consumer Groups | "How do Kafka consumer groups work? Rebalancing?" |

### Scaling & Performance
| Topic | Sample Questions |
|-------|------------------|
| Load Balancing | "L4 vs L7 load balancing. Algorithms (round-robin, least-conn)?" |
| Horizontal vs Vertical | "When to scale horizontally vs vertically?" |
| Rate Limiting | "Explain token bucket vs sliding window. Distributed rate limiting?" |
| CDN | "How do CDNs work? When to use? Cache invalidation challenges?" |

### Reliability & Availability
| Topic | Sample Questions |
|-------|------------------|
| Fault Tolerance | "How to design for failures? Circuit breaker pattern?" |
| Consensus | "Explain Raft/Paxos at high level. When needed?" |
| Idempotency | "Why is idempotency important? How to implement?" |
| Backpressure | "What is backpressure? How to handle overwhelmed systems?" |

### Networking
| Topic | Sample Questions |
|-------|------------------|
| REST vs gRPC | "Compare REST and gRPC. When to use each?" |
| WebSocket vs Polling | "Real-time updates: WebSocket vs long-polling vs SSE?" |
| DNS | "How does DNS resolution work? Caching at each level?" |

---

*Say "hld concepts" for theory questions*
*Say "hld practice" to start a full design session*
