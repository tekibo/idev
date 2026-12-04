package config

import (
	"path/filepath"
	"runtime"
)

// PythonRoot returns the private portable Python root.
func (c Config) PythonRoot() string {
	return c.Path("python")
}

// PythonBin returns the private Python interpreter.
func (c Config) PythonBin() string {
	return filepath.Join(c.PythonRoot(), "bin", "python3")
}

// PythonLink returns the manager python3 link.
func (c Config) PythonLink() string {
	return c.Path("bin", "python3")
}

// PythonAlias returns the manager python link.
func (c Config) PythonAlias() string {
	return c.Path("bin", "python")
}

// PythonCache returns the pinned Python archive cache directory.
func (c Config) PythonCache() string {
	return c.Path("cache", "downloads")
}

// PythonArchive returns the pinned archive for the host architecture.
func (c Config) PythonArchive(arch string) (ArchivePin, bool) {
	switch arch {
	case "amd64":
		return c.Lock.Idev.Python.AMD64, true
	case "arm64":
		return c.Lock.Idev.Python.ARM64, true
	}
	return ArchivePin{}, false
}

// PythonHostArchive returns the pinned archive for this host.
func (c Config) PythonHostArchive() (ArchivePin, bool) {
	return c.PythonArchive(runtime.GOARCH)
}
