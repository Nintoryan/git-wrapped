#!/bin/sh
# Installs the native git-wrapped binary (no Node.js needed) from the latest GitHub release.
#
#   curl -fsSL https://raw.githubusercontent.com/Nintoryan/git-wrapped/main/install.sh | sh
#
# Anything after `sh -s --` is passed to git-wrapped, which then runs right away in the
# current folder. Install and get the report in one go:
#
#   curl -fsSL https://raw.githubusercontent.com/Nintoryan/git-wrapped/main/install.sh | sh -s -- --open
#
# Where it goes: next to an existing git-wrapped, else the first writable folder that is
# already on your PATH (~/.local/bin, /opt/homebrew/bin, /usr/local/bin, ~/bin), so it
# works at once. Failing that, ~/.local/bin plus one line in your shell profile
# (zsh, bash or fish); set GIT_WRAPPED_NO_MODIFY_PATH=1 to skip that line.
# Set GIT_WRAPPED_DIR to pick the folder yourself and GIT_WRAPPED_VERSION to pin a
# release tag such as v0.2.0.
set -eu

repo="Nintoryan/git-wrapped"
version="${GIT_WRAPPED_VERSION:-latest}"

case "$(uname -s)" in
  Darwin) os=darwin ;;
  Linux) os=linux ;;
  *) echo "git-wrapped: unsupported system $(uname -s). On Windows, download the .zip from https://github.com/$repo/releases" >&2; exit 1 ;;
esac
case "$(uname -m)" in
  x86_64 | amd64) arch=amd64 ;;
  arm64 | aarch64) arch=arm64 ;;
  *) echo "git-wrapped: unsupported CPU $(uname -m)" >&2; exit 1 ;;
esac

on_path() { case ":$PATH:" in *":$1:"*) return 0 ;; *) return 1 ;; esac; }

# ── where to install ─────────────────────────────────────────────────────────
pick_dir() {
  if [ -n "${GIT_WRAPPED_DIR:-}" ]; then
    echo "$GIT_WRAPPED_DIR"; return
  fi
  # Upgrade in place, so an older copy earlier on PATH can't shadow the new one.
  existing="$(command -v git-wrapped 2> /dev/null || true)"
  case "$existing" in
    /*) d="$(dirname "$existing")"; if [ -w "$d" ]; then echo "$d"; return; fi ;;
  esac
  for d in "$HOME/.local/bin" /opt/homebrew/bin /usr/local/bin "$HOME/bin"; do
    on_path "$d" || continue
    if [ -d "$d" ]; then
      if [ -w "$d" ]; then echo "$d"; return; fi
    else
      case "$d" in "$HOME"/*) echo "$d"; return ;; esac # on PATH, just not created yet
    fi
  done
  echo "$HOME/.local/bin"
}
dir="$(pick_dir)"

# ── download and verify ──────────────────────────────────────────────────────
name="git-wrapped-$os-$arch"
if [ "$version" = latest ]; then
  base="https://github.com/$repo/releases/latest/download"
else
  base="https://github.com/$repo/releases/download/$version"
fi

tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT
echo "↓ $base/$name.tar.gz"
curl -fsSL "$base/$name.tar.gz" -o "$tmp/$name.tar.gz"
curl -fsSL "$base/checksums.txt" -o "$tmp/checksums.txt"

expected="$(grep " $name.tar.gz\$" "$tmp/checksums.txt" | cut -d' ' -f1)"
if command -v sha256sum > /dev/null; then
  actual="$(sha256sum "$tmp/$name.tar.gz" | cut -d' ' -f1)"
else
  actual="$(shasum -a 256 "$tmp/$name.tar.gz" | cut -d' ' -f1)"
fi
if [ -z "$expected" ] || [ "$expected" != "$actual" ]; then
  echo "git-wrapped: checksum mismatch, not installing" >&2
  exit 1
fi

tar -xzf "$tmp/$name.tar.gz" -C "$tmp"
mkdir -p "$dir"
mv "$tmp/$name/git-wrapped" "$dir/git-wrapped"
chmod +x "$dir/git-wrapped"
echo "✓ installed $("$dir/git-wrapped" --version) to $dir/git-wrapped"

# ── PATH ─────────────────────────────────────────────────────────────────────
if on_path "$dir"; then
  if [ $# -eq 0 ]; then echo "  run it in any repository:  git wrapped --open"; fi
else
  # Not on PATH: add one line to the profile of the user's login shell.
  shown_dir="$dir"
  case "$dir" in "$HOME"/*) shown_dir="\$HOME${dir#"$HOME"}" ;; esac
  shell_name="$(basename "${SHELL:-sh}")"
  case "$shell_name" in
    zsh) profile="${ZDOTDIR:-$HOME}/.zshrc"; line="export PATH=\"$shown_dir:\$PATH\"" ;;
    bash)
      if [ "$os" = darwin ]; then profile="$HOME/.bash_profile"; else profile="$HOME/.bashrc"; fi
      line="export PATH=\"$shown_dir:\$PATH\"" ;;
    fish) profile="${XDG_CONFIG_HOME:-$HOME/.config}/fish/config.fish"; line="fish_add_path \"$dir\"" ;;
    *) profile="" ;;
  esac

  if [ -n "${GIT_WRAPPED_NO_MODIFY_PATH:-}" ] || [ -z "$profile" ]; then
    echo "  $dir is not on your PATH. Add it in your shell profile:"
    echo "    export PATH=\"$shown_dir:\$PATH\""
  else
    if [ -f "$profile" ] && grep -qF "$line" "$profile"; then
      echo "  $profile already adds $dir to PATH"
    else
      mkdir -p "$(dirname "$profile")"
      printf '\n# added by the git-wrapped installer\n%s\n' "$line" >> "$profile"
      echo "✓ added $dir to PATH in $profile"
    fi
    echo "  in new terminals:  git wrapped --open   (in this one, first run: exec $shell_name)"
  fi
fi

# ── run right away if asked (curl … | sh -s -- --open) ───────────────────────
if [ $# -gt 0 ]; then
  rm -rf "$tmp"
  trap - EXIT
  exec "$dir/git-wrapped" "$@"
fi
