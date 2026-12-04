#!/usr/bin/env bash
# Prepare the NativeScript iOS platform through the idev ns wrapper:
#
#   prepare.sh [PROJECT_DIR]
#
# Writes PROJECT_DIR/platforms/ios, installs the Linux metadata generator and
# types the project's file references (fix-project.py). Run idev nativescript
# build to compile the prepared project with the xcode arm.
set -euo pipefail
here=$(cd "$(dirname "$(readlink -f "$0")")" && pwd)
project=${1:-$PWD}
if [ ! -f "$project/package.json" ]; then
  echo "nativescript: no package.json in $project" >&2
  exit 1
fi
cd "$project"
exec "$here/ns" prepare ios
