package config

import "path/filepath"

// RustRoot returns the private Rust toolchain root.
func (c Config) RustRoot() string {
	return c.Path("rust")
}

// RustPayload returns the Rust arm scripts inside the arm root.
func (c Config) RustPayload() string {
	return filepath.Join(c.RustRoot(), "payload")
}

// RustupHome returns RUSTUP_HOME inside the private root.
func (c Config) RustupHome() string {
	return filepath.Join(c.RustRoot(), "rustup")
}

// CargoHome returns CARGO_HOME inside the private root.
func (c Config) CargoHome() string {
	return filepath.Join(c.RustRoot(), "cargo")
}

// RustupInit returns the downloaded rustup-init bootstrap.
func (c Config) RustupInit() string {
	return filepath.Join(c.RustRoot(), "rustup-init")
}

// RustupBin returns the private rustup proxy.
func (c Config) RustupBin() string {
	return filepath.Join(c.CargoBinDir(), "rustup")
}

// CargoBinDir returns the private cargo bin directory.
func (c Config) CargoBinDir() string {
	return filepath.Join(c.CargoHome(), "bin")
}

// CargoBin returns the private cargo proxy.
func (c Config) CargoBin() string {
	return filepath.Join(c.CargoBinDir(), "cargo")
}

// RustcBin returns the private rustc proxy.
func (c Config) RustcBin() string {
	return filepath.Join(c.CargoBinDir(), "rustc")
}

// RustWrapper returns one manager wrapper for the private toolchain.
func (c Config) RustWrapper(name string) string {
	return c.Path("bin", name)
}

// RustVersion returns the pinned Rust toolchain version.
func (c Config) RustVersion() string {
	return c.Lock.Idev.Rust.Version
}

// RustupVersion returns the pinned rustup version.
func (c Config) RustupVersion() string {
	return c.Lock.Idev.Rust.RustupVersion
}

// RustTargets returns the pinned iOS targets.
func (c Config) RustTargets() []string {
	return append([]string{}, c.Lock.Idev.Rust.Targets...)
}

// RustArchive returns the pinned rustup-init for the host architecture.
func (c Config) RustArchive(arch string) (ArchivePin, bool) {
	switch arch {
	case "amd64":
		return c.Lock.Idev.Rust.AMD64, true
	case "arm64":
		return c.Lock.Idev.Rust.ARM64, true
	}
	return ArchivePin{}, false
}

// RustDefaultSDKRoot returns the SDK path this arm expects when none is set.
func (c Config) RustDefaultSDKRoot() string {
	return c.Path(".config", "swiftpm", "swift-sdks", "darwin.artifactbundle")
}
