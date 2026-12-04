package config

import (
	"os"
	"path/filepath"
	"strings"
)

// NativescriptRoot returns the NativeScript arm root.
func (c Config) NativescriptRoot() string {
	return c.Path("shells", "nativescript")
}

// NativescriptScript returns one payload script.
func (c Config) NativescriptScript(name string) string {
	return filepath.Join(c.NativescriptRoot(), name)
}

// NativescriptGenerator returns the built metadata generator bin directory.
func (c Config) NativescriptGenerator() string {
	return filepath.Join(c.NativescriptRoot(), "metadata-generator-"+c.Lock.Idev.Nativescript.Commit[:min(12, len(c.Lock.Idev.Nativescript.Commit))], "bin")
}

// NativescriptDerivedData returns the arm's build output root.
func (c Config) NativescriptDerivedData() string {
	return filepath.Join(c.NativescriptRoot(), "derived-data")
}

// NativescriptPayloadVersion returns the pinned upstream commit for the payload.
func (c Config) NativescriptPayloadVersion() string {
	return c.Lock.AppleDev.Commit
}

// NativescriptEnv returns the arm environment: private Node, Python, Swift,
// the xcode arm commands and the CocoaPods gem tree.
func (c Config) NativescriptEnv() []string {
	pathParts := []string{}
	if node := c.NodePathEntry(); node != "" {
		pathParts = append(pathParts, node)
	}
	for _, dir := range []string{
		c.Path("xcode", "bin"),
		c.NativescriptRoot(),
		c.CocoaPodsShims(),
		c.Path("cocoapods", "gems", "bin"),
		c.RubyBinDir(),
		c.Path("flutter", "shims"),
		c.PythonBinDir(),
		c.RuntimeBin(),
		c.Path("bin"),
	} {
		if info, err := os.Stat(dir); err == nil && info.IsDir() {
			pathParts = append(pathParts, dir)
		}
	}
	pathParts = append(pathParts, c.SwiftBin(), os.Getenv("PATH"))
	overrides := map[string]string{
		"IDEV_HOME":                c.Home,
		"IDEV_NODE":                c.NodeBin(),
		"IDEV_PYTHON":              c.PythonBin(),
		"IDEV_NATIVESCRIPT_DIR":    c.NativescriptRoot(),
		"IDEV_NATIVESCRIPT_COMMIT": c.Lock.Idev.Nativescript.Commit,
		"NS_TELEMETRY_DISABLED":    "1",
		"PATH":                     strings.Join(pathParts, string(os.PathListSeparator)),
	}
	if sdk := c.SDKPath(); sdk != "" {
		overrides["DEVELOPER_DIR"] = sdk
		overrides["DARWIN_SDK_BUNDLE"] = c.SDKRoot()
	}
	if sw, _ := c.swiftPaths(); sw != "" {
		overrides["IDEV_SWIFT_BIN"] = sw
	}
	if info, err := os.Stat(c.GemRoot()); err == nil && info.IsDir() {
		overrides["GEM_HOME"] = c.GemRoot()
		overrides["GEM_PATH"] = c.GemRoot()
	}
	for key, value := range c.StateEnv() {
		overrides[key] = value
	}
	return EnvWith(overrides)
}
