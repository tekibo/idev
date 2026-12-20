# one/env.sh - the environment every One arm command runs with.
#
#   . one/env.sh        in a bash script
#   eval "$(one/env.sh)" in a shell
#
# It puts the arm's shims first on PATH and loads one/preload.js into every Bun
# process (the `one` CLI is a Bun binary): the preload answers One's host checks
# as on a Mac, and Bun's --target makes the AOT step write into a Mach-O template
# on a Linux host. Nothing here modifies One's tree.
#
# One is a cross-platform framework, so it is installed globally in
# ~/.local/bin (one/setup.sh) and its runtimes live in ~/.one; IDEV_HOME keeps
# only the Apple toolchain, as for every other app this repo builds.

ONE_ARM_ROOT=$(cd "$(dirname "$(readlink -f "${BASH_SOURCE[0]:-$0}")")/.." && pwd)

IDEV_HOME="${IDEV_HOME:-$HOME/.local/share/idev}"
DARWIN_SDK_BUNDLE="${DARWIN_SDK_BUNDLE:-$IDEV_HOME/.config/swiftpm/swift-sdks/darwin.artifactbundle}"
ONE_HOME="${ONE_HOME:-$HOME/.one}"
ONE_IMAGE_TOOL="${ONE_IMAGE_TOOL:-$ONE_ARM_ROOT/one/tools/prepare-image.py}"

swift_bin=""
for d in "$IDEV_HOME"/toolchains/swift-*/usr/bin; do
  [ -x "$d/swiftc" ] && { swift_bin=$d; break; }
done
if [ -z "$swift_bin" ]; then
  swiftc_path=$(command -v swiftc || true)
  [ -n "$swiftc_path" ] && swift_bin=$(dirname "$(readlink -f "$swiftc_path")")
fi

if [ -n "${ONE_BIN:-}" ]; then
  :
elif [ -x "$HOME/.local/bin/one" ]; then
  ONE_BIN="$HOME/.local/bin/one"
else
  ONE_BIN=$(command -v one || true)
fi

PATH="$ONE_ARM_ROOT/one/bin:$ONE_ARM_ROOT/linux-bin${swift_bin:+:$swift_bin}:${IDEV_HOME}/bin:$PATH"
if [ -z "${BUN_OPTIONS:-}" ] || [[ "$BUN_OPTIONS" != *"$ONE_ARM_ROOT/one/preload.js"* ]]; then
  BUN_OPTIONS="--preload $ONE_ARM_ROOT/one/preload.js --target=bun-darwin-arm64${BUN_OPTIONS:+ $BUN_OPTIONS}"
fi

export ONE_ARM_ROOT IDEV_HOME DARWIN_SDK_BUNDLE ONE_HOME ONE_IMAGE_TOOL ONE_BIN PATH BUN_OPTIONS
unset swift_bin swiftc_path
