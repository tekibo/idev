#!/usr/bin/env bash
# Godot 4 iOS export on Linux: the official Linux editor, headless, with the
# official iOS export template. Its "export project only" mode writes the Xcode
# project; building the .ipa is the only step Godot keeps for macOS. The Xcode
# project then builds with the generic xcode arm (idev xcodebuild).
#
#   export.sh PROJECT_DIR OUT_DIR [PRESET]
#
# idev installs the editor and template under $IDEV_HOME/games/godot with pinned
# URLs and SHA-256 (idev godot setup) and passes their paths here. The template's
# iOS-simulator library is x86_64 only, so the exported project is built for iOS
# devices (arm64, unsigned) and converted for a simulator at install time. Use
# the Compatibility renderer for simulator runs.
set -euo pipefail
: "${IDEV_HOME:?run idev setup}"
: "${IDEV_GODOT_EDITOR:?run idev godot setup}"
: "${IDEV_GODOT_TEMPLATES:?run idev godot setup}"
: "${IDEV_GODOT_VERSION:?run idev godot setup}"
edit=$IDEV_GODOT_EDITOR
templates=$IDEV_GODOT_TEMPLATES
[ -x "$edit" ] || { echo "godot: no editor at $edit (run idev godot setup)" >&2; exit 1; }
[ -f "$templates/ios.zip" ] || { echo "godot: the iOS export template is missing at $templates/ios.zip (run idev godot setup)" >&2; exit 1; }
[ $# -ge 2 ] || { echo "usage: $0 PROJECT_DIR OUT_DIR [PRESET]" >&2; exit 2; }
proj=$(cd "$1" && pwd)
mkdir -p "$2"
out=$(cd "$2" && pwd)
[ -f "$proj/project.godot" ] || { echo "godot: no project.godot in $proj" >&2; exit 1; }
preset=${3:-}
if [ -z "$preset" ]; then
  preset=$(awk -F'"' '/^name=/{n=$2} /^platform="iOS"/{print n; exit}' "$proj/export_presets.cfg" 2>/dev/null || true)
fi
[ -n "$preset" ] || { echo "godot: no iOS export preset in $proj/export_presets.cfg (add one in the editor: Project > Export > iOS)" >&2; exit 1; }
name=$(sed -n 's/^config\/name="\(.*\)"/\1/p' "$proj/project.godot" | head -n1 | tr -c 'A-Za-z0-9_\n' '_')
name=${name:-app}
# an export directory inside the project must not be imported as project files
case "$out/" in "$proj"/*) touch "$out/.gdignore" ;; esac
echo "== Godot $IDEV_GODOT_VERSION: import $proj"
"$edit" --headless --path "$proj" --import >/dev/null 2>&1 || true
echo "== Godot $IDEV_GODOT_VERSION: export \"$preset\" to $out (Xcode project)"
log=$out/export.log
# Godot returns non-zero when only the .ipa step (macOS) was skipped; the Xcode
# project is what counts, and the existence check below is the gate.
"$edit" --headless --path "$proj" --export-debug "$preset" "$out/$name.ipa" >"$log" 2>&1 || true
grep -E '^(ERROR|WARNING)' "$log" | grep -v '\.ipa can only be built on macOS' >&2 || true
xcodeproj=$(ls -d "$out"/*.xcodeproj 2>/dev/null | head -n1 || true)
[ -n "$xcodeproj" ] || { echo "godot: the export wrote no Xcode project (log: $log)" >&2; exit 1; }
echo "xcodeproj: $xcodeproj"
