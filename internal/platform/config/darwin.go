package config

import "path/filepath"

// SDKRegistration returns the SwiftPM Darwin SDK registration path.
func (c Config) SDKRegistration() string {
	return c.Path(".config", "swiftpm", "swift-sdks", "darwin.artifactbundle")
}

// SDKCacheRoot returns the xtool SDK cache.
func (c Config) SDKCacheRoot() string {
	return c.Path(".cache", "xtool")
}

// DarwinSDKReady reports a registered Darwin SDK bundle.
func (c Config) DarwinSDKReady() bool {
	root := c.SDKRoot()
	return root != "" && IsFile(filepath.Join(root, "info.json"))
}
