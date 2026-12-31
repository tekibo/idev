#!/usr/bin/env bash
# update: keep the installed tree current from the checkout it came from.
#
# install.sh records the source checkout and branch in $IDEV_HOME/.idev-source.
# The installed tree is a copy, so updates are: check the source, fast-forward
# it, reinstall the tree with install.sh, then report the next setup step.
#
#   ./update.sh check    # local vs origin/<branch> (uses the last fetch)
#   ./update.sh apply    # fetch, fast-forward, reinstall, next
#   ./update.sh clean    # remove download and build caches (SDK/auth/xips kept)
set -euo pipefail

IDEV_HOME="${IDEV_HOME:-$HOME/.local/share/idev}"
src_file="$IDEV_HOME/.idev-source"
cmd=${1:-check}

source_record() {
  [ -f "$src_file" ] || { echo "update: no source checkout recorded at $src_file; run ./install.sh from the checkout" >&2; exit 1; }
  read -r src branch installed < "$src_file"
  [ -d "$src/.git" ] || { echo "update: recorded checkout $src is not a git repository" >&2; exit 1; }
}

case "$cmd" in
  check)
    source_record
    local_sha=$(git -C "$src" rev-parse --short HEAD)
    remote_sha=$(git -C "$src" rev-parse --short "origin/$branch" 2>/dev/null || echo unknown)
    behind=$(git -C "$src" rev-list --count "HEAD..origin/$branch" 2>/dev/null || echo 0)
    echo "source:    $src ($branch)"
    echo "local:     $local_sha"
    echo "origin:    $remote_sha"
    echo "installed: ${installed:-unknown}"
    if [ "$behind" -gt 0 ]; then
      echo "behind: $behind commit(s); run ./update.sh apply"
      exit 3
    fi
    if [ -n "$installed" ] && [ "$installed" != "$local_sha" ]; then
      echo "installed tree is behind the checkout; run ./install.sh (or ./update.sh apply)"
      exit 3
    fi
    echo "up to date"
    ;;
  apply)
    source_record
    git -C "$src" fetch --quiet origin
    git -C "$src" pull --ff-only --quiet
    "$src/install.sh"
    hash -r
    echo "--- installed; next setup step:"
    "$IDEV_HOME/idev" next | tail -1
    ;;
  clean)
    kept=()
    for path in cache/downloads cache/runtime/extra .cache/clang; do
      [ -e "$IDEV_HOME/$path" ] && rm -rf "$IDEV_HOME/$path" && kept+=("$path")
    done
    if [ ${#kept[@]} -eq 0 ]; then echo "update clean: nothing to remove"; else echo "update clean: removed ${kept[*]} (SDK, auth, xips and installed payloads kept)"; fi
    ;;
  -h|--help|help) sed -n '2,13p' "$0" | sed 's/^# \{0,1\}//' ;;
  *) echo "update: unknown command $cmd" >&2; exit 2 ;;
esac
