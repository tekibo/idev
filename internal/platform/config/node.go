package config

import (
	"fmt"
	"path/filepath"
)

// NodeRoot returns the private Node runtime root.
func (c Config) NodeRoot() string {
	return c.Path("node")
}

// NodeBinDir returns the private Node bin directory.
func (c Config) NodeBinDir() string {
	return filepath.Join(c.NodeRoot(), "bin")
}

// NodeBin returns the private node executable.
func (c Config) NodeBin() string {
	return filepath.Join(c.NodeBinDir(), "node")
}

// NodeNpm returns the private npm executable.
func (c Config) NodeNpm() string {
	return filepath.Join(c.NodeBinDir(), "npm")
}

// NodeVersion returns the pinned Node version.
func (c Config) NodeVersion() string {
	return c.Lock.Idev.Node.Version
}

// RequireNode returns the private node executable or the expected path.
func (c Config) RequireNode() (string, error) {
	path := c.NodeBin()
	if !IsExec(path) {
		return "", fmt.Errorf("private Node not installed at %s; run idev setup --node", path)
	}
	return path, nil
}

// NodePathEntry returns the private Node bin directory when it is installed.
func (c Config) NodePathEntry() string {
	if IsExec(c.NodeBin()) {
		return c.NodeBinDir()
	}
	return ""
}
