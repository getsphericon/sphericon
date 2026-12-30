#!/bin/bash
# [DEBUG-4245] debug4245.sh <log> [DEBUG4245_VAR=value ...]: one measurement of issue #4245, its lines on stdout.
# Waits until the 5-minute load average is at most twice the cores, and keeps a Mac awake while it runs.
log=$1; shift
cd "$(dirname "$0")/../.." || exit 1
cores=$(getconf _NPROCESSORS_ONLN)
until uptime | sed 's/.*load averages*: //' | tr -d , | awk -v m=$((2 * cores)) '{ exit !($2 + 0 <= m) }'; do sleep 10; done
awake=(); command -v caffeinate >/dev/null && awake=(caffeinate -i)
env DEBUG4245=1 "$@" "${awake[@]}" mise run test -- ./internal/app -run TestDebug4245 -count=1 -v -timeout 10m > "$log" 2>&1
code=$?
echo "== $(basename "$log" .log) $* exit $code"
grep -E "RESULT|FAIL|panic" "$log" | sed 's/.*RESULT //' | cut -c1-900
[ $code -eq 0 ] || tail -40 "$log"
