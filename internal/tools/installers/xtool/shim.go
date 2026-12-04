package xtool

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/tekibo/idev/internal/platform/config"
)

// writeShim creates the private xtool wrapper. It never writes outside
// $IDEV_HOME.
func writeShim(cfg config.Config) (string, bool, error) {
	path := cfg.XtoolLink()
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return "", false, err
	}
	_ = os.Remove(path)
	swiftBin := cfg.SwiftBin()
	script := fmt.Sprintf(`#!/bin/sh
# idev xtool shim
export IDEV_HOME=%q
export IDEV_SWIFT_BIN=%q
export XDG_CONFIG_HOME=%q
export XDG_DATA_HOME=%q
export XDG_CACHE_HOME=%q
export SDK_CACHE=%q
export PATH=%q:"$PATH"
export LD_LIBRARY_PATH=%q"${LD_LIBRARY_PATH:+:$LD_LIBRARY_PATH}"
exec %q "$@"
`, cfg.Home, swiftBin, cfg.Path(".config"), cfg.Path(".local", "share"),
		cfg.Path(".cache"), cfg.Path(".cache", "xtool"),
		swiftBin+":"+cfg.Path("bin"),
		cfg.XtoolRoot()+":"+cfg.SwiftLib()+":"+cfg.Path("lib", "compat")+":"+cfg.Path("lib"),
		cfg.XtoolBin())
	if err := os.WriteFile(path, []byte(script), 0755); err != nil {
		return "", false, err
	}
	onPath := false
	for _, entry := range filepath.SplitList(os.Getenv("PATH")) {
		if filepath.Clean(entry) == filepath.Dir(path) {
			onPath = true
			break
		}
	}
	return path, onPath, nil
}
