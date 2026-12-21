#!/usr/bin/env bash
# Offline tests for docs/install.sh. A fake curl, uname and release folder
# are placed first on PATH, so no network is touched.
# shellcheck disable=SC2319
set -uo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
SCRIPT="$ROOT/docs/install.sh"
WORK="$(mktemp -d)"
trap 'chmod -R u+w "$WORK" 2>/dev/null; rm -rf "$WORK"' EXIT

PASS=0
FAIL=0

sha_of() {
  if command -v sha256sum >/dev/null 2>&1; then sha256sum "$1" | cut -d' ' -f1
  else shasum -a 256 "$1" | cut -d' ' -f1; fi
}

# make_release <tag> : builds fake archives for all four platforms.
make_release() {
  local tag="$1" version="${1#v}" dir="$WORK/releases/$1" os arch stage
  mkdir -p "$dir"
  : >"$dir/checksums.txt"
  for os in darwin linux; do
    for arch in amd64 arm64; do
      stage="$WORK/stage_${os}_${arch}"
      mkdir -p "$stage"
      printf '#!/bin/sh\necho "pomi %s (%s %s)"\n' "$tag" "$os" "$arch" >"$stage/pomi"
      chmod +x "$stage/pomi"
      echo license >"$stage/LICENSE"
      echo readme >"$stage/README.md"
      local name="pomi_${version}_${os}_${arch}.tar.gz"
      tar -czf "$dir/$name" -C "$stage" pomi LICENSE README.md
      echo "$(sha_of "$dir/$name")  $name" >>"$dir/checksums.txt"
    done
  done
}

setup_fakes() {
  mkdir -p "$WORK/bin"
  cat >"$WORK/bin/curl" <<'FAKE'
#!/usr/bin/env bash
out=""; url=""
while [ $# -gt 0 ]; do
  case "$1" in
    -o) out="$2"; shift 2 ;;
    -*) shift ;;
    *) url="$1"; shift ;;
  esac
done
case "$url" in
  https://api.github.com/repos/sboy99/pomi/releases/latest)
    src="$FAKE_RELEASES/latest.json" ;;
  https://github.com/sboy99/pomi/releases/download/*)
    rest="${url#https://github.com/sboy99/pomi/releases/download/}"
    src="$FAKE_RELEASES/$rest" ;;
  *) echo "fake curl: unexpected url $url" >&2; exit 22 ;;
esac
[ -f "$src" ] || { echo "fake curl: 404 $url" >&2; exit 22; }
if [ -n "$out" ]; then cp "$src" "$out"; else cat "$src"; fi
FAKE
  cat >"$WORK/bin/uname" <<'FAKE'
#!/usr/bin/env bash
case "$1" in
  -s) echo "$FAKE_OS" ;;
  -m) echo "$FAKE_ARCH" ;;
  *) echo "$FAKE_OS" ;;
esac
FAKE
  chmod +x "$WORK/bin/curl" "$WORK/bin/uname"
  export FAKE_RELEASES="$WORK/releases"
  make_release v1.2.3
  make_release v0.9.0
  echo '{"tag_name": "v1.2.3", "name": "v1.2.3"}' >"$FAKE_RELEASES/latest.json"
}

# run_install [args...] : fresh HOME and install dir per call; sets OUT, ERR, CODE.
# Callers may preset FAKE_OS, FAKE_ARCH, POMI_VERSION, POMI_INSTALL_DIR, POMI_DEFAULT_DIR.
run_install() {
  OUT="$WORK/out.txt"; ERR="$WORK/err.txt"
  PATH="$WORK/bin:$PATH" HOME="$HOME_DIR" bash "$SCRIPT" "$@" >"$OUT" 2>"$ERR"
  CODE=$?
}

fresh() {
  rm -rf "${WORK:?}/home" "${WORK:?}/target" "${WORK:?}/sys"
  HOME_DIR="$WORK/home"; mkdir -p "$HOME_DIR" "$WORK/target" "$WORK/sys"
  export FAKE_OS=Darwin FAKE_ARCH=arm64
  export POMI_DEFAULT_DIR="$WORK/sys"
  unset POMI_VERSION POMI_INSTALL_DIR
}

check() { # check <name> <condition-exit-code>
  if [ "$2" -eq 0 ]; then PASS=$((PASS + 1)); echo "ok   $1"
  else FAIL=$((FAIL + 1)); echo "FAIL $1"; echo "--- stdout"; cat "$OUT"; echo "--- stderr"; cat "$ERR"; fi
}

contains() { grep -qF -- "$2" "$1"; }

setup_fakes

# Every OS/arch pair picks the right archive.
for pair in "Darwin:arm64:darwin:arm64" "Darwin:x86_64:darwin:amd64" \
            "Linux:x86_64:linux:amd64" "Linux:aarch64:linux:arm64"; do
  IFS=: read -r uos uarch os arch <<<"$pair"
  fresh; FAKE_OS=$uos; FAKE_ARCH=$uarch
  run_install
  got="$("$WORK/sys/pomi" 2>/dev/null)"
  [ "$CODE" -eq 0 ] && [ "$got" = "pomi v1.2.3 ($os $arch)" ]
  check "installs $os/$arch ($uos $uarch)" $?
done

fresh; FAKE_OS=Linux
run_install
contains "$OUT" "macOS only"; check "linux gets menu bar note" $?

fresh; run_install
! contains "$OUT" "macOS only"; check "darwin gets no menu bar note" $?

# Unsupported platforms.
fresh; FAKE_OS=FreeBSD
run_install
[ "$CODE" -eq 1 ] && contains "$ERR" "unsupported" && [ ! -e "$WORK/sys/pomi" ]
check "unsupported OS exits 1 with message on stderr" $?

fresh; FAKE_ARCH=riscv64
run_install
[ "$CODE" -eq 1 ] && contains "$ERR" "unsupported"
check "unsupported CPU exits 1" $?

# Checksums.
fresh
sed -i.bak 's/^[0-9a-f]\{4\}/0000/' "$FAKE_RELEASES/v1.2.3/checksums.txt"
run_install
[ "$CODE" -ne 0 ] && contains "$ERR" "checksum" && [ -z "$(ls -A "$WORK/sys")" ] \
  && [ ! -e "$HOME_DIR/.local/bin/pomi" ]
check "bad checksum fails and installs nothing" $?
make_release v1.2.3

fresh
grep -v darwin_arm64 "$FAKE_RELEASES/v1.2.3/checksums.txt" >"$WORK/c.txt"
cp "$FAKE_RELEASES/v1.2.3/checksums.txt" "$WORK/c.orig"
cp "$WORK/c.txt" "$FAKE_RELEASES/v1.2.3/checksums.txt"
run_install
[ "$CODE" -ne 0 ] && [ -z "$(ls -A "$WORK/sys")" ]
check "missing checksum entry fails and installs nothing" $?
cp "$WORK/c.orig" "$FAKE_RELEASES/v1.2.3/checksums.txt"

# Version selection.
fresh; export POMI_VERSION=v0.9.0
run_install
[ "$("$WORK/sys/pomi")" = "pomi v0.9.0 (darwin arm64)" ]
check "POMI_VERSION pins a release" $?

fresh; export POMI_VERSION=v7.7.7
run_install
[ "$CODE" -ne 0 ] && [ ! -e "$WORK/sys/pomi" ]
check "unknown POMI_VERSION fails" $?

# Install folder.
fresh; export POMI_INSTALL_DIR="$WORK/target"
run_install
[ -x "$WORK/target/pomi" ] && [ ! -e "$WORK/sys/pomi" ]
check "POMI_INSTALL_DIR is honoured" $?

fresh; chmod 555 "$WORK/sys"
run_install
[ -x "$HOME_DIR/.local/bin/pomi" ] && [ "$CODE" -eq 0 ]
check "falls back to ~/.local/bin when default dir is not writable" $?
chmod 755 "$WORK/sys"

fresh; chmod 555 "$WORK/sys"; chmod 555 "$HOME_DIR"
run_install
[ "$CODE" -eq 1 ] && contains "$ERR" "sudo" && ! grep -q "sudo pomi" "$OUT"
check "no writable folder explains sudo and exits 1" $?
chmod 755 "$WORK/sys" "$HOME_DIR"

# PATH hint.
fresh; export POMI_INSTALL_DIR="$WORK/target"
run_install
contains "$OUT" "export PATH=\"$WORK/target:\$PATH\""
check "prints PATH hint when folder is not on PATH" $?

fresh; export POMI_INSTALL_DIR="$WORK/target"
PATH="$WORK/target:$PATH" run_install
! contains "$OUT" "export PATH"
check "no PATH hint when folder is on PATH" $?

# Output.
fresh; run_install
contains "$OUT" "pomi v1.2.3 (darwin arm64)"
check "prints installed version" $?

# Idempotent upgrade.
fresh; export POMI_VERSION=v0.9.0; run_install
export POMI_VERSION=v1.2.3; run_install
[ "$CODE" -eq 0 ] && [ "$("$WORK/sys/pomi")" = "pomi v1.2.3 (darwin arm64)" ]
check "re-running replaces the old binary" $?

# Temp dir cleanup.
fresh
tmpbefore="$(find "${TMPDIR:-/tmp}" -maxdepth 1 | wc -l)"
run_install
tmpafter="$(find "${TMPDIR:-/tmp}" -maxdepth 1 | wc -l)"
[ "$tmpbefore" -eq "$tmpafter" ]
check "temp dir is removed" $?

# Uninstall.
fresh; export POMI_INSTALL_DIR="$WORK/target"; run_install
run_install --uninstall
[ "$CODE" -eq 0 ] && [ ! -e "$WORK/target/pomi" ]
check "--uninstall removes the binary from POMI_INSTALL_DIR" $?

fresh; chmod 555 "$WORK/sys"; run_install; chmod 755 "$WORK/sys"
run_install --uninstall
[ "$CODE" -eq 0 ] && [ ! -e "$HOME_DIR/.local/bin/pomi" ]
check "--uninstall removes the fallback install" $?

fresh
run_install --uninstall
[ "$CODE" -eq 0 ] && contains "$OUT" "Nothing to remove"
check "--uninstall with nothing installed is fine" $?

fresh
run_install --bogus
[ "$CODE" -eq 1 ] && [ -s "$ERR" ]
check "unknown flag exits 1 with stderr message" $?

# Script shape: whole body wrapped in a function invoked on the last line.
last="$(tail -n 1 "$SCRIPT")"
OUT=/dev/null; ERR=/dev/null
[ "$last" = 'main "$@"' ]
check "last line calls main" $?

echo
echo "passed: $PASS failed: $FAIL"
[ "$FAIL" -eq 0 ]
