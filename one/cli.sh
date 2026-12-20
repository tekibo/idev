#!/usr/bin/env bash
# idev one - the One arm's command table (wired by `idev one ...`).
#
#   idev one setup [--check]   install or check the One CLI and its prerequisites
#   idev one build [args]     build for the iOS Simulator (default) or a device
#   idev one dev [args]       run in the iOS Simulator with hot reload
#   idev one device [args]    build, install, launch, attach on an iPhone
#   idev one release [args]   One's archive/export/upload/install flow
#   idev one ship [args]      idev's sign/package/upload flow
#   idev one env              print the arm's environment: eval "$(idev one env)"
#   idev one doctor           check what the arm needs on this machine
set -euo pipefail
here=$(cd "$(dirname "$(readlink -f "$0")")" && pwd)

usage() {
  sed -n '2,11p' "$0" | sed 's/^# \{0,1\}//'
}

cmd=${1:-}
[ $# -gt 0 ] && shift
case "$cmd" in
  setup | build | dev | device | release | ship) exec "$here/$cmd.sh" "$@" ;;
  env)
    . "$here/env.sh"
    printf 'export PATH=%q\n' "$PATH"
    printf 'export BUN_OPTIONS=%q\n' "$BUN_OPTIONS"
    printf 'export DARWIN_SDK_BUNDLE=%q\n' "$DARWIN_SDK_BUNDLE"
    printf 'export ONE_HOME=%q\n' "$ONE_HOME"
    printf 'export ONE_IMAGE_TOOL=%q\n' "$ONE_IMAGE_TOOL"
    [ -n "$ONE_BIN" ] && printf 'export ONE_BIN=%q\n' "$ONE_BIN"
    ;;
  doctor) exec "$here/setup.sh" --check ;;
  "" | -h | --help | help) usage ;;
  *) echo "idev one: unknown command $cmd" >&2; usage >&2; exit 2 ;;
esac
