#!/usr/bin/env bash
# tvos: Apple TV pair, install, launch and status over a userspace tunnel.
#
#   ./tvos.sh pair [--name NAME] [--udid ID]
#   ./tvos.sh status [--json] [--no-browse]
#   ./tvos.sh install --bundle APP --bundle-id ID [--tunnel SPEC] [--dev-server-url URL]
#   ./tvos.sh launch --bundle-id ID [--tunnel SPEC]
#
# No root by default: pymobiledevice3 builds an in-process userspace
# RemotePairing tunnel (--remotepairing). --tunnel UDID or UDID@HOST:PORT uses
# an existing tunneld instead.
set -euo pipefail

IDEV_HOME="${IDEV_HOME:-$HOME/.local/share/idev}"
PMD3="$IDEV_HOME/pymobile3-venv/bin/pymobiledevice3"
[ -x "$PMD3" ] || { echo "tvos: pymobiledevice3 missing at $PMD3; run ./install-toolchain.sh" >&2; exit 127; }
PAIRINGS="$HOME/.pymobiledevice3"
[ -d "$PAIRINGS" ] || PAIRINGS="$IDEV_HOME/state/pymobiledevice3"

usage() { sed -n '2,12p' "$0" | sed 's/^# \{0,1\}//'; }
tunnel_args() { if [ -n "${tunnel:-}" ]; then printf '%s' "--tunnel $tunnel"; else printf '%s' "--remotepairing"; fi; }

cmd=${1:-status}
[ $# -gt 0 ] && shift
case "$cmd" in
  pair)
    name=""; udid=""
    while [ $# -gt 0 ]; do case "$1" in --name) name=$2; shift 2 ;; --udid) udid=$2; shift 2 ;; *) echo "tvos pair: unknown $1" >&2; exit 2 ;; esac; done
    args=(remote pair)
    [ -n "$name" ] && args+=(--name "$name")
    [ -n "$udid" ] && args+=(--udid "$udid")
    exec "$PMD3" "${args[@]}" ;;
  status)
    json=0; browse=1
    while [ $# -gt 0 ]; do case "$1" in --json) json=1 ;; --no-browse) browse=0 ;; *) echo "tvos status: unknown $1" >&2; exit 2 ;; esac; shift; done
    records=$(ls "$PAIRINGS"/remote_*.plist 2>/dev/null | wc -l)
    seen=""
    [ "$browse" = 1 ] && seen=$("$PMD3" remote browse --timeout 3 2>/dev/null || true)
    if [ "$json" = 1 ]; then
      printf '{"pairing_records":%s,"devices":[' "$records"
      first=1
      while IFS= read -r line; do
        [ -n "$line" ] || continue
        [ "$first" = 1 ] || printf ','
        first=0
        printf '"%s"' "$(printf '%s' "$line" | sed 's/\\/\\\\/g; s/"/\\"/g')"
      done <<<"$seen"
      printf ']}\n'
    else
      echo "pairing records: $records ($PAIRINGS)"
      if [ -n "$seen" ]; then echo "reachable:"; printf '%s\n' "$seen"; else echo "reachable: none found"; fi
    fi ;;
  install)
    bundle=""; bid=""; tunnel=""; devurl=""
    while [ $# -gt 0 ]; do case "$1" in --bundle) bundle=$2; shift 2 ;; --bundle-id) bid=$2; shift 2 ;; --tunnel) tunnel=$2; shift 2 ;; --dev-server-url) devurl=$2; shift 2 ;; *) echo "tvos install: unknown $1" >&2; exit 2 ;; esac; done
    [ -n "$bundle" ] && [ -n "$bid" ] || { echo "tvos install: --bundle and --bundle-id are required" >&2; exit 2; }
    read -r -a targs <<<"$(tunnel_args)"
    "$PMD3" apps install "$bundle" --developer "${targs[@]}"
    env_args=()
    [ -n "$devurl" ] && env_args=(--env "EXDevMenuDisableAutoLaunch=true" --env "RCT_METRO_PORT=${devurl##*:}")
    exec "$PMD3" developer core-device launch-application "$bid" "${targs[@]}" "${env_args[@]}" ;;
  launch)
    bid=""; tunnel=""
    while [ $# -gt 0 ]; do case "$1" in --bundle-id) bid=$2; shift 2 ;; --tunnel) tunnel=$2; shift 2 ;; *) echo "tvos launch: unknown $1" >&2; exit 2 ;; esac; done
    [ -n "$bid" ] || { echo "tvos launch: --bundle-id is required" >&2; exit 2; }
    read -r -a targs <<<"$(tunnel_args)"
    exec "$PMD3" developer core-device launch-application "$bid" "${targs[@]}" ;;
  -h|--help|help) usage ;;
  *) echo "tvos: unknown command $cmd" >&2; usage >&2; exit 2 ;;
esac
