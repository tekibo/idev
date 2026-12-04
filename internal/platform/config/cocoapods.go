package config

import (
	"os"
	"path/filepath"
	"strings"
)

// CocoaPodsRoot returns the private CocoaPods layer root.
func (c Config) CocoaPodsRoot() string {
	return c.Path("cocoapods")
}

// RubyRoot returns the portable Ruby prefix.
func (c Config) RubyRoot() string {
	return filepath.Join(c.CocoaPodsRoot(), "ruby")
}

// RubyBin returns the private Ruby executable.
func (c Config) RubyBin() string {
	return filepath.Join(c.RubyRoot(), "bin", "ruby")
}

// GemRoot returns the private CocoaPods gem tree.
func (c Config) GemRoot() string {
	return filepath.Join(c.CocoaPodsRoot(), "gems")
}

// PodBin returns the gem binstub for pod.
func (c Config) PodBin() string {
	return filepath.Join(c.GemRoot(), "bin", "pod")
}

// PodLink returns the manager pod wrapper.
func (c Config) PodLink() string {
	return c.Path("bin", "pod")
}

// CocoaPodsHooks returns the private Linux hooks.
func (c Config) CocoaPodsHooks() string {
	return filepath.Join(c.CocoaPodsRoot(), "hooks")
}

// CocoaPodsShims returns the private CocoaPods shims.
func (c Config) CocoaPodsShims() string {
	return filepath.Join(c.CocoaPodsRoot(), "shims")
}

// GemCache returns the private gem and CocoaPods cache.
func (c Config) GemCache() string {
	return c.Path("cache", "cocoapods")
}

// GemEnv returns the private gem environment. Node is first when installed,
// followed by the gem binstubs, portable Ruby, the private Swift compiler and
// the private bin directory (the bundled make and helpers).
func (c Config) GemEnv() []string {
	pathParts := []string{}
	if node := c.NodePathEntry(); node != "" {
		pathParts = append(pathParts, node)
	}
	pathParts = append(pathParts,
		filepath.Join(c.GemRoot(), "bin"),
		c.RubyBinDir(),
		c.SwiftBin(),
		c.Path("bin"),
		os.Getenv("PATH"),
	)
	overrides := map[string]string{
		"GEM_HOME":       c.GemRoot(),
		"GEM_PATH":       c.GemRoot(),
		"GEM_SPEC_CACHE": filepath.Join(c.GemCache(), "specs"),
		"IDEV_NODE":      c.NodeBin(),
		"LANG":           "C.UTF-8",
		"LC_ALL":         "C.UTF-8",
		"PATH":           strings.Join(pathParts, string(os.PathListSeparator)),
	}
	for key, value := range c.StateEnv() {
		overrides[key] = value
	}
	libs := c.SwiftLib() + string(os.PathListSeparator) + c.Path("lib", "compat") + string(os.PathListSeparator) + c.Path("lib")
	if existing := os.Getenv("LD_LIBRARY_PATH"); existing != "" {
		libs += string(os.PathListSeparator) + existing
	}
	overrides["LD_LIBRARY_PATH"] = libs
	if c.GlibcInstalled() {
		overrides["LIBRARY_PATH"] = c.GlibcLibraryPath()
		overrides["CPATH"] = c.GlibcIncludePath()
	}
	return EnvWith(overrides)
}

// RubyBinDir returns the portable Ruby bin directory.
func (c Config) RubyBinDir() string {
	return filepath.Join(c.RubyRoot(), "bin")
}
