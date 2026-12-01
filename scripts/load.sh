#!/bin/sh
set -eu
seconds=${1:-30}
case "$seconds" in ''|*[!0-9]*|0) echo "Usage: $0 [positive seconds]" >&2; exit 2;; esac
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT HUP INT TERM
# Four workers, each issuing approximately five requests per second.
worker() {
    end=$(( $(date +%s) + seconds ))
    while [ "$(date +%s)" -lt "$end" ] && { [ -z "${STOP_FILE:-}" ] || [ ! -e "$STOP_FILE" ]; }; do
        code=$(curl -sS -o /dev/null -w '%{http_code}' --max-time 3 http://localhost:8081/hello 2>/dev/null) || code=000
        printf '%s\n' "$code" >> "$tmp/$1"
        sleep 0.2
    done
}
for n in 1 2 3 4; do worker "$n" & done
wait
count=$(cat "$tmp"/* | wc -l | tr -d ' ')
failed=$(awk '$0 != "200" {n++} END {print n+0}' "$tmp"/*)
echo "Total requests: $count; non-200 responses: $failed"
[ "$count" -gt 0 ] && [ "$failed" -eq 0 ]
