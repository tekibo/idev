#!/usr/bin/env bash
# one/ship.sh - sign, package and upload a One iOS app with idev's own tools,
# without Xcode's export step.
#
#   one/ship.sh [--upload] [--build-number N] [--app APP] [--out DIR] [PROJECT]
#
# Steps: build the device app with One (unless --app), compile the app icon
# catalog, stamp the App Store Info.plist keys, create or load a distribution
# identity (tools/asc.py identity; a local TEST identity without a key), fill
# the team prefix, sign every framework, extension and the app with rcodesign,
# package Payload/ into an .ipa, validate it offline, and with --upload send it
# to App Store Connect.
#
# --upload needs ASC_KEY_PATH, ASC_ISSUER_ID and ASC_KEY_ID, and the app record
# in App Store Connect, as ship.sh does. For One's own archive/export flow use
# one/release.sh instead.
set -euo pipefail
here=$(cd "$(dirname "$(readlink -f "$0")")" && pwd)
. "$here/env.sh"
root=$ONE_ARM_ROOT

upload=0
build=
app=
out=
project=.
while [ $# -gt 0 ]; do
  case "$1" in
    -h | --help) sed -n '2,20p' "$0" | sed 's/^# \{0,1\}//'; exit 0 ;;
    --upload) upload=1; shift ;;
    --build-number) build=${2:?--build-number needs a value}; shift 2 ;;
    --app) app=${2:?--app needs an .app}; shift 2 ;;
    --out) out=${2:?--out needs a directory}; shift 2 ;;
    -*) echo "one/ship.sh: unknown option $1" >&2; exit 2 ;;
    *) project=$1; shift ;;
  esac
done

[ -n "$ONE_BIN" ] && [ -x "$ONE_BIN" ] || {
  echo "one/ship.sh: the One CLI is not installed; run one/setup.sh (or idev one setup)" >&2
  exit 127
}

if [ -z "$app" ]; then
  outdir=${out:-$project/.one/native/ios}
  "$here/build.sh" --device --out "$outdir" "$project"
  app=$(find "$outdir" -maxdepth 3 -type d -name '*.app' -print 2>/dev/null | sort -V | tail -n1)
fi
[ -n "$app" ] && [ -d "$app" ] || { echo "one/ship.sh: no .app to ship" >&2; exit 1; }

PY=${IDEV_HOME}/pymobile3-venv/bin/python
[ -x "$PY" ] || PY=python3
ASC=$root/tools/asc.py
RC=${IDEV_HOME}/bin/rcodesign
[ -x "$RC" ] || RC=$(command -v rcodesign || true)
[ -n "$RC" ] || { echo "one/ship.sh: rcodesign is not installed; run idev setup" >&2; exit 127; }

build=${build:-$(date -u +%Y%m%d%H%M)}
sign_dir=${ONE_SIGN_DIR:-$project/.one/signing}

echo "== app icon catalog"
ACTOOL=${ACTOOL:-$DARWIN_SDK_BUNDLE/Developer/Platforms/iPhoneOS.platform/Developer/usr/bin/actool}
PY="$PY" ACTOOL="$ACTOOL" "$root/tools/compile-app-icon.sh" "$app"

echo "== App Store Info.plist keys and frameworks"
"$PY" "$ASC" stamp "$app" "$build"
"$PY" "$ASC" frameworks "$app"
"$PY" "$ASC" stamp-sdk "$app"

echo "== distribution identity"
if [ -n "${ASC_KEY_ID:-}" ]; then
  "$PY" "$ASC" identity "$app" "$sign_dir"
else
  "$PY" "$ASC" test-identity "$app" "$sign_dir"
fi
team=$("$PY" -c 'import plistlib,sys; print(plistlib.load(open(sys.argv[1],"rb"))["com.apple.developer.team-identifier"])' "$sign_dir/entitlements.plist")
[[ "$team" =~ ^[A-Z0-9]{10}$ ]] || { echo "one/ship.sh: team id '$team' is not a bare 10-character team id" >&2; exit 1; }
"$PY" "$root/tools/fill-team-prefix.py" --team "$team" "$app"

echo "== signature (rcodesign)"
sign_args=(--pem-file "$sign_dir/key.pem" --certificate-der-file "$sign_dir/cert.der" --team-name "$team")
shopt -s nullglob
for framework in "$app"/Frameworks/*.framework; do
  "$RC" sign "${sign_args[@]}" "$framework"
done
for appex in "$app"/PlugIns/*.appex; do
  stem=$(basename "$appex" .appex)
  ent=$sign_dir/$stem-entitlements.plist
  [ -f "$ent" ] || ent=$sign_dir/entitlements.plist
  "$RC" sign "${sign_args[@]}" --entitlements-xml-file "$ent" "$appex"
done
shopt -u nullglob
"$RC" sign "${sign_args[@]}" --entitlements-xml-file "$sign_dir/entitlements.plist" "$app"

echo "== package"
stage=${XDG_CACHE_HOME:-$HOME/.cache}/idev-one/package
trap 'rm -rf "$stage"' EXIT
rm -rf "$stage"
mkdir -p "$stage/Payload"
cp -a "$app" "$stage/Payload/"
ipa_dir=${out:-$project/.one}
mkdir -p "$ipa_dir"
ipa=$(realpath -m "$ipa_dir/$(basename "$app" .app).ipa")
rm -f "$ipa"
(cd "$stage" && zip -qry "$ipa" Payload)
echo "wrote $ipa"

echo "== offline App Store validation"
"$PY" "$ASC" validate "$ipa"

if [ "$upload" = 1 ]; then
  : "${ASC_KEY_ID:?--upload needs ASC_KEY_ID}" "${ASC_ISSUER_ID:?--upload needs ASC_ISSUER_ID}" "${ASC_KEY_PATH:?--upload needs ASC_KEY_PATH (the .p8 file)}"
  export ASC_KEY_ID ASC_ISSUER_ID ASC_KEY_PATH
  echo "== upload"
  "$PY" "$ASC" upload "$ipa"
fi
