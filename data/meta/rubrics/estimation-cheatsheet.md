# Estimation Cheat Sheet — The Numbers That Justify Designs

> "Scale dictates tech" (L5 guide). This file = the math you do in minutes, from memory. Practice until each section is a 60-second exercise.

---

## 1. Powers & latencies (memorize cold)

```
Powers of 2:  2^10=1K   2^20=1M   2^30=1B   2^32≈4.3B   2^40=1T
Powers of 10: 1K=10³    1M=10⁶    1B=10⁹    1T=10¹²
```

| Operation | Latency |
|---|---|
| L1 cache ref | ~1 ns |
| Mutex lock/unlock | ~25 ns |
| Main memory ref | ~100 ns |
| SSD random read | ~150 µs |
| Same-DC network RTT | ~0.5 ms |
| Cross-continent RTT | ~150 ms |
| Disk seek | ~10 ms |

**Rules of thumb:** memory read : SSD ≈ 1 : 1,000 · memory : cross-DC ≈ 1 : 5,000

## 2. QPS math patterns

```
avg QPS  = daily requests / 86,400        (round: /100K for sanity)
peak     = avg × 3–5                      (state assumption explicitly)
writes/sec example: 1B notifications/day → 1e9/86400 ≈ 11.6K/s avg → peak ~40–50K/s
```

## 3. Storage math patterns

```
Row size = Σ field bytes (+ overhead ~×1.3)
Daily storage = rows/day × row size
1 KB × 1B rows = 1 TB          (the anchor conversion)
3-year retention multiplies by ~1000 days
```
Worked: notification record 500 B × 1B/day = 500 GB/day → ~180 TB/year → partition/shard + TTL.

## 4. Bandwidth math

```
GB/s needed = QPS × object size
Video: 1080p ≈ 5 Mbps ⇒ 100K concurrent viewers ≈ 50 Gbps egress → CDN is mandatory, origin serves only misses
```

## 5. Cache sizing

```
Working set ≈ hot_users × item_size
Hit-rate economics: hit% × DB-cost-avoided vs cache cost; even 80% hit on expensive query pays
TTL vs invalidation: freshness requirement decides (your FCAP 7-day TTL argument)
Sharded Redis memory: keys × avg entry × replication factor × 1.5 overhead
```

## 6. Server/instance estimation

```
CPU-bound: cores × RPS-per-core (a Go service: ~1K simple RPS/core is a defensible line)
Memory-bound: connections × per-conn MB
Rule: state your assumed instance class and derive count; never pull server counts from air
```

## 7. Availability math ("the nines")

| Uptime | Downtime/year |
|---|---|
| 99% | 3.65 days |
| 99.9% | 8.7 hours |
| 99.99% | 52 minutes |
| 99.999% | 5.2 minutes |

Serial dependency multiplies unavailability: two 99.9% services in path → ~99.8%. Say this when interviewer adds "critical" hops.

## 8. Consistency numbers worth citing

- Eventual consistency typical convergence: ms–seconds
- Quorum (N=3, R=W=2): tolerates 1 node failure while staying consistent
- Strong consistency cost: sync replication adds cross-AZ RTT (~1–2ms) to every write

---

## Drill protocol (do this weekly, 10 min)

Pick any random system (parking garage, ticket booking, chat app) and produce in writing:
1. DAU guess → peak QPS (write the division)
2. Storage/day with retention
3. One bandwidth number
4. Cache working-set estimate
5. Instance count with stated per-core assumption

Speed target: under 5 minutes, all five, with units. This skill alone lifts HLD rounds a full band.
