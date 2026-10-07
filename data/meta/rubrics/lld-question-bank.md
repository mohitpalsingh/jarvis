# Low-Level Design Question Bank

## How to Practice

### Concept Questions
1. Say `"lld concepts"`
2. I'll ask you conceptual questions (SOLID, patterns, principles)
3. Type your answer
4. I'll evaluate clarity, accuracy, and examples

### Implementation Problems
1. Say `"lld practice"` or `"lld implementation"`
2. I'll give you a design problem
3. You have **45 minutes** (set a timer)
4. Identify classes, relationships, write key code
5. I'll evaluate against OOD principles

---

## Concept Question Categories

### SOLID Principles
| Principle | Question Type |
|-----------|---------------|
| Single Responsibility | "What is SRP? Give an example of violation and fix." |
| Open/Closed | "How would you add new functionality without modifying existing code?" |
| Liskov Substitution | "When does inheritance violate LSP? Example?" |
| Interface Segregation | "What's wrong with fat interfaces? How to fix?" |
| Dependency Inversion | "Explain DI with a real example from your experience." |

### Design Patterns (from Head First)
| Pattern | Type | When Asked |
|---------|------|------------|
| Strategy | Behavioral | Payment methods, sorting algorithms |
| Observer | Behavioral | Event systems, notifications |
| Decorator | Structural | Adding features dynamically |
| Factory | Creational | Object creation abstraction |
| Singleton | Creational | Config, logging, connection pools |
| Adapter | Structural | Legacy integration |
| Command | Behavioral | Undo/redo, task queues |
| State | Behavioral | Vending machine, order status |

### Other Concepts
- Composition vs Inheritance
- Coupling vs Cohesion
- DRY, KISS, YAGNI
- Immutability benefits
- When to use abstract class vs interface

---

## Implementation Problem Bank

### Tier 1: Must Know (Asked Frequently)
| # | Problem | Key Concepts |
|---|---------|--------------|
| 1 | Parking Lot | Inheritance, factory, strategy |
| 2 | LRU Cache | HashMap + DLL, O(1) operations |
| 3 | Elevator System | State pattern, scheduling |
| 4 | Tic-Tac-Toe | Board representation, win detection |
| 5 | Vending Machine | State pattern, inventory |
| 6 | Library Management | CRUD, relationships, search |

### Tier 2: Common
| # | Problem | Key Concepts |
|---|---------|--------------|
| 7 | Hotel Booking | Availability, locking, pricing |
| 8 | Snake and Ladder | Game loop, dice, board |
| 9 | Splitwise | Expense splitting, simplification |
| 10 | File System | Composite pattern, tree structure |
| 11 | Logger System | Singleton, chain of responsibility |
| 12 | Chess | Piece hierarchy, move validation |

### Tier 3: Advanced
| # | Problem | Key Concepts |
|---|---------|--------------|
| 13 | Cricbuzz/Scorecard | Observer, real-time updates |
| 14 | Rate Limiter (OOD) | Strategy pattern, token bucket |
| 15 | Notification Service | Factory, strategy, observer |
| 16 | Cab Booking (OOD) | Matching, state, pricing |

---

## Implementation Answer Template

When practicing, structure your answer as:

```
## 1. Requirements Clarification (3 min)
- What entities exist?
- What operations needed?
- Any constraints?

## 2. Core Classes & Relationships (10 min)
- List main classes
- Draw relationships (has-a, is-a)
- Identify patterns to use

## 3. Class Diagram / Structure (5 min)
- Key attributes and methods
- Interfaces and abstract classes

## 4. Implementation (20 min)
- Write key classes in C++/Go
- Focus on core logic, not boilerplate

## 5. Extensibility Discussion (5 min)
- How to add new features?
- What patterns enable this?
```

---

## Evaluation Rubric

| Criteria | Weight | What I Look For |
|----------|--------|-----------------|
| Requirements | 10% | Did you clarify scope? |
| Class Design | 30% | Right abstractions? Clean hierarchy? |
| SOLID Compliance | 25% | Principles followed? |
| Pattern Usage | 20% | Appropriate patterns? Not over-engineered? |
| Code Quality | 15% | Clean, readable, extensible? |

---

## Your Relevant Experience (Use in Answers)

> From L5 Guide: Google looks for "Systems Thinking" even in coding. Production-grade rigor, modularity, and clean code are the differentiators.

- **Notification Service**: Built APNS client at Hotstar (maps to Observer + Strategy)
- **Event Processing**: Kafka consumers (maps to Command pattern)
- **Scorecard System**: Real-time updates (Observer pattern in action)
- **FCAP/Rate Limiting**: Redis-based sliding window (maps to Strategy pattern, Token Bucket)

**LLD Interview Tip:** When designing, think about how your classes would be tested in isolation. If you can't unit-test a class without spinning up the whole system, your design violates SRP or has tight coupling.

---

*Say "lld concepts" for theory questions*
*Say "lld practice" for implementation problems*
