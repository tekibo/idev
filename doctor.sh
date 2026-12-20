#!/usr/bin/env bash
# doctor: the full diagnostic report. Read-only. Complements next.sh: next
# says what to install next, doctor checks the installed pieces in depth.
#
#   ./doctor.sh          grouped report; exit 1 when a critical check fails
#   ./doctor.sh --json   one JSON object
set -uo pipefail

here=$(cd "$(dirname "$(readlink -f "$0")")" && pwd)
IDEV_HOME="${IDEV_HOME:-$HOME/.local/share/idev}"
json=0
[ "${1:-}" = "--json" ] && json=1
sdk="${DARWIN_SDK_BUNDLE:-$IDEV_HOME/.config/swiftpm/swift-sdks/darwin.artifactbundle}"
P="$IDEV_HOME/pymobile3-venv/bin/pymobiledevice3"

ids=(); states=(); details=()
check() { ids+=("$1"); states+=("$2"); details+=("$3"); }
ok() { check "$1" ok "$2"; }
warn() { check "$1" WARN "$2"; }
fail() { check "$1" FAIL "$2"; }
ver() { "$@" 2>&1 | head -1; }

# Host floor
if [ "$(uname -s)" = Linux ]; then ok host-linux "$(uname -m)"; else fail host-linux "$(uname -s)"; fi
command -v sh >/dev/null && ok host-sh /bin/sh || fail host-sh missing
if [ -S /var/run/usbmuxd ] || [ -S /run/usbmuxd ] || [ -S "$IDEV_HOME/var/run/usbmuxd" ]; then ok usbmuxd-socket present; else warn usbmuxd-socket "no usbmuxd socket; run the host daemon or ./idev runtime usbmuxd"; fi

# Toolchain
for tool in xtool rcodesign ipsw; do
  if [ -x "$IDEV_HOME/bin/$tool" ]; then ok "bin-$tool" "$("$IDEV_HOME/bin/$tool" --version 2>&1 | head -1)"
  else fail "bin-$tool" "missing: $IDEV_HOME/bin/$tool; run ./install-toolchain.sh"; fi
done
swift=""
for d in "$IDEV_HOME"/toolchains/swift-*/usr/bin; do [ -x "$d/swift" ] && { swift="$d/swift"; break; }; done
[ -n "$swift" ] || swift=$(command -v swift || true)
[ -n "$swift" ] && ok swift "$(ver "$swift" --version)" || fail swift "not installed; run ./install-toolchain.sh"
if [ -x "$P" ]; then ok pymobiledevice3 "$(ver "$P" --version)"; else fail pymobiledevice3 "missing: $P; run ./install-toolchain.sh"; fi

# Darwin SDK
if [ -f "$sdk/info.json" ]; then
  platforms=$(ls "$sdk/Developer/Platforms" 2>/dev/null | grep -c '\.platform$')
  stamp=$(cat "$sdk/darwin-sdk-version.txt" 2>/dev/null || true)
  ok darwin-sdk "$platforms platforms, stamp ${stamp:-none}"
else
  fail darwin-sdk "missing: $sdk; run XCODE_XIP=... ./install-toolchain.sh"
fi
[ -x "$sdk/Developer/Platforms/iPhoneOS.platform/Developer/usr/bin/actool" ] && ok actool present || warn actool "run ./install-toolchain.sh"

# CocoaPods + Expo arm
if [ -x "$IDEV_HOME/bin/pod" ] || command -v pod >/dev/null; then ok cocoapods "$(pod --version 2>&1 | head -1)"; else warn cocoapods "run ./cocoapods/install.sh"; fi
[ -x "$IDEV_HOME/bin/expo-build-bin" ] && ok expo-engine present || warn expo-engine "run ./react-native/setup.sh"
if [ -x "$IDEV_HOME/bin/sourcekit-lsp" ] || command -v sourcekit-lsp >/dev/null; then ok lsp present; else warn lsp "missing; run ./install-toolchain.sh"; fi
if [ -x "$IDEV_HOME/xcode/bin/xcodebuild" ]; then ok xcode-arm present; else warn xcode-arm "optional; run ./swiftbuild/install.sh"; fi
one_bin=""
[ -x "$HOME/.local/bin/one" ] && one_bin="$HOME/.local/bin/one"
[ -n "$one_bin" ] || one_bin=$(command -v one || true)
if [ -n "$one_bin" ]; then ok one-arm "$("$one_bin" --version 2>&1 | head -1)"; else warn one-arm "optional; run ./one/setup.sh"; fi
for t in zip git cc make pkg-config pdftocairo heif-convert; do command -v "$t" >/dev/null || warn "host-$t" "missing"; done

# Auth (read-only: never logs in or out)
if [ -f "$HOME/.config/xtool/data/XTLAuthToken" ] || [ -f "$IDEV_HOME/state/xtool/XTLAuthToken" ]; then ok apple-auth present; else warn apple-auth "manual: $IDEV_HOME/bin/xtool auth"; fi

critical=0
for s in "${states[@]}"; do [ "$s" = FAIL ] && critical=$((critical + 1)); done

if [ "$json" = 1 ]; then
  printf '{"home":"%s","checks":[' "$IDEV_HOME"
  for i in "${!ids[@]}"; do
    [ "$i" -gt 0 ] && printf ','
    printf '{"id":"%s","status":"%s","detail":"%s"}' "${ids[$i]}" "${states[$i]}" "${details[$i]//\"/\\\"}"
  done
  printf '],"critical":%s}\n' "$critical"
  exit $((critical > 0))
fi

echo "doctor: $IDEV_HOME"
for i in "${!ids[@]}"; do
  printf '  %-5s %-22s %s\n' "${states[$i]}" "${ids[$i]}" "${details[$i]}"
done
[ "$critical" -eq 0 ] && echo "summary: no critical failures" || echo "summary: $critical critical failure(s)"
exit $((critical > 0))
