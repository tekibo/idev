#!/usr/bin/env bash
# one/device.sh - build a One app for an iPhone, install it with xtool (the
# signer), launch it, and optionally attach LLDB.
#
#   one/device.sh [--udid UDID] [--lldb] [--out DIR] [PROJECT]
#
# xtool's free-provisioning signs the app at install; nothing is signed here.
# --lldb stages the built app where device-run.sh --attach looks for symbols
# (xtool/<App>.app in a cache directory) and attaches to it.
set -euo pipefail
here=$(cd "$(dirname "$(readlink -f "$0")")" && pwd)
. "$here/env.sh"

udid=
lldb=0
out=
project=.
while [ $# -gt 0 ]; do
  case "$1" in
    -h | --help) sed -n '2,12p' "$0" | sed 's/^# \{0,1\}//'; exit 0 ;;
    --udid) udid=${2:?--udid needs a device UDID}; shift 2 ;;
    --lldb) lldb=1; shift ;;
    --out) out=${2:?--out needs a directory}; shift 2 ;;
    -*) echo "one/device.sh: unknown option $1" >&2; exit 2 ;;
    *) project=$1; shift ;;
  esac
done

xtool=${IDEV_HOME}/bin/xtool
[ -x "$xtool" ] || { echo "one/device.sh: xtool is not installed; run idev setup" >&2; exit 127; }

outdir=${out:-$project/.one/native/ios}
"$here/build.sh" --device --out "$outdir" "$project"
app=$(find "$outdir" -maxdepth 3 -type d -name '*.app' -print 2>/dev/null | sort -V | tail -n1)
[ -n "$app" ] || { echo "one/device.sh: the build wrote no .app under $outdir" >&2; exit 1; }

device_args=()
[ -n "$udid" ] && device_args=(--udid "$udid")
echo "== xtool install $app"
"$xtool" install "${device_args[@]}" "$app"
bundle=$(python3 -c 'import plistlib,sys; print(plistlib.load(open(sys.argv[1]+"/Info.plist","rb"))["CFBundleIdentifier"])' "$app")
echo "== xtool launch $bundle"
"$xtool" launch "${device_args[@]}" "$bundle"

if [ "$lldb" = 1 ]; then
  # device-run.sh --attach reads xtool/<App>.app for symbols and attaches to the
  # running app; stage it in the cache rather than writing into the project.
  stage=${XDG_CACHE_HOME:-$HOME/.cache}/idev-one/lldb/$(basename "$app")
  mkdir -p "$stage/xtool"
  ln -sfn "$(realpath "$app")" "$stage/xtool/$(basename "$app")"
  echo "== device-run.sh --attach (staged in $stage)"
  cd "$stage"
  attach_args=()
  [ -n "$udid" ] && attach_args=(--udid "$udid")
  exec "$ONE_ARM_ROOT/device-run.sh" --attach "${attach_args[@]}"
fi
