package config

import (
	"path/filepath"
	"runtime"
)

// RuntimeRoot returns the private prebuilt runtime root.
func (c Config) RuntimeRoot() string {
	return c.Path("runtime")
}

// RuntimeRootFS returns the extracted package tree.
func (c Config) RuntimeRootFS() string {
	return filepath.Join(c.RuntimeRoot(), "rootfs")
}

// RuntimeBin returns the runtime wrapper bin directory.
func (c Config) RuntimeBin() string {
	return filepath.Join(c.RuntimeRoot(), "bin")
}

// RuntimeGitCore returns the git subcommand wrapper directory.
func (c Config) RuntimeGitCore() string {
	return filepath.Join(c.RuntimeRoot(), "git-core")
}

// RuntimeStatePath returns the runtime component report.
func (c Config) RuntimeStatePath() string {
	return filepath.Join(c.RuntimeRoot(), "runtime.json")
}

// RuntimeSocket returns the opt-in private usbmuxd socket.
func (c Config) RuntimeSocket() string {
	return c.Path("run", "usbmuxd.sock")
}

// RuntimePackageArch maps GOARCH to the lock's package-set name.
func (c Config) RuntimePackageArch() string {
	switch runtime.GOARCH {
	case "amd64", "arm64":
		return runtime.GOARCH
	default:
		return ""
	}
}

// RuntimeArchSpec returns the pinned package set for this host.
func (c Config) RuntimeArchSpec() (RuntimeArch, bool) {
	arch := c.RuntimePackageArch()
	if arch == "" {
		return RuntimeArch{}, false
	}
	spec, ok := c.Lock.Runtime.Arch[arch]
	return spec, ok
}

// RuntimeLoader returns the absolute musl loader path.
func (c Config) RuntimeLoader() string {
	spec, ok := c.RuntimeArchSpec()
	if !ok || spec.Loader == "" {
		return ""
	}
	return filepath.Join(c.RuntimeRootFS(), filepath.FromSlash(spec.Loader))
}

// RuntimeInstalled reports whether the runtime tree and report exist.
func (c Config) RuntimeInstalled() bool {
	return IsExec(c.RuntimeLoader()) && IsFile(c.RuntimeStatePath())
}

// RuntimeComponentBin returns one wrapper path when the component owns it.
func (c Config) RuntimeComponentBin(name string) string {
	component, ok := c.Lock.Runtime.Components[name]
	if !ok {
		return ""
	}
	for _, bin := range component.Bins {
		if bin == name {
			return filepath.Join(c.RuntimeBin(), name)
		}
	}
	return ""
}
