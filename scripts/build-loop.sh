#!/usr/bin/env bash
# build-loop.sh — OS-level driver for unlimited-token autonomous builds.
# Survives provider timeouts, context exhaustion, harness restarts.
#
# Usage:   ./build-loop.sh <project-dir>
# Stop:    touch <project-dir>/.loop-stop   (takes effect within one iteration)
# Monitor: tail -f <project-dir>/.loop.log
#
# Env overrides:
#   RUNNER="opencode run"     harness invocation (first words; prompt appended)
#   MAX_ITERATIONS=80         hard cap
#   GAP_SECONDS=15            sleep between healthy iterations
#   BACKOFF_SECONDS=120       sleep after consecutive failures

set -u

PROJECT_DIR="${1:-}"
if [[ -z "$PROJECT_DIR" || ! -d "$PROJECT_DIR" ]]; then
  echo "usage: $0 <project-dir>" >&2
  exit 1
fi
cd "$PROJECT_DIR" || exit 1

RUNNER="${RUNNER:-opencode run}"
MAX_ITERATIONS="${MAX_ITERATIONS:-80}"
GAP_SECONDS="${GAP_SECONDS:-15}"
BACKOFF_SECONDS="${BACKOFF_SECONDS:-120}"
STOP_FILE=".loop-stop"
LOG_FILE=".loop.log"
LOCK_FILE=".loop.lock"
STATE_FILE="build-state.json"

mkdir -p "$(dirname "$LOCK_FILE")"
if ! mkdir "$LOCK_FILE" 2>/dev/null; then
  echo "loop already running (lockfile $LOCK_FILE exists)" | tee -a "$LOG_FILE"
  exit 1
fi
trap 'rmdir "$LOCK_FILE" 2>/dev/null' EXIT

CONTINUATION_PROMPT='You are continuing an autonomous build under the build-with-unlimited-tokens protocol. Steps: (1) cd into the project and read build-state.json. (2) git log --oneline -15 and run the verify command (go build ./... && go vet ./... && go test ./...) — if RED, fixing it is your immediate task. (3) Pick the FIRST feature with passes:false and complete exactly that one feature this session: implement, verify, flip passes to true, commit descriptively, append a line to PROGRESS.md. (4) Leave the tree green. Do not ask questions. Do not stop early. Do not touch features other than yours. If genuinely everything passes, run the full sweep (build/vet/fmt/test + smoke the binary) before considering done:true.'

echo "=== loop started $(date) runner='$RUNNER' max=$MAX_ITERATIONS ===" >> "$LOG_FILE"

consecutive_failures=0
iter=0
while (( iter < MAX_ITERATIONS )); do
  (( iter++ )) || true

  if [[ -f "$STOP_FILE" ]]; then
    echo "=== stop file detected at iteration $iter ===" >> "$LOG_FILE"
    break
  fi

  if command -v jq >/dev/null 2>&1; then
    if jq -e '.done == true' "$STATE_FILE" >/dev/null 2>&1; then
      echo "=== DONE flag set at iteration $iter ===" >> "$LOG_FILE"
      break
    fi
  else
    if grep -q '"done"[[:space:]]*:[[:space:]]*true' "$STATE_FILE" 2>/dev/null; then
      echo "=== DONE flag set at iteration $iter (grep) ===" >> "$LOG_FILE"
      break
    fi
  fi

  echo "--- iteration $iter $(date +%H:%M:%S) ---" >> "$LOG_FILE"
  if $RUNNER "$CONTINUATION_PROMPT" >> "$LOG_FILE" 2>&1; then
    consecutive_failures=0
    sleep "$GAP_SECONDS"
  else
    (( consecutive_failures++ )) || true
    echo "!!! runner failed ($consecutive_failures in a row)" >> "$LOG_FILE"
    if (( consecutive_failures >= 6 )); then
      echo "=== aborting: 6 consecutive failures ===" >> "$LOG_FILE"
      break
    fi
    sleep "$BACKOFF_SECONDS"
  fi
done

echo "=== loop ended $(date) after $iter iterations ===" >> "$LOG_FILE"
