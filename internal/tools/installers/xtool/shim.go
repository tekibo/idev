package xtool

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/tekibo/idev/internal/platform/config"
)

// writeShim creates the private xtool wrapper. The wrapper locates the root
// from its own path and never embeds an absolute $IDEV_HOME, so a moved root
// keeps working without a rewrite.
func writeShim(cfg config.Config) (string, bool, error) {
	path := cfg.XtoolLink()
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return "", false, err
	}
	script, err := shimScript(cfg)
	if err != nil {
		return "", false, err
	}
	if current, err := os.ReadFile(path); err == nil && string(current) == script {
		return path, onPath(path), nil
	}
	_ = os.Remove(path)
	if err := os.WriteFile(path, []byte(script), 0755); err != nil {
		return "", false, err
	}
	return path, onPath(path), nil
}

// RepairShim rewrites an installed xtool wrapper. It reports whether xtool is
// installed.
func RepairShim(cfg config.Config) (bool, error) {
	if !config.IsExec(cfg.XtoolBin()) {
		return false, nil
	}
	_, _, err := writeShim(cfg)
	return true, err
}

func shimScript(cfg config.Config) (string, error) {
	swiftBin, err := relativeRoot(cfg, cfg.SwiftBin())
	if err != nil {
		return "", err
	}
	swiftLib, err := relativeRoot(cfg, cfg.SwiftLib())
	if err != nil {
		return "", err
	}
	xtoolRoot, err := relativeRoot(cfg, cfg.XtoolRoot())
	if err != nil {
		return "", err
	}
	xtoolBin, err := relativeRoot(cfg, cfg.XtoolBin())
	if err != nil {
		return "", err
	}
	return fmt.Sprintf(`#!/bin/sh
# idev xtool shim; paths resolve from this script so the root can move.
set -eu
self=$(readlink -f -- "$0" 2>/dev/null) || self=$0
bin=$(CDPATH= cd -- "$(dirname -- "$self")" && pwd -P) || exit 1
root=$(CDPATH= cd -- "$bin/.." && pwd -P) || exit 1
export IDEV_HOME="$root"
export IDEV_SWIFT_BIN="$root/%s"
export XDG_CONFIG_HOME="$root/.config"
export XDG_DATA_HOME="$root/.local/share"
export XDG_CACHE_HOME="$root/.cache"
export SDK_CACHE="$root/.cache/xtool"
export PATH="$IDEV_SWIFT_BIN:$root/bin:$PATH"
export LD_LIBRARY_PATH="$root/%s:$root/%s:$root/lib/compat:$root/lib${LD_LIBRARY_PATH:+:$LD_LIBRARY_PATH}"
exec "$root/%s" "$@"
`, swiftBin, xtoolRoot, swiftLib, xtoolBin), nil
}

func relativeRoot(cfg config.Config, path string) (string, error) {
	relative, err := filepath.Rel(cfg.Home, path)
	if err != nil {
		return "", err
	}
	if relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("xtool shim: %s is outside %s", path, cfg.Home)
	}
	return filepath.ToSlash(relative), nil
}

func onPath(link string) bool {
	directory := filepath.Dir(link)
	for _, entry := range filepath.SplitList(os.Getenv("PATH")) {
		if filepath.Clean(entry) == directory {
			return true
		}
	}
	return false
}
