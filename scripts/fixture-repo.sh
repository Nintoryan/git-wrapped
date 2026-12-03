#!/usr/bin/env bash
# Builds a small git repository full of edge cases for the parity check:
# merges, renames, binary files, bots, several time zones, Cyrillic and emoji,
# conventional commits, lockfiles, tags, extra branches and earlier history.
#
#   scripts/fixture-repo.sh <dir>     (year of the interesting commits: 2025)
set -euo pipefail
dir="$1"
rm -rf "$dir"
git init -q -b main "$dir"
cd "$dir"

c() { # name email date message file content
  mkdir -p "$(dirname "$5")"
  printf '%b' "$6" >> "$5"
  git add -A
  GIT_AUTHOR_NAME="$1" GIT_AUTHOR_EMAIL="$2" GIT_AUTHOR_DATE="$3" \
  GIT_COMMITTER_NAME="$1" GIT_COMMITTER_EMAIL="$2" GIT_COMMITTER_DATE="$3" \
    git commit -q -m "$4"
}

c "Old Timer" old@x.com 2024-06-01T10:00:00+02:00 "init" README.md "# hi\n"
c "Old Timer" old@x.com 2025-01-01T00:30:00+05:00 "feat(core): add parser" src/parser.js "a\nb\nc\n"
c "old timer" timer@home.org 2025-01-02T10:00:00-08:00 "fix: handle empty input in parser" src/parser.js "d\n"
c "Аня Петрова" anya@x.ru 2025-01-03T23:59:00+03:00 "Исправил баг в авторизации" src/auth.ts "x\ny\n"
c "Аня Петрова" anya@x.ru 2025-01-04T00:01:00+03:00 "docs: обновил README 🚀" README.md "## раздел\n"
c "dependabot[bot]" 49699333+dependabot[bot]@users.noreply.github.com 2025-02-10T09:00:00+00:00 "chore(deps): bump lodash" package-lock.json "{}\n"
c "New <Kid>" kid@x.com 2025-03-03T23:10:00+02:00 "fix: <script>alert(1)</script> & \"quotes\"" b.py "print(1)\n"
c "New <Kid>" kid@x.com 2025-03-04T09:00:00+02:00 "refactor!: rename https://example.com/x #123 a1b2c3d4e5f6" b.py "print(2)\n"
mkdir -p lib && git mv b.py lib/b2.py
c "New <Kid>" kid@x.com 2025-03-05T09:00:00+02:00 "refactor: move b" lib/b2.py "print(3)\n"
mkdir -p src/core && git mv src/parser.js src/core/parser.js
c "Old Timer" old@x.com 2025-03-06T12:00:00+00:00 "chore: move parser" src/core/parser.js "e\n"
printf '\x89PNG\r\n\x1a\n\x00\x00binary' > logo.png
c "Ann Lee" ann@x.com 2025-04-01T14:00:00+00:00 "feat: add logo" logo.png ""
c "Ann Lee" ann@x.com 2025-04-02T14:00:00+00:00 "feat: minified bundle" dist/app.min.js "var a=1;\n"
c "Bob" none@none 2025-05-05T05:05:00+09:00 "perf: speed up the build" Makefile "all:\n"
c "Bob" none@none 2025-05-06T05:05:00+09:00 "perf: speed up the build again" Dockerfile "FROM x\n"
c "Bob" none@none 2025-05-07T05:05:00+09:00 "test: cover the build" test/build.test.js "ok\n"
git checkout -q -b feature/long-name
c "Ann Lee" ann@x.com 2025-06-01T10:00:00+00:00 "feat: feature work" src/feature.go "package x\n"
c "Ann Lee" ann@x.com 2025-06-02T10:00:00+00:00 "feat: more feature work" src/feature.go "func f(){}\n"
git checkout -q main
c "Old Timer" old@x.com 2025-06-03T10:00:00+00:00 "fix: hotfix" src/core/parser.js "f\n"
GIT_AUTHOR_NAME="Old Timer" GIT_AUTHOR_EMAIL=old@x.com GIT_AUTHOR_DATE=2025-06-04T10:00:00+00:00 \
GIT_COMMITTER_NAME="Old Timer" GIT_COMMITTER_EMAIL=old@x.com GIT_COMMITTER_DATE=2025-06-04T10:00:00+00:00 \
  git merge -q --no-ff feature/long-name -m "Merge branch 'feature/long-name'"
GIT_COMMITTER_DATE=2025-06-05T10:00:00+00:00 git tag -a v1.0.0 -m "v1.0.0"
for i in $(seq 1 12); do
  c "Contributor $i" "c$i@x.com" "2025-$(printf %02d "$i")-15T1$((i % 10)):00:00+00:00" "feat: thing number $i" "src/m$i.rs" "fn x(){}\n"
done
c "Old Timer" old@x.com 2025-12-31T23:59:59-12:00 "chore: last one of the year" README.md "bye\n"
c "Old Timer" old@x.com 2026-01-02T10:00:00+00:00 "next year" README.md "next\n"
git checkout -q -b stale
git checkout -q main
