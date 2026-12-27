#!/usr/bin/env bash
# Tests scripts/setup-cloud-session.sh with a stub `go` that records its working directory and arguments.
# The temporary directory is left for the OS to clean up.
set -euo pipefail

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
script="$root/scripts/setup-cloud-session.sh"
work="$(mktemp -d)"

cat > "$work/go" <<'STUB'
#!/usr/bin/env bash
echo "$PWD: $*" >> "$GO_CALLS"
[ "$*" != "${GO_FAILS_ON:-}" ]
STUB
chmod +x "$work/go"
export GO_CALLS="$work/calls" PATH="$work:$PATH"

# fail <message>: reports the failed case and stops.
fail() {
  echo "FAIL: $1" >&2
  exit 1
}

for remote in "" false; do
  : > "$GO_CALLS"
  CLAUDE_CODE_REMOTE="$remote" bash "$script" || fail "outside a cloud session: non-zero exit"
  [ ! -s "$GO_CALLS" ] || fail "outside a cloud session (CLAUDE_CODE_REMOTE='$remote'): go was called"
done
: > "$GO_CALLS"
env -u CLAUDE_CODE_REMOTE bash "$script" || fail "CLAUDE_CODE_REMOTE is not set: non-zero exit"
[ ! -s "$GO_CALLS" ] || fail "CLAUDE_CODE_REMOTE is not set: go was called"
echo "PASS: does nothing outside a cloud session"

: > "$GO_CALLS"
(cd / && CLAUDE_CODE_REMOTE=true bash "$script") || fail "cloud session: non-zero exit"
grep -qxF "$root: mod download" "$GO_CALLS" || fail "cloud session: modules were not downloaded in the repository"
grep -qxF "$root: tool gqlgen version" "$GO_CALLS" || fail "cloud session: gqlgen was not built"
echo "PASS: prepares Go and gqlgen in a cloud session"

if CLAUDE_CODE_REMOTE=true GO_FAILS_ON="mod download" bash "$script"; then
  fail "a failed download was reported as success"
fi
echo "PASS: reports a failed download"
