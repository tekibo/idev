package cocoapods

import (
	"os"
	"path/filepath"

	"github.com/tekibo/idev/internal/platform/config"
)

// wrapper runs the pinned CocoaPods on the portable Ruby. It is self-relative
// so a moved private root keeps working, and it adds exactly one Node preload:
// the RN arm's platform gate when that arm is installed (it already carries
// upstream's Expo scanner fix), otherwise the layer's node-linux.js.
const wrapper = `#!/bin/sh
set -eu
SELF=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
ROOT=$(dirname -- "$SELF")
LAYER="$ROOT/cocoapods"
export IDEV_HOME="$ROOT"
export GEM_HOME="$LAYER/gems"
export GEM_PATH="$LAYER/gems"
export GEM_SPEC_CACHE="$ROOT/cache/cocoapods/specs"
unset RUBYLIB BUNDLE_GEMFILE BUNDLER_SETUP
export RUBYOPT="-r$LAYER/hooks/linux.rb"
export COCOAPODS_DISABLE_STATS=1
export CP_HOME_DIR="${CP_HOME_DIR:-$ROOT/cache/cocoapods}"
case "${LANG:-}${LC_ALL:-}" in
    *UTF-8*|*utf8*) ;;
    *) export LANG=C.UTF-8 ;;
esac
PRELOAD="$LAYER/hooks/node-linux.js"
if [ -f "$ROOT/react-native/tools/node-darwin.js" ]; then
    PRELOAD="$ROOT/react-native/tools/node-darwin.js"
fi
case " ${NODE_OPTIONS:-} " in
    *node-darwin.js*|*node-linux.js*) ;;
    *) export NODE_OPTIONS="--require \"$PRELOAD\"${NODE_OPTIONS:+ $NODE_OPTIONS}" ;;
esac
APP_ROOT="$PWD"
if [ -f "$APP_ROOT/../app.json" ] || { [ "$(basename -- "$APP_ROOT")" = ios ] && [ -f "$APP_ROOT/../package.json" ]; }; then
    APP_ROOT=$(CDPATH= cd -- "$APP_ROOT/.." && pwd)
fi
PATCH="$ROOT/react-native/expo/bin/patch-expo-autolinking.py"
if [ -x "$PATCH" ] && [ -d "$APP_ROOT/node_modules" ]; then
    PYTHON="$ROOT/python/bin/python3"
    if [ ! -x "$PYTHON" ]; then
        echo "pod: private Python not installed at $PYTHON; run idev setup --python" >&2
        exit 1
    fi
    "$PYTHON" "$PATCH" "$APP_ROOT" >/dev/null 2>&1 || true
fi
SHIMS="$LAYER/shims"
if [ -d "$ROOT/flutter/shims" ]; then
    SHIMS="$SHIMS:$ROOT/flutter/shims"
fi
if [ -f "$APP_ROOT/node_modules/react-native/package.json" ] || [ -f "$APP_ROOT/node_modules/expo/package.json" ]; then
    SHIMS="$SHIMS:$ROOT/react-native/bin:$ROOT/react-native/tools"
fi
if [ -d "$ROOT/xcode/bin" ]; then
    SHIMS="$SHIMS:$ROOT/xcode/bin"
fi
NODE_BIN=
if [ -x "$ROOT/node/bin/node" ]; then
    NODE_BIN="$ROOT/node/bin:"
fi
export PATH="$SHIMS:$NODE_BIN$ROOT/bin:$LAYER/gems/bin:$LAYER/ruby/bin:$PATH"
exec "$LAYER/ruby/bin/ruby" "$LAYER/gems/bin/pod" "$@"
`

func writeWrapper(path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	if current, err := os.ReadFile(path); err == nil && string(current) == wrapper {
		return nil
	}
	if err := os.WriteFile(path, []byte(wrapper), 0755); err != nil {
		return err
	}
	return os.Chmod(path, 0755)
}

// RepairWrapper rewrites the self-relative pod wrapper when the layer or a
// stale wrapper is present.
func RepairWrapper(cfg config.Config) (bool, error) {
	if !config.IsExec(cfg.RubyBin()) && !config.IsExec(cfg.PodBin()) && !config.IsFile(cfg.PodLink()) {
		return false, nil
	}
	return true, writeWrapper(cfg.PodLink())
}
