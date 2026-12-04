package config

import (
	"os"
	"path/filepath"
	"strings"
)

// XcodeToolsRoot returns the Carthage/XcodeGen/Tuist component root.
func (c Config) XcodeToolsRoot() string {
	return c.Path("xcode-tools")
}

// XcodeToolsPayload returns the extracted xcode-tools payload.
func (c Config) XcodeToolsPayload() string {
	return filepath.Join(c.XcodeToolsRoot(), "payload")
}

// XcodeToolsBin returns the xcode-tools command directory.
func (c Config) XcodeToolsBin() string {
	return filepath.Join(c.XcodeToolsRoot(), "bin")
}

// XcodeToolsToolRoot returns one tool's install root.
func (c Config) XcodeToolsToolRoot(name string) string {
	return filepath.Join(c.XcodeToolsRoot(), name)
}

// XcodeToolsTmp returns the component's temporary directory.
func (c Config) XcodeToolsTmp() string {
	return c.Path("cache", "xcode-tools-tmp")
}

// XcodeToolPin returns the source pin for one xcode tool.
func (c Config) XcodeToolPin(name string) SourcePin {
	switch name {
	case "carthage":
		return c.Lock.Idev.XcodeTools.Carthage
	case "xcodegen":
		return c.Lock.Idev.XcodeTools.Xcodegen
	case "tuist":
		return c.Lock.Idev.XcodeTools.Tuist
	}
	return SourcePin{}
}

// XcodeToolsEnv returns the xcode-tools environment. It uses the private
// Python, Swift and git, and the xcode arm for xcodebuild/xcrun.
func (c Config) XcodeToolsEnv() []string {
	pathParts := []string{
		c.XcodeToolsBin(),
		filepath.Join(c.XcodeToolsPayload(), "carthage", "bin"),
		c.SwiftBin(),
		c.XcodeBin(),
		c.RuntimeBin(),
		c.Path("bin"),
		os.Getenv("PATH"),
	}
	overrides := map[string]string{
		"IDEV_HOME":                c.Home,
		"IDEV_XCODE_TOOLS_ROOT":    c.XcodeToolsRoot(),
		"IDEV_XCODE_TOOLS_PAYLOAD": c.XcodeToolsPayload(),
		"IDEV_SWIFT_BIN":           c.SwiftBin(),
		"IDEV_PYTHON":              c.PythonBin(),
		"XDG_CONFIG_HOME":          c.Path(".config"),
		"XDG_DATA_HOME":            c.Path(".local", "share"),
		"XDG_CACHE_HOME":           c.Path(".cache"),
		"XDG_STATE_HOME":           c.Path(".local", "state"),
		"TMPDIR":                   c.XcodeToolsTmp(),
		"PYTHONDONTWRITEBYTECODE":  "1",
		"PATH":                     strings.Join(pathParts, string(os.PathListSeparator)),
	}
	libs := c.SwiftLib() + string(os.PathListSeparator) + c.Path("lib", "compat") + string(os.PathListSeparator) + c.Path("lib")
	if existing := os.Getenv("LD_LIBRARY_PATH"); existing != "" {
		libs += string(os.PathListSeparator) + existing
	}
	overrides["LD_LIBRARY_PATH"] = libs
	return EnvWith(overrides)
}
