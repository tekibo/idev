package config

import (
	"os"
	"path/filepath"
	"strings"
)

// XcodeArmRoot returns the generic Xcode arm root.
func (c Config) XcodeArmRoot() string {
	return c.Path("xcode")
}

// XcodeBin returns the arm command directory (never on the global PATH).
func (c Config) XcodeBin() string {
	return filepath.Join(c.XcodeArmRoot(), "bin")
}

// XcodePayload returns the installed arm payload.
func (c Config) XcodePayload() string {
	return filepath.Join(c.XcodeArmRoot(), "arm")
}

// XcodeSDKView returns the arm's own Darwin SDK view.
func (c Config) XcodeSDKView() string {
	return filepath.Join(c.XcodeArmRoot(), "sdk-view")
}

// XcodeSDKViewStamp returns the view provenance stamp.
func (c Config) XcodeSDKViewStamp() string {
	return filepath.Join(c.XcodeArmRoot(), "sdk-view.json")
}

// XcodeSweetpadRoot returns the pinned sweetpad extraction root.
func (c Config) XcodeSweetpadRoot() string {
	return filepath.Join(c.XcodeArmRoot(), "sweetpad-"+c.Lock.Idev.Sweetpad.Version)
}

// XcodeSweetpad returns the current sweetpad executable.
func (c Config) XcodeSweetpad() string {
	return filepath.Join(c.XcodeArmRoot(), "current", "sweetpad")
}

// XcodeBuildBin returns the arm xcodebuild command.
func (c Config) XcodeBuildBin() string {
	return filepath.Join(c.XcodeBin(), "xcodebuild")
}

// XcodeXcbuildBin returns the arm xcbuild command.
func (c Config) XcodeXcbuildBin() string {
	return filepath.Join(c.XcodeBin(), "xcbuild")
}

// XcodeTmp returns the arm's temporary directory.
func (c Config) XcodeTmp() string {
	return c.Path("cache", "xcode-tmp")
}

// XcodeDerivedData returns the default derived data root.
func (c Config) XcodeDerivedData() string {
	return filepath.Join(c.XcodeArmRoot(), "derived-data")
}

// XcodeSweetpadArchive returns the pinned sweetpad archive for the host.
func (c Config) XcodeSweetpadArchive(arch string) (ArchivePin, bool) {
	switch arch {
	case "amd64":
		return c.Lock.Idev.Sweetpad.AMD64, true
	case "arm64":
		return c.Lock.Idev.Sweetpad.ARM64, true
	}
	return ArchivePin{}, false
}

// XcodeEnv returns the arm environment. It never inherits the shared SDK.
func (c Config) XcodeEnv() []string {
	pathParts := []string{
		c.XcodeBin(),
		filepath.Join(c.XcodePayload(), "swiftbuild", "bin"),
		c.SwiftBin(),
		c.Path("bin"),
	}
	for _, dir := range []string{c.CocoaPodsShims(), c.Path("flutter", "shims")} {
		if info, err := os.Stat(dir); err == nil && info.IsDir() {
			pathParts = append(pathParts, dir)
		}
	}
	pathParts = append(pathParts, os.Getenv("PATH"))
	overrides := map[string]string{
		"IDEV_HOME":               c.Home,
		"OAD_SWIFTBUILD_DIR":      c.XcodeArmRoot(),
		"SWEETPAD_DARWIN_SDK":     c.XcodeSDKView(),
		"DARWIN_SDK_BUNDLE":       c.XcodeSDKView(),
		"IDEV_XCODE_DERIVED_DATA": c.XcodeDerivedData(),
		"XDG_CONFIG_HOME":         c.Path(".config"),
		"XDG_DATA_HOME":           c.Path(".local", "share"),
		"XDG_CACHE_HOME":          c.Path(".cache"),
		"XDG_STATE_HOME":          c.Path(".local", "state"),
		"TMPDIR":                  c.XcodeTmp(),
		"PYTHONDONTWRITEBYTECODE": "1",
		"PATH":                    strings.Join(pathParts, string(os.PathListSeparator)),
	}
	libs := c.SwiftLib() + string(os.PathListSeparator) + c.Path("lib", "compat") + string(os.PathListSeparator) + c.Path("lib")
	if existing := os.Getenv("LD_LIBRARY_PATH"); existing != "" {
		libs += string(os.PathListSeparator) + existing
	}
	overrides["LD_LIBRARY_PATH"] = libs
	return EnvWith(overrides)
}
