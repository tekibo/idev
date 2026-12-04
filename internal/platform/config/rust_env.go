package config

import (
	"os"
	"path/filepath"
)

// RustEnv returns the private Rust environment.
func (c Config) RustEnv() []string {
	return c.RustEnvWith(nil)
}

// RustEnvWith returns the private Rust environment with extra overrides.
func (c Config) RustEnvWith(extra map[string]string) []string {
	overrides := c.baseOverrides()
	path := c.CargoBinDir()
	if existing := overrides["PATH"]; existing != "" {
		path += string(os.PathListSeparator) + existing
	}
	overrides["PATH"] = path
	overrides["RUSTUP_HOME"] = c.RustupHome()
	overrides["CARGO_HOME"] = c.CargoHome()
	if sdk := c.SDKPath(); sdk != "" {
		overrides["DEVELOPER_DIR"] = sdk
		overrides["DARWIN_SDK_BUNDLE"] = c.SDKRoot()
	}
	for key, value := range extra {
		overrides[key] = value
	}
	return EnvWith(overrides)
}

// RustPathEntry returns the cargo bin directory when the toolchain is installed.
func (c Config) RustPathEntry() string {
	if IsExec(c.RustcBin()) {
		return c.CargoBinDir()
	}
	return ""
}

// RustTargetsInstalled reports both pinned standard libraries on disk. In
// host-first mode the provider decision already proved the host targets.
func (c Config) RustTargetsInstalled() bool {
	if c.HostProvider("rust") {
		return true
	}
	for _, target := range c.RustTargets() {
		matches, _ := filepath.Glob(filepath.Join(c.RustupHome(), "toolchains", "*", "lib", "rustlib", target, "lib"))
		if len(matches) == 0 {
			return false
		}
	}
	return true
}
