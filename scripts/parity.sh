#!/usr/bin/env bash
# Checks that the native (Go) build and the Node build produce identical output.
#
#   scripts/parity.sh <go-binary> <year> <repo> [repo ...]
#
# Compares the HTML byte for byte and the --json stats (minus generatedAt) for
# several option sets. Exits non-zero on the first difference.
set -euo pipefail
set -f # option values like *.md must reach the programs unexpanded

# On Windows (Git Bash) hand Node and Go native paths, not /c/... ones.
native() { if command -v cygpath > /dev/null; then cygpath -m "$1"; else printf '%s' "$1"; fi; }

bin="$1"; year="$2"; shift 2
root="$(native "$(cd "$(dirname "$0")/.." && pwd)")"
work="$(native "$(mktemp -d)")"
trap 'rm -rf "$work"' EXIT
repos=()
for r in "$@"; do repos+=("$(native "$r")"); done

variants=(
  "-l en"
  "-l ru -t midnight"
  "-l en -t sunny --anonymize --top 3"
  "-l ru -t $root/examples/brand-theme.json --accent #ff0066 --title Hello --outro Bye"
  "-l en --include-bots --no-default-excludes -x *.md -x docs/**"
)

fail=0
for v in "${variants[@]}"; do
  # shellcheck disable=SC2206
  opts=($v)
  node "$root/bin/git-wrapped.js" "${repos[@]}" -y "$year" -q -o "$work/js.html" --json "$work/js.json" "${opts[@]}"
  "$bin" "${repos[@]}" -y "$year" -q -o "$work/go.html" --json "$work/go.json" "${opts[@]}"
  if ! cmp -s "$work/js.html" "$work/go.html"; then
    echo "✗ HTML differs [$v]"; diff <(tr '>' '\n' < "$work/js.html") <(tr '>' '\n' < "$work/go.html") | head -20; fail=1
  fi
  if ! diff <(grep -v '"generatedAt"' "$work/js.json") <(grep -v '"generatedAt"' "$work/go.json") > "$work/json.diff"; then
    echo "✗ JSON differs [$v]"; head -20 "$work/json.diff"; fail=1
  fi
  # Re-render from the Node JSON with the Go binary: the stats format is shared.
  "$bin" --from-json "$work/js.json" -q -o "$work/go2.html" "${opts[@]}"
  node "$root/bin/git-wrapped.js" --from-json "$work/js.json" -q -o "$work/js2.html" "${opts[@]}"
  cmp -s "$work/js2.html" "$work/go2.html" || { echo "✗ --from-json HTML differs [$v]"; fail=1; }
  [ $fail = 0 ] && echo "✓ identical [$v]"
done
exit $fail
