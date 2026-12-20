#!/usr/bin/env bash
# one/build.sh - build a One app for iOS with this repo's toolchain.
#
#   one/build.sh [--device] [--out DIR] [PROJECT] [-- ONE BUILD OPTIONS]
#
# The iOS Simulator (arm64, run by x86Sim) is the default; --device builds for an
# iPhone. One's own command runs under one/env.sh, whose preload answers its
# Mac-host checks and whose shims answer the Darwin tools it calls:
#
#   one build --target ios-simulator|ios --root PROJECT [--outdir DIR]
#
# Anything after -- is passed to `one build` unchanged (for example
# --signing-identity or --provisioning-profile on a device build).
set -euo pipefail
here=$(cd "$(dirname "$(readlink -f "$0")")" && pwd)
. "$here/env.sh"

device=0
out=
project=.
while [ $# -gt 0 ]; do
  case "$1" in
    -h | --help) sed -n '2,14p' "$0" | sed 's/^# \{0,1\}//'; exit 0 ;;
    --device) device=1; shift ;;
    --out) out=${2:?--out needs a directory}; shift 2 ;;
    --) shift; break ;;
    -*) echo "one/build.sh: unknown option $1" >&2; exit 2 ;;
    *) project=$1; shift ;;
  esac
done

[ -n "$ONE_BIN" ] && [ -x "$ONE_BIN" ] || {
  echo "one/build.sh: the One CLI is not installed; run one/setup.sh (or idev one setup)" >&2
  exit 127
}
[ -d "$project" ] || { echo "one/build.sh: no such directory: $project" >&2; exit 2; }

target=ios-simulator
[ "$device" = 1 ] && target=ios
args=(build --target "$target" --root "$project")
[ -n "$out" ] && args+=(--outdir "$out")
args+=("$@")
echo "== one ${args[*]}"
exec "$ONE_BIN" "${args[@]}"
