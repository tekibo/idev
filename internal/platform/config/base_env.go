package config

import (
	"os"
	"strings"
)

// BaseEnv returns the manager environment without a Darwin SDK.
func (c Config) BaseEnv() []string {
	return EnvWith(c.baseOverrides())
}

func (c Config) baseOverrides() map[string]string {
	pathParts := []string{c.RuntimeBin()}
	if c.MultiPlatformActive() {
		pathParts = append(pathParts, c.MultiPlatformXtoolRoot())
	}
	if node := c.NodePathEntry(); node != "" {
		pathParts = append(pathParts, node)
	}
	pathParts = append(pathParts, c.SwiftBin(), c.Path("bin"), os.Getenv("PATH"))
	overrides := map[string]string{
		"IDEV_HOME":      c.Home,
		"IDEV_SWIFT_BIN": c.SwiftBin(),
		"IDEV_NODE":      c.NodeBin(),
		"PATH":           strings.Join(pathParts, string(os.PathListSeparator)),
	}
	for key, value := range c.StateEnv() {
		overrides[key] = value
	}
	libs := c.SwiftLib() + string(os.PathListSeparator) + c.Path("lib", "compat") + string(os.PathListSeparator) + c.Path("lib")
	if c.MultiPlatformActive() {
		libs = c.MultiPlatformXtoolRoot() + string(os.PathListSeparator) + libs
	}
	if existing := os.Getenv("LD_LIBRARY_PATH"); existing != "" {
		libs += string(os.PathListSeparator) + existing
	}
	overrides["LD_LIBRARY_PATH"] = libs
	if c.GlibcInstalled() {
		libraryPath := c.GlibcLibraryPath()
		if existing := os.Getenv("LIBRARY_PATH"); existing != "" {
			libraryPath += string(os.PathListSeparator) + existing
		}
		overrides["LIBRARY_PATH"] = libraryPath
	}
	if socket := c.UsbmuxdSocketAddress(); socket != "" {
		overrides["USBMUXD_SOCKET_ADDRESS"] = socket
	}
	return overrides
}
