package uninstall

import (
	"path/filepath"

	"github.com/tekibo/idev/internal/platform/config"
)

// xcodePaths returns the imported Xcode.xip files; the arm has its own entry.
func xcodePaths(cfg config.Config) []string {
	matches, _ := filepath.Glob(filepath.Join(cfg.XcodeArmRoot(), "*.xip"))
	return matches
}

// xcodeArmPaths returns the generic Xcode arm, its SDK view and caches.
func xcodeArmPaths(cfg config.Config) []string {
	paths := []string{
		cfg.XcodePayload(), cfg.XcodeBin(), cfg.XcodeSDKView(), cfg.XcodeSDKViewStamp(),
		filepath.Join(cfg.XcodeArmRoot(), "current"), cfg.XcodeDerivedData(),
	}
	matches, _ := filepath.Glob(filepath.Join(cfg.XcodeArmRoot(), "sweetpad-*"))
	return append(paths, matches...)
}
