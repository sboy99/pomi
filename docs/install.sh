#!/usr/bin/env bash
# Pomi installer.
#   curl -fsSL https://sboy99.github.io/pomi/install.sh | bash
#
# Environment:
#   POMI_VERSION      release tag to install, for example v0.1.0 (default: latest)
#   POMI_INSTALL_DIR  folder to install into (default: /usr/local/bin, else ~/.local/bin)
#   POMI_DEFAULT_DIR  internal, for tests only: replaces /usr/local/bin as the first choice
# Flags:
#   --uninstall       remove the installed binary
#
# The whole script lives in main() and is called on the last line, so a
# half-downloaded pipe never runs partial commands.

main() {
  set -euo pipefail

  local repo="sboy99/pomi"
  local binary="pomi"
  local default_dir="${POMI_DEFAULT_DIR:-/usr/local/bin}"
  local fallback_dir="$HOME/.local/bin"

  say() { printf '%s\n' "$*"; }
  fail() { printf 'pomi: %s\n' "$*" >&2; exit 1; }

  sha256_of() {
    if command -v sha256sum >/dev/null 2>&1; then
      sha256sum "$1" | cut -d' ' -f1
    else
      shasum -a 256 "$1" | cut -d' ' -f1
    fi
  }

  is_writable_dir() { [ -d "$1" ] && [ -w "$1" ]; }

  # pick_install_dir prints the folder to install into, or fails.
  pick_install_dir() {
    if [ -n "${POMI_INSTALL_DIR:-}" ]; then
      mkdir -p "$POMI_INSTALL_DIR" 2>/dev/null || fail "cannot create $POMI_INSTALL_DIR"
      is_writable_dir "$POMI_INSTALL_DIR" || fail "$POMI_INSTALL_DIR is not writable"
      printf '%s\n' "$POMI_INSTALL_DIR"
      return
    fi
    if is_writable_dir "$default_dir"; then
      printf '%s\n' "$default_dir"
      return
    fi
    if mkdir -p "$fallback_dir" 2>/dev/null && is_writable_dir "$fallback_dir"; then
      printf '%s\n' "$fallback_dir"
      return
    fi
    fail "no writable folder found ($default_dir, $fallback_dir). Set POMI_INSTALL_DIR to a folder you own, or re-run in a shell that can write to $default_dir. I never run sudo for you."
  }

  uninstall() {
    local dir removed=0
    for dir in "${POMI_INSTALL_DIR:-}" "$default_dir" "$fallback_dir"; do
      [ -n "$dir" ] || continue
      if [ -f "$dir/$binary" ]; then
        rm -f "$dir/$binary" || fail "cannot remove $dir/$binary"
        say "Removed $dir/$binary"
        removed=1
        [ -z "${POMI_INSTALL_DIR:-}" ] || break
      fi
    done
    [ "$removed" -eq 1 ] || say "Nothing to remove. Pomi is not installed by this script."
  }

  detect_platform() {
    case "$(uname -s)" in
      Darwin) OS=darwin ;;
      Linux) OS=linux ;;
      *) fail "unsupported OS: $(uname -s). Pomi supports macOS and Linux." ;;
    esac
    case "$(uname -m)" in
      arm64 | aarch64) ARCH=arm64 ;;
      x86_64 | amd64) ARCH=amd64 ;;
      *) fail "unsupported CPU: $(uname -m). Pomi supports arm64 and amd64." ;;
    esac
  }

  resolve_tag() {
    if [ -n "${POMI_VERSION:-}" ]; then
      printf '%s\n' "$POMI_VERSION"
      return
    fi
    local json tag
    json="$(curl -fsSL "https://api.github.com/repos/$repo/releases/latest")" \
      || fail "could not look up the latest release"
    tag="$(printf '%s' "$json" | sed -n 's/.*"tag_name"[[:space:]]*:[[:space:]]*"\([^"]*\)".*/\1/p' | head -n 1)"
    [ -n "$tag" ] || fail "could not read the latest release tag"
    printf '%s\n' "$tag"
  }

  install_release() {
    command -v curl >/dev/null 2>&1 || fail "curl is required"
    detect_platform

    local tag version archive base tmp want got dir
    tag="$(resolve_tag)"
    version="${tag#v}"
    archive="pomi_${version}_${OS}_${ARCH}.tar.gz"
    base="https://github.com/$repo/releases/download/$tag"

    tmp="$(mktemp -d)"
    # shellcheck disable=SC2064
    trap "rm -rf '$tmp'" EXIT

    say "Fetching pomi $tag for $OS/$ARCH..."
    curl -fsSL -o "$tmp/$archive" "$base/$archive" || fail "download failed: $base/$archive"
    curl -fsSL -o "$tmp/checksums.txt" "$base/checksums.txt" || fail "download failed: $base/checksums.txt"

    want="$(awk -v f="$archive" '$2 == f { print $1 }' "$tmp/checksums.txt")"
    [ -n "$want" ] || fail "checksum missing for $archive. Nothing was installed."
    got="$(sha256_of "$tmp/$archive")"
    [ "$want" = "$got" ] || fail "checksum mismatch for $archive. Nothing was installed."

    tar -xzf "$tmp/$archive" -C "$tmp" "$binary" || fail "could not unpack $archive"

    dir="$(pick_install_dir)"
    install -m 755 "$tmp/$binary" "$dir/.$binary.new"
    mv -f "$dir/.$binary.new" "$dir/$binary"

    say "Installed $dir/$binary"
    "$dir/$binary" --version || printf 'pomi: warning: %s/%s did not run --version; the install may be broken\n' "$dir" "$binary" >&2
    case ":$PATH:" in
      *":$dir:"*) ;;
      *) say "Add Pomi to your PATH:"
         say "  export PATH=\"$dir:\$PATH\"" ;;
    esac
    if [ "$OS" = linux ]; then
      say "Note: the menu bar is macOS only. The timer works in the terminal."
    fi
    say "Start with: pomi purr"
  }

  case "${1:-}" in
    "") install_release ;;
    --uninstall) uninstall ;;
    *) fail "unknown argument: $1 (try --uninstall)" ;;
  esac
}

main "$@"
