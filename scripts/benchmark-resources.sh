#!/usr/bin/env bash
set -euo pipefail

if [[ $# -eq 0 ]]; then
  echo "usage: $0 -- <server command>" >&2
  exit 2
fi

shift_if_separator() {
  if [[ ${1:-} == "--" ]]; then
    shift
  fi
  printf '%s\0' "$@"
}

mapfile -d '' server_command < <(shift_if_separator "$@")
"${server_command[@]}" >/tmp/grpc-benchmark-server.log 2>&1 &
server_pid=$!
resource_log=$(mktemp)
cleanup() {
  kill "$server_pid" 2>/dev/null || true
  rm -f "$resource_log"
}
trap cleanup EXIT

sleep 1
(
  while kill -0 "$server_pid" 2>/dev/null; do
    ps -p "$server_pid" -o %cpu=,rss= | awk '{print strftime("%H:%M:%S"), $1, $2}' >>"$resource_log"
    sleep 1
  done
) &
sampler_pid=$!

if [[ -n ${LOAD_TESTER:-} ]]; then
  set +e
  "$LOAD_TESTER" -workers="${WORKERS:-100}" -duration="${DURATION:-10s}"
  load_status=$?
  set -e
else
  set +e
  go run ./grpc-load -workers="${WORKERS:-100}" -duration="${DURATION:-10s}"
  load_status=$?
  set -e
fi
kill "$server_pid" 2>/dev/null || true
wait "$sampler_pid" 2>/dev/null || true

awk '
  { cpu += $2; if ($2 > max_cpu) max_cpu = $2; if ($3 > max_rss) max_rss = $3; samples++ }
  END { if (samples) printf "resource_samples=%d avg_cpu_percent=%.2f max_cpu_percent=%.2f peak_rss_kib=%d\n", samples, cpu / samples, max_cpu, max_rss }
' "$resource_log"
exit "$load_status"
