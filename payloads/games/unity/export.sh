#!/usr/bin/env bash
# A Unity project's iOS Xcode project (IL2CPP), exported by an external Unity
# editor for Linux and made buildable on Linux:
#
#   export.sh PROJECT_DIR OUT_DIR [--device]
#
# Then the generic xcode arm builds OUT_DIR/Unity-iPhone.xcodeproj. idev never
# installs Unity: UNITY_EDITOR names the editor binary, else
# ~/Unity/Hub/Editor/<the project's version>/Editor/Unity (where Unity Hub and
# Unity's CLI install it). UNITY_HOME is the home directory the editor runs
# with (its license and settings), when that is not $HOME.
#
# IdevBuild.cs (copied into Assets/Editor for the run, removed after) exports
# the build settings' scenes for the arm64 simulator (--device: devices).
# fix-project.py swaps the export's macOS IL2CPP for the editor's Linux one and
# gives its script phases a libtool stand-in and llvm-nm.
set -euo pipefail
: "${IDEV_HOME:?run idev setup}"
: "${IDEV_PYTHON:?run idev setup --python}"
here=$(cd "$(dirname "$0")" && pwd)
[ $# -ge 2 ] || { echo "usage: $0 PROJECT_DIR OUT_DIR [--device]" >&2; exit 2; }
proj=$(cd "$1" && pwd)
mkdir -p "$2"
out=$(cd "$2" && pwd)
dev=; [ "${3:-}" = --device ] && dev=-device
ver=$(sed -n 's/^m_EditorVersion: *//p' "$proj/ProjectSettings/ProjectVersion.txt" 2>/dev/null | head -n1)
uhome=${UNITY_HOME:-$HOME}
editor=${UNITY_EDITOR:-$uhome/Unity/Hub/Editor/$ver/Editor/Unity}
[ -x "$editor" ] || {
  echo "unity: no editor at $editor" >&2
  echo "unity: Unity is external; install it with the Unity Hub or Unity's CLI, then set UNITY_EDITOR" >&2
  exit 1
}
edir=$(dirname "$editor")
[ -d "$edir/Data/PlaybackEngines/iOSSupport" ] || [ -d "$edir/../../PlaybackEngines/iOSSupport" ] ||
  ls -d "$edir"/Data/PlaybackEngines/*[Ii][Oo][Ss]* >/dev/null 2>&1 ||
  { echo "unity: the editor has no iOS Build Support (install the iOS module in the Unity Hub)" >&2; exit 1; }
added=
if [ ! -f "$proj/Assets/Editor/IdevBuild.cs" ]; then
  mkdir -p "$proj/Assets/Editor"
  cp "$here/IdevBuild.cs" "$proj/Assets/Editor/IdevBuild.cs"
  added=1
fi
cleanup() { [ -n "$added" ] && rm -f "$proj/Assets/Editor/IdevBuild.cs" "$proj/Assets/Editor/IdevBuild.cs.meta"; true; }
trap cleanup EXIT
log=$out.unity.log
echo "== Unity $ver: export $proj for iOS (IL2CPP${dev:+, devices}) -> $out"
rc=0
HOME=$uhome "$editor" -batchmode -quit -nographics -projectPath "$proj" -executeMethod IdevBuild.IOS -buildOutput "$out" $dev \
  -logFile "$log" || rc=$?
if [ $rc != 0 ] || ! grep -q "idev: build Succeeded" "$log"; then
  grep -E "idev:|[Ll]icense|error CS|Error" "$log" 2>/dev/null | grep -v "^\s*$" | tail -15 >&2 || true
  echo "unity: the export failed (log: $log)" >&2
  exit 1
fi
"$IDEV_PYTHON" -I "$here/fix-project.py" "$out" "$edir"
echo "xcodeproj: $out/Unity-iPhone.xcodeproj"
