package config

import (
	"os"
	"path/filepath"
	"strings"
)

// ShellRoot returns the JavaScript shell arm root.
func (c Config) ShellRoot() string {
	return c.Path("shells")
}

// ShellPrefix returns the private npm prefix for the shell CLIs.
func (c Config) ShellPrefix() string {
	return c.ShellRoot()
}

// ShellModules returns the private npm prefix's node_modules.
func (c Config) ShellModules() string {
	return filepath.Join(c.ShellPrefix(), "node_modules")
}

// ShellBinDir returns the private npm prefix's bin directory.
func (c Config) ShellBinDir() string {
	return filepath.Join(c.ShellModules(), ".bin")
}

// ShellCache returns the private npm cache.
func (c Config) ShellCache() string {
	return c.Path("cache", "npm")
}

// ShellManifest returns the pinned shell CLI package manifest.
func (c Config) ShellManifest() string {
	return filepath.Join(c.ShellPrefix(), "package.json")
}

// ShellLock returns the pinned shell CLI package-lock.
func (c Config) ShellLock() string {
	return filepath.Join(c.ShellPrefix(), "package-lock.json")
}

// ShellCLIVersion returns a pinned shell CLI version.
func (c Config) ShellCLIVersion(name string) string {
	switch name {
	case "capacitor":
		return c.Lock.Idev.Shells.CapacitorCLI
	case "cordova":
		return c.Lock.Idev.Shells.CordovaCLI
	}
	return ""
}

// ShellEnv returns the xcode arm environment with the private Node first and
// the private npm prefix available to the shell CLIs.
func (c Config) ShellEnv() []string {
	env := c.XcodeEnv()
	path := c.ShellBinDir() + string(os.PathListSeparator) +
		c.NodeBinDir() + string(os.PathListSeparator) + envValue(env, "PATH")
	return EnvApply(env, map[string]string{
		"PATH":                  path,
		"npm_config_prefix":     c.ShellPrefix(),
		"npm_config_cache":      c.ShellCache(),
		"npm_config_userconfig": filepath.Join(c.Path("config"), "npmrc"),
		"NODE_PATH":             c.ShellModules(),
	})
}

func envValue(env []string, key string) string {
	prefix := key + "="
	for index := len(env) - 1; index >= 0; index-- {
		if strings.HasPrefix(env[index], prefix) {
			return strings.TrimPrefix(env[index], prefix)
		}
	}
	return ""
}
