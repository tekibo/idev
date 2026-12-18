#!/usr/bin/env bash
# Build the Expo/React Native engine (react-native/engine) from the pinned
# swift-build checkout and link it into the contained root. Idempotent:
# a built binary at the destination is kept.
#
#   react-native/setup.sh          build (or reuse) + link
#   react-native/setup.sh --check  exit 0 when the engine binary is present
set -euo pipefail

case "${1:-}" in
  -h|--help) sed -n '2,9p' "$0" | sed 's/^# \{0,1\}//'; exit 0 ;;
esac

here=$(cd "$(dirname "$(readlink -f "$0")")" && pwd)
engine="$here/engine"
vendor="$engine/vendor/swift-build"
# Pinned swift-build commit the engine is built against (see engine/Package.swift).
SWIFT_BUILD_SHA=2d847030c63961cb1cf8cbb6ad2bc7245fa3cf987e0aed4e2bb1f8

IDEV_CONTAINED=1
IDEV_HOME="${IDEV_HOME:-$(cd "$here/.." && pwd)}"
if [ -n "${IDEV_CONTAINED:-}" ]; then
  dest="$IDEV_HOME/bin/expo-build-bin"
else
  dest="$here/engine/.build/release/expo-build"
fi

if [ "${1:-}" = "--check" ]; then
  [ -x "$dest" ] || [ -x "$engine/.build/release/expo-build" ]
  exit $?
fi

command -v swift >/dev/null || { echo "react-native/setup.sh: swift not on PATH" >&2; exit 1; }

if [ ! -d "$vendor" ]; then
  echo "== fetching pinned swift-build $SWIFT_BUILD_SHA"
  mkdir -p "$(dirname "$vendor")"
  git init -q "$vendor"
  git -C "$vendor" fetch -q --depth 1 https://github.com/swiftlang/swift-build "$SWIFT_BUILD_SHA"
  git -C "$vendor" checkout -q FETCH_HEAD
fi

built=$(cd "$engine" && swift build -c release --product expo-build --show-bin-path)
mkdir -p "$(dirname "$dest")"
ln -sfn "$built/expo-build" "$dest"
echo "expo engine: $dest"
