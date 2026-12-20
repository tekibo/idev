#!/usr/bin/env bash
# one/setup.sh - install the One CLI globally and check the iOS arm's needs.
#
#   one/setup.sh            install or keep the CLI, then report
#   one/setup.sh --check    report only; exit 1 when something is missing
#
# One is a cross-platform framework, so it is installed for the user, not into
# IDEV_HOME: the CLI in ~/.local/bin (ONE_CLI_PREFIX overrides), its runtimes in
# ~/.one (ONE_HOME). Downloads (One 3.15.1): CLI 181 MB; the iOS runtime slice
# 170 MB, ~565 MB unpacked; the Bun AOT template cache ~128 MB per SDK.
set -euo pipefail
here=$(cd "$(dirname "$(readlink -f "$0")")" && pwd)
. "$here/env.sh"

check=0
case "${1:-}" in
  --check) check=1 ;;
  -h | --help) sed -n '2,11p' "$0" | sed 's/^# \{0,1\}//'; exit 0 ;;
  "") ;;
  *) echo "one/setup.sh: unknown option $1" >&2; exit 2 ;;
esac

prefix=${ONE_CLI_PREFIX:-$HOME/.local}
missing=0
ok() { printf '  [x] %s\n' "$1"; }
no() { printf '  [ ] %s\n        %s\n' "$1" "$2"; missing=1; }

echo "one: $prefix/bin/one  (runtimes: $ONE_HOME)"
one_version=""
if [ -n "$ONE_BIN" ] && [ -x "$ONE_BIN" ]; then
  one_version=$("$ONE_BIN" --version 2>/dev/null || echo installed)
fi
if [ "$check" = 1 ] || [ ! -x "$prefix/bin/one" ]; then
  if [ -n "$one_version" ]; then ok "One CLI ($one_version)"; else no "One CLI" "run one/setup.sh (installs to $prefix/bin)"; fi
else
  ok "One CLI ($("$prefix/bin/one" --version 2>/dev/null || echo installed))"
fi
[ -d "$DARWIN_SDK_BUNDLE" ] && ok "darwin SDK" || no "darwin SDK" "run idev setup (installs the Xcode SDK)"
command -v swiftc >/dev/null && ok "Swift toolchain ($(swiftc --version 2>/dev/null | head -n1))" || no "Swift toolchain" "run idev setup"
command -v ld64.lld >/dev/null && ok "ld64.lld" || no "ld64.lld" "install LLVM (lld) on the host"
command -v x86sim >/dev/null && ok "x86Sim (the iOS Simulator on Linux)" || no "x86Sim" "install x86Sim to run apps in the simulator"
python3 -c 'import PIL' 2>/dev/null && ok "Pillow (the Linux image tool)" || no "Pillow" "python3 -m pip install pillow"
[ -x "${IDEV_HOME}/bin/rcodesign" ] && ok "rcodesign" || no "rcodesign" "run idev setup"
command -v zip >/dev/null && ok "zip" || no "zip" "install zip"

[ "$missing" = 0 ] && echo "one arm: ready" || echo "one arm: install the missing pieces above"
if [ "$check" = 1 ]; then exit "$missing"; fi

if [ ! -x "$prefix/bin/one" ]; then
  cache=${XDG_CACHE_HOME:-$HOME/.cache}/one
  mkdir -p "$cache"
  echo "== installing the One CLI into $prefix/bin"
  curl -fsSL https://onestack.dev/install.sh -o "$cache/install.sh"
  ONE_CLI_PREFIX="$prefix" sh "$cache/install.sh"
fi
exit 0
