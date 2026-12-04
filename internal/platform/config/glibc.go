package config

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// GlibcRoot returns the private glibc development sysroot.
func (c Config) GlibcRoot() string {
	return c.Path("lib", "glibc")
}

// GlibcMultiarch returns the Debian multiarch triplet for this host.
func (c Config) GlibcMultiarch() string {
	switch runtime.GOARCH {
	case "amd64":
		return "x86_64-linux-gnu"
	case "arm64":
		return "aarch64-linux-gnu"
	default:
		return runtime.GOARCH + "-linux-gnu"
	}
}

// GlibcGCCVersion returns the GCC component version shipped in the sysroot.
func (c Config) GlibcGCCVersion() string {
	if version := c.Lock.Idev.Glibc.GCCVersion; version != "" {
		return version
	}
	return "14"
}

// GlibcLibraryPath returns the linker search path for the private sysroot.
func (c Config) GlibcLibraryPath() string {
	multi := c.GlibcMultiarch()
	root := c.GlibcRoot()
	return strings.Join([]string{
		filepath.Join(root, "usr", "lib", multi),
		filepath.Join(root, "usr", "lib", "gcc", multi, c.GlibcGCCVersion()),
		filepath.Join(root, "usr", "lib"),
	}, string(os.PathListSeparator))
}

// GlibcIncludePath returns the header search path for the private sysroot.
func (c Config) GlibcIncludePath() string {
	multi := c.GlibcMultiarch()
	root := c.GlibcRoot()
	gccVersion := c.GlibcGCCVersion()
	return strings.Join([]string{
		filepath.Join(root, "usr", "include"),
		filepath.Join(root, "usr", "include", multi),
		filepath.Join(root, "usr", "include", "c++", gccVersion),
		filepath.Join(root, "usr", "include", multi, "c++", gccVersion),
		filepath.Join(root, "usr", "include", multi, "c++", gccVersion, "backward"),
	}, string(os.PathListSeparator))
}

// GlibcInstalled reports whether the private development sysroot is present.
func (c Config) GlibcInstalled() bool {
	_, err := os.Stat(filepath.Join(c.GlibcRoot(), "usr", "include", "stdio.h"))
	return err == nil
}
