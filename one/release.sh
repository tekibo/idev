#!/usr/bin/env bash
# one/release.sh - One's own iOS release flow: archive, export, upload or
# install on a phone.
#
#   one/release.sh [PROJECT] --build-number N (--archive-only | --export-only |
#                   --upload | --install-device UDID) [MORE ONE FLAGS] [-- MORE]
#
# It runs `one release ios` under one/env.sh. --export-only and --upload end in
# `xcodebuild -exportArchive`, which needs the Xcode arm (swiftbuild/install.sh)
# plus a distribution identity; --install-device signs with codesign, answered
# by one/bin/codesign. For a route that stays on idev's own signing, see
# one/ship.sh.
set -euo pipefail
here=$(cd "$(dirname "$(readlink -f "$0")")" && pwd)
. "$here/env.sh"

project=.
extra=()
while [ $# -gt 0 ]; do
  case "$1" in
    -h | --help) sed -n '2,13p' "$0" | sed 's/^# \{0,1\}//'; exit 0 ;;
    --build-number | --out | --team-id | --install-device | --device-app | --expected-bundle-id | --provisioning-profile)
      extra+=("$1" "${2:?$1 needs a value}"); shift 2 ;;
    --archive-only | --export-only | --upload | --app-store | --prepare-device)
      extra+=("$1"); shift ;;
    --) shift; extra+=("$@"); break ;;
    -*) echo "one/release.sh: unknown option $1" >&2; exit 2 ;;
    *) project=$1; shift ;;
  esac
done

[ -n "$ONE_BIN" ] && [ -x "$ONE_BIN" ] || {
  echo "one/release.sh: the One CLI is not installed; run one/setup.sh (or idev one setup)" >&2
  exit 127
}
args=(release ios --root "$project" "${extra[@]}")
echo "== one ${args[*]}"
exec "$ONE_BIN" "${args[@]}"
