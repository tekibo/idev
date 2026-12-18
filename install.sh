#!/usr/bin/env bash
# install: put this tree in $IDEV_HOME and the idev dispatcher on PATH.
#
# The tree and every runtime artifact share one root ($IDEV_HOME, default
# ~/.local/share/idev). The entry point is linked into $IDEV_BIN_DIR (default
# ~/.local/bin); the dispatcher resolves its own real path, so the link puts it
# back at the tree root. Runtime data already in the root (toolchains, SDK,
# caches) is left untouched.
#
#   ./install.sh --dry-run
#   ./install.sh
#   IDEV_HOME=/mnt/idev IDEV_BIN_DIR=~/.local/bin ./install.sh
set -euo pipefail

here=$(cd "$(dirname "$(readlink -f "$0")")" && pwd)
IDEV_HOME="${IDEV_HOME:-$HOME/.local/share/idev}"
bin_dir="${IDEV_BIN_DIR:-$HOME/.local/bin}"
dry=0
for arg in "$@"; do
  case "$arg" in
    --dry-run) dry=1 ;;
    -h|--help) sed -n '2,11p' "$0" | sed 's/^# \{0,1\}//'; exit 0 ;;
    *) echo "install: unknown option $arg" >&2; exit 2 ;;
  esac
done

case "$IDEV_HOME" in
  /|"$HOME") echo "install: refusing to use $IDEV_HOME as the root" >&2; exit 1 ;;
esac
[ "$IDEV_HOME" != "$here" ] || { echo "install: the tree is already at $IDEV_HOME" >&2; exit 1; }
[ -f "$here/idev" ] || { echo "install: no idev dispatcher in $here" >&2; exit 1; }

echo "tree: $here"
echo "root: $IDEV_HOME (runtime data kept)"
echo "link: $bin_dir/idev -> $IDEV_HOME/idev"
[ "$dry" = 1 ] && exit 0

mkdir -p "$IDEV_HOME" "$bin_dir"
exclude=()
case "$IDEV_HOME" in
  "$here"/*) exclude+=("--exclude=${IDEV_HOME#"$here"/}") ;;
esac
tar -cf - -C "$here" --exclude=.git --exclude=.internal "${exclude[@]}" . | tar -xf - -C "$IDEV_HOME"
chmod +x "$IDEV_HOME/idev"
ln -sfn "$IDEV_HOME/idev" "$bin_dir/idev"
printf '%s %s %s\n' "$here" "$(git -C "$here" rev-parse --abbrev-ref HEAD 2>/dev/null || echo main)" "$(git -C "$here" rev-parse --short HEAD 2>/dev/null || echo unknown)" > "$IDEV_HOME/.idev-source"
echo "installed: run idev next"
