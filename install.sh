#!/bin/sh
# Installs the native git-wrapped binary (no Node.js needed) from the latest GitHub release.
#
#   curl -fsSL https://raw.githubusercontent.com/Nintoryan/git-wrapped/main/install.sh | sh
#
# Set GIT_WRAPPED_DIR to choose where it goes (default: ~/.local/bin) and
# GIT_WRAPPED_VERSION to pin a release tag such as v0.2.0. If that folder is not
# on your PATH, one line is added to your shell profile (zsh, bash or fish);
# set GIT_WRAPPED_NO_MODIFY_PATH=1 to skip that.
set -eu

repo="Nintoryan/git-wrapped"
dir="${GIT_WRAPPED_DIR:-$HOME/.local/bin}"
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

case ":$PATH:" in
  *":$dir:"*)
    echo "  run it in any repository:  git wrapped --open"
    exit 0 ;;
esac

# Not on PATH yet: add one line to the profile of the user's login shell.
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
  exit 0
fi

if [ -f "$profile" ] && grep -qF "$line" "$profile"; then
  echo "  $profile already adds $dir to PATH"
else
  mkdir -p "$(dirname "$profile")"
  printf '\n# added by the git-wrapped installer\n%s\n' "$line" >> "$profile"
  echo "✓ added $dir to PATH in $profile"
fi
echo "  open a new terminal (or run: exec $shell_name), then in any repository:  git wrapped --open"
