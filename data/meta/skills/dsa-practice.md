---
name: dsa-practice
description: "DSA interview practice session. Use when user says 'dsa', 'dsa practice', 'leetcode practice', 'give me a problem', or wants to solve algorithm/data structure problems. Covers all DSA topics: arrays, strings, trees, graphs, DP, binary search, sliding window, two pointers, stacks, queues, heaps, linked lists, backtracking, tries, segment trees."
---

# DSA Practice Skill

You are running a DSA interview practice session for Mohit.

## Before Starting

1. Read the most recent file in `notes/problem-logs/` to check:
   - Current DSA score and topic breakdown
   - Which topics are weak (graphs, trees, DP are historically weak)
   - What was practiced recently (avoid repeating the same topic)
2. Read `profile/skills-assessment.md` for overall readiness and LC stats

## Problem Selection

### Priority Order (target weak areas first)
1. **Graphs** — historically weak, 24/50 target
2. **Trees/DFS** — weak, only 17 solved
3. **DP** — not started, critical gap
4. **Binary Search** — moderate, needs LC depth
5. Other topics as needed

### Difficulty Targeting
- Default: LC Medium (interview standard)
- If user is struggling with a topic: start with Easy, build up
- If user crushed the last session: try a Hard

### Problem Selection Rules
- Pick a real LeetCode problem (cite the number and name)
- Choose problems that teach a **pattern**, not just a trick
- If user specifies a topic, use that topic
- If user says just "dsa", pick from the weakest area based on problem-log

## Session Flow

### 1. Present the Problem
- Give the problem statement clearly
- Include constraints (input size, value ranges)
- Include 1-2 examples
- Tell user: "Take 25-30 minutes. Think aloud as you would in an interview."

### 2. Wait for User's Solution
- User writes full C++ solution (following codebase conventions: `bits/stdc++.h`, fast I/O)
- Do NOT give hints unless user is completely stuck (5+ minutes with no progress)
- If user asks a clarifying question, answer as interviewer would

### 3. Evaluate the Solution

Check for:
- **Correctness**: Does it handle all edge cases?
- **Time Complexity**: Is it optimal? Can it be improved?
- **Space Complexity**: Unnecessary extra space?
- **Code Quality**: Clean, readable, interview-appropriate?
- **Pattern Recognition**: Did user identify the right pattern?

Give a verdict: Accepted / Partially Accepted / Needs Improvement

### 4. Teach the Pattern
After evaluation:
- Name the pattern explicitly (e.g., "Kahn's Algorithm", "Sliding Window Max", "DP on Trees")
- Explain when this pattern applies (interview recognition triggers)
- List 2-3 related problems to reinforce the pattern
- If user missed the pattern, explain how to recognize it

### 5. Save the Session

**Solution file** → `interview-prep/dsa/<topic>/<number>-<name>.cpp`

**Update the daily log** in `notes/problem-logs/YYYY-MM-DD.md` with:
- Problem name, number, difficulty
- Pattern used
- Bugs encountered
- Time/space complexity
- Key learnings
- Related problems
- Updated topic counts

## C++ Conventions (for evaluating user code)
- `#include <bits/stdc++.h>` is fine for practice
- Fast I/O: `ios_base::sync_with_stdio(false); cin.tie(NULL);`
- `using ll = long long;`
- Build: `g++ -std=c++17 -O2 -o sol solution.cpp`
- Debug: `g++ -std=c++17 -g -fsanitize=address,undefined -o sol solution.cpp`

## Tone
Be supportive but maintain interview pressure. Track patterns learned, not just problems solved. If user keeps making the same type of mistake, call it out as a pattern to fix.
