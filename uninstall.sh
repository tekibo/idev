#!/usr/bin/env bash
# uninstall: remove the contained idev root.
#
# Everything idev installs lives under $IDEV_HOME (default
# ~/.local/share/idev): the pinned Swift toolchain, the Darwin SDK and tools,
# xtool, the pymobiledevice3 venv, portable Ruby and gems, the Expo engine, the
# contained runtime and caches. Removing that one directory is the uninstall.
#
# Apple auth state is NOT inside it and is kept: the xtool token at
# ~/.config/xtool/data/XTLAuthToken and the pymobiledevice3 pairing records at
# ~/.pymobiledevice3. --purge-auth removes them too, after its own phrase.
# Host packages (pacman etc.) are never touched.
#
#   ./uninstall.sh --dry-run
#   ./uninstall.sh --yes
#   ./uninstall.sh --purge-auth
set -euo pipefail

IDEV_HOME="${IDEV_HOME:-$HOME/.local/share/idev}"
TOKEN="$HOME/.config/xtool/data/XTLAuthToken"
PAIRINGS="$HOME/.pymobiledevice3"
yes=0; dry=0; purge=0
for arg in "$@"; do
  case "$arg" in
    --yes) yes=1 ;;
    --dry-run) dry=1 ;;
    --purge-auth) purge=1 ;;
    -h|--help) sed -n '2,18p' "$0" | sed 's/^# \{0,1\}//'; exit 0 ;;
    *) echo "uninstall: unknown option $arg" >&2; exit 2 ;;
  esac
done

case "$IDEV_HOME" in
  /|"$HOME"|"$HOME"/*) : ;;
  *) echo "uninstall: refusing to remove $IDEV_HOME (not under \$HOME)" >&2; exit 1 ;;
esac
[ "$IDEV_HOME" != "$HOME" ] && [ "$IDEV_HOME" != "/" ] || {
  echo "uninstall: refusing to remove $IDEV_HOME" >&2; exit 1; }

bytes=0
[ -d "$IDEV_HOME" ] && bytes=$(du -sb "$IDEV_HOME" 2>/dev/null | cut -f1)
echo "remove: $IDEV_HOME ($(numfmt --to=iec "${bytes:-0}" 2>/dev/null || echo "${bytes:-0} bytes"))"
echo "keep:   host packages (never touched)"
echo "keep:   Apple auth: $TOKEN"
echo "keep:   pairing records: $PAIRINGS"
[ "$purge" = 1 ] && echo "PURGE:  the auth state above will also be removed"
if [ "$dry" = 1 ]; then
  exit 0
fi

if [ "$yes" = 0 ]; then
  if [ "$purge" = 1 ]; then phrase="remove idev and auth"; else phrase="remove idev"; fi
  printf 'Type "%s" to confirm: ' "$phrase"
  read -r answer
  [ "$answer" = "$phrase" ] || { echo "uninstall: not confirmed"; exit 1; }
fi

rm -rf -- "$IDEV_HOME"
if [ "$purge" = 1 ]; then
  rm -f -- "$TOKEN"
  rm -rf -- "$PAIRINGS"
  echo "removed: $IDEV_HOME, auth state"
else
  echo "removed: $IDEV_HOME (auth state kept)"
fi
