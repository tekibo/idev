package config

import (
	"os"
	"path/filepath"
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

// GemEnv returns the private gem environment.
func (c Config) GemEnv() []string {
	overrides := map[string]string{
		"GEM_HOME":       c.GemRoot(),
		"GEM_PATH":       c.GemRoot(),
		"GEM_SPEC_CACHE": filepath.Join(c.GemCache(), "specs"),
		"LANG":           "C.UTF-8",
		"LC_ALL":         "C.UTF-8",
		"PATH":           c.RubyBinDir() + string(os.PathListSeparator) + filepath.Join(c.GemRoot(), "bin") + string(os.PathListSeparator) + c.SwiftBin() + string(os.PathListSeparator) + c.Path("bin") + string(os.PathListSeparator) + os.Getenv("PATH"),
	}
	for key, value := range c.StateEnv() {
		overrides[key] = value
	}
	return EnvWith(overrides)
}

// RubyBinDir returns the portable Ruby bin directory.
func (c Config) RubyBinDir() string {
	return filepath.Join(c.RubyRoot(), "bin")
}
