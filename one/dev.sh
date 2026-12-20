#!/usr/bin/env bash
# one/dev.sh - run a One app in the iOS Simulator on Linux, with hot reload.
#
#   one/dev.sh [--device UDID] [PROJECT]
#
# `one dev --target ios-simulator` builds a development app, installs it on the
# simulator and connects it to the dev server. The simulator is x86Sim's
# (one/bin/simctl maps simctl install/launch onto `x86sim install` and
# `x86sim launch`); --device picks one of its phones, default the booted one.
set -euo pipefail
here=$(cd "$(dirname "$(readlink -f "$0")")" && pwd)
. "$here/env.sh"

device=
project=.
while [ $# -gt 0 ]; do
  case "$1" in
    -h | --help) sed -n '2,9p' "$0" | sed 's/^# \{0,1\}//'; exit 0 ;;
    --device) device=${2:?--device needs a simulator UDID}; shift 2 ;;
    -*) echo "one/dev.sh: unknown option $1" >&2; exit 2 ;;
    *) project=$1; shift ;;
  esac
done

[ -n "$ONE_BIN" ] && [ -x "$ONE_BIN" ] || {
  echo "one/dev.sh: the One CLI is not installed; run one/setup.sh (or idev one setup)" >&2
  exit 127
}
command -v x86sim >/dev/null 2>&1 || {
  echo "one/dev.sh: x86sim is not installed (it runs the iOS Simulator on Linux)" >&2
  exit 127
}
[ -d "$project" ] || { echo "one/dev.sh: no such directory: $project" >&2; exit 2; }

args=(dev --target ios-simulator --root "$project")
[ -n "$device" ] && args+=(--device "$device")
echo "== one ${args[*]}"
exec "$ONE_BIN" "${args[@]}"
