#!/usr/bin/env bash
# Build the iOS app of a Kotlin Multiplatform project on Linux in one step: the
# shared framework (kmp/build-framework.sh), then the xtool app around it
# (apple-tools/ship.sh), then the Compose resources into the .app.
#
#   kmp/build-app.sh [--simulator | --device [TEAMID]] [app dir]
#
# Run in (or given) the xtool project of the app: Package.swift + xtool.yml,
# with the framework declared as a binary target
#   .binaryTarget(name: "Shared", path: "Frameworks/Shared.xcframework")
# and its xtool.env saying where the Gradle build is:
#   KMP_GRADLE_ROOT=..          the Gradle root (has gradlew), relative to the app
#   KMP_MODULE=:shared          the module declaring binaries.framework
#   KMP_FRAMEWORK=Shared        the framework's base name (default: Shared)
# --simulator (the default) builds for the iOS Simulator (an x86Sim phone),
# --device for an iPhone (ship.sh --device, then `xtool install`).
#
# The framework is linked again only when a source of the Gradle build (a .kt,
# .kts, .gradle, .properties or .toml file, or a Compose resource) is newer than
# it, as linking takes minutes; KMP_FORCE=1 always links. The rest: kmp/README.md.
#
# idev: run through `idev kmp build-app` (or `idev build` in the app) so
# IDEV_HOME, the private Python and the Darwin SDK are set. The app ships
# through the apple-tools script, never the generic xcodebuild path.
set -euo pipefail

here=$(dirname "$(readlink -f "$0")")

mode=--simulator team=""
while [ "$#" -gt 0 ]; do
  case "$1" in
  --simulator) mode=--simulator; shift ;;
  --device)
    mode=--device; shift
    if [ "$#" -gt 0 ] && [[ "$1" =~ ^[A-Z0-9]{10}$ ]]; then team="$1"; shift; fi
    ;;
  -h | --help) sed -n '2,24p' "$0" | sed 's/^# \{0,1\}//'; exit 0 ;;
  -*) echo "kmp: unknown option $1" >&2; exit 2 ;;
  *) cd "$1"; shift ;;
  esac
done

: "${IDEV_HOME:?IDEV_HOME is not set; run through idev}"
PATH="$IDEV_HOME/bin:$PATH"
export PATH
[ -n "${DARWIN_SDK_BUNDLE:-}" ] || { echo "kmp: DARWIN_SDK_BUNDLE not set; run idev doctor" >&2; exit 2; }
AppleTools="${IDEV_APPLE_TOOLS:-$IDEV_HOME/apple-tools}"
ship="$AppleTools/ship.sh"

[ -f Package.swift ] && [ -f xtool.yml ] || { echo "kmp: $(pwd) is not an xtool project (Package.swift + xtool.yml)" >&2; exit 1; }
[ -f xtool.env ] && . ./xtool.env
: "${KMP_GRADLE_ROOT:?kmp: set KMP_GRADLE_ROOT (the Gradle root, relative to the app) in xtool.env}"
KMP_MODULE="${KMP_MODULE:-:shared}" KMP_FRAMEWORK="${KMP_FRAMEWORK:-Shared}"
root="$(cd "$KMP_GRADLE_ROOT" && pwd)"
[ -x "$root/gradlew" ] || { echo "kmp: $root has no gradlew" >&2; exit 1; }
[ -x "$ship" ] || { echo "kmp: $ship is missing; run idev setup --apple-tools" >&2; exit 2; }
if [ "$mode" = --simulator ] && ! grep -q -- '--simulator' "$ship"; then
  echo "kmp: $(basename "$ship") has no --simulator mode yet; build with --device (or update idev)" >&2
  exit 2
fi

if [ "$mode" = --simulator ]; then
  target=ios_simulator_arm64 triple="${TRIPLE:-arm64-apple-ios-simulator}"
else
  target=ios_arm64 triple="${TRIPLE:-arm64-apple-ios}"
fi
case "$triple" in
arm64-apple-ios | arm64-apple-ios-simulator) ;;
*) echo "kmp: iOS only (TRIPLE $triple): build-framework.sh links ios_arm64 and ios_simulator_arm64" >&2; exit 2 ;;
esac

# The module's build dir: <root>/<module path>/build (a project with another buildDir: --out is not read back)
module_dir="$root/$(tr ':' '/' <<<"${KMP_MODULE#:}")"
out="$module_dir/build/omarchy-kmp/$target"
xc="$out/$KMP_FRAMEWORK.xcframework"

stale=1
if [ "${KMP_FORCE:-0}" != 1 ] && [ -d "$xc" ]; then
  newer="$(find "$root" \( -name build -o -name .gradle -o -name .kotlin -o -name xtool -o -name .build -o -name Frameworks \) -prune -o \
    -type f \( -name '*.kt' -o -name '*.kts' -o -name '*.gradle' -o -name '*.properties' -o -name '*.toml' -o -path '*/composeResources/*' \) \
    -newer "$xc/Info.plist" -print -quit)"
  [ -n "$newer" ] || stale=0
fi
if [ "$stale" = 1 ]; then
  "$here/build-framework.sh" "$root" --module "$KMP_MODULE" --target "$target" --dynamic --xcframework
else
  echo "[kmp] $KMP_FRAMEWORK.xcframework for $target is up to date (KMP_FORCE=1 links it again)"
fi
[ -d "$xc" ] || { echo "kmp: no $xc after the link" >&2; exit 1; }

mkdir -p Frameworks
rm -rf "Frameworks/$KMP_FRAMEWORK.xcframework"
cp -a "$xc" Frameworks/

# ship.sh prints the .app on its last line ("simulator app ready: <app>" / "device app ready: <app>").
# A simulator build with no booted simulator prints the .app and exits 3:
# keep the artifact and the build-only status instead of losing both.
status=0
TRIPLE="$triple" "$ship" "$mode" ${team:+"$team"} | tee .kmp-ship.log || status=$?
app="$(sed -n 's/^\(simulator\|device\) app ready: //p' .kmp-ship.log | tail -n 1)"
if [ -z "$app" ] || [ ! -d "$app" ]; then
  rm -f .kmp-ship.log
  echo "kmp: ship.sh wrote no .app" >&2
  exit 1
fi
rm -f .kmp-ship.log

# Compose Multiplatform reads its resources from compose-resources/ at the root of the .app
if [ -d "$out/compose-resources" ]; then
  rm -rf "$app/compose-resources"
  cp -a "$out/compose-resources" "$app/"
  echo "[kmp] Compose resources copied into $app/compose-resources"
fi

if [ "$status" -ne 0 ]; then
  echo "kmp: $app is built; ship.sh exited $status (the simulator row is build-only without a booted simulator)" >&2
  exit "$status"
fi
