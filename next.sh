#!/usr/bin/env bash
# next: the installation state machine. It reports what is installed and
# prints the exact next command. Read-only, never installs anything.
#
#   ./next.sh          the steps and the next command
#   ./next.sh --json   the same as JSON
set -uo pipefail

here=$(cd "$(dirname "$(readlink -f "$0")")" && pwd)
IDEV_HOME="${IDEV_HOME:-$HOME/.local/share/idev}"
json=0
[ "${1:-}" = "--json" ] && json=1

ids=(); labels=(); oks=(); cmds=()
step() { ids+=("$1"); labels+=("$2"); oks+=("$3"); cmds+=("$4"); }
have() { command -v "$1" >/dev/null 2>&1; }
any() { compgen -G "$1" >/dev/null; }

# System packages: host-first. Missing ones are listed by the installer.
missing_pkgs=""
for t in zip git cc make pkg-config pdftocairo heif-convert; do have "$t" || missing_pkgs="$missing_pkgs $t"; done
if [ -z "$missing_pkgs" ]; then
  step system-packages "system packages (host)" ok ""
else
  step system-packages "system packages (missing:$missing_pkgs)" no "./install-toolchain.sh --dry-run"
fi

if any "$IDEV_HOME/toolchains/swift-*/usr/bin/swift" || have swift; then
  step swift "swift" ok ""
else
  step swift "swift" no "./install-toolchain.sh"
fi

if [ -x "$IDEV_HOME/python/bin/python3" ] || have python3; then
  step python "python" ok ""
else
  step python "python" no "./install-toolchain.sh"
fi

if [ -x "$IDEV_HOME/pymobile3-venv/bin/python" ]; then
  step pymobiledevice3 "pymobiledevice3 venv" ok ""
else
  step pymobiledevice3 "pymobiledevice3 venv" no "./install-toolchain.sh"
fi

for bin in xtool rcodesign ipsw; do
  if [ -x "$IDEV_HOME/bin/$bin" ]; then
    step "$bin" "$bin" ok ""
  else
    step "$bin" "$bin" no "./install-toolchain.sh"
  fi
done

sdk="${DARWIN_SDK_BUNDLE:-$IDEV_HOME/.config/swiftpm/swift-sdks/darwin.artifactbundle}"
if [ -f "$sdk/info.json" ]; then
  step darwin-sdk "darwin SDK" ok ""
else
  step darwin-sdk "darwin SDK" no "XCODE_XIP=/path/to/Xcode.xip ./install-toolchain.sh"
fi

if [ -x "$sdk/Developer/Platforms/iPhoneOS.platform/Developer/usr/bin/actool" ]; then
  step darwin-tools "darwin tools and OAM" ok ""
else
  step darwin-tools "darwin tools and OAM" no "./install-toolchain.sh"
fi

if have pod || [ -x "$IDEV_HOME/bin/pod" ]; then
  step cocoapods "CocoaPods" ok ""
else
  step cocoapods "CocoaPods" no "./cocoapods/install.sh"
fi

if [ -x "$IDEV_HOME/bin/expo-build-bin" ]; then
  step expo-engine "Expo engine" ok ""
else
  step expo-engine "Expo engine" no "./react-native/setup.sh"
fi

if [ -x "$IDEV_HOME/bin/sourcekit-lsp" ] || have sourcekit-lsp; then
  step lsp "SourceKit-LSP" ok ""
else
  step lsp "SourceKit-LSP" no "./install-toolchain.sh"
fi

if [ -x "$IDEV_HOME/xcode/bin/xcodebuild" ]; then
  step xcode-arm "Xcode arm (sweetpad)" ok ""
else
  step xcode-arm "Xcode arm (optional, Xcode projects)" no "./swiftbuild/install.sh"
fi

if [ -x "$HOME/.local/bin/one" ] || have one; then
  step one-arm "One CLI (optional, One apps)" ok ""
else
  step one-arm "One CLI (optional, One apps)" no "./one/setup.sh"
fi

if [ -f "$HOME/.config/xtool/data/XTLAuthToken" ] || [ -f "$IDEV_HOME/state/xtool/XTLAuthToken" ]; then
  step auth "Apple ID sign-in" ok ""
else
  step auth "Apple ID sign-in (manual)" no "$IDEV_HOME/bin/xtool auth"
fi

if [ -n "$(find "$here" -maxdepth 2 \( -name '*.xcodeproj' -o -name '*.xcworkspace' -o -name 'xtool.yml' -o -name 'package.json' \) -print -quit 2>/dev/null)" ]; then
  step project "project in this directory" ok ""
else
  step project "no project in this directory (optional)" no "./tools/build-project /path/to/project"
fi

next=""
for i in "${!ids[@]}"; do
  if [ "${oks[$i]}" = no ] && [ -z "$next" ] && [ "${ids[$i]}" != auth ] && [ "${ids[$i]}" != project ]; then
    next="${cmds[$i]}"
  fi
done
[ -n "$next" ] || next="ready: ./tools/build-project /path/to/project"

if [ "$json" = 1 ]; then
  printf '{"home":"%s","steps":[' "$IDEV_HOME"
  for i in "${!ids[@]}"; do
    [ "$i" -gt 0 ] && printf ','
    printf '{"id":"%s","label":"%s","ok":%s,"command":"%s"}' \
      "${ids[$i]}" "${labels[$i]}" "$([ "${oks[$i]}" = ok ] && echo true || echo false)" "${cmds[$i]}"
  done
  printf '],"next":"%s"}\n' "$next"
  exit 0
fi

echo "next: $IDEV_HOME"
echo
for i in "${!ids[@]}"; do
  mark="[ ]"; [ "${oks[$i]}" = ok ] && mark="[x]"
  printf '  %s %s\n' "$mark" "${labels[$i]}"
  [ "${oks[$i]}" = no ] && [ -n "${cmds[$i]}" ] && printf '        %s\n' "${cmds[$i]}"
done
echo
echo "next: $next"
