// Package rust installs the private rustup toolchain for the Rust iOS arm.
package rust

import (
	"fmt"
	"runtime"

	"github.com/tekibo/idev/internal/platform/config"
)

// Spec pins one private rustup bootstrap and toolchain.
type Spec struct {
	Version       string
	RustupVersion string
	Arch          string
	URL           string
	SHA256        string
	Targets       []string
	Root          string
	Cache         string
	Init          string
	RustupHome    string
	CargoHome     string
	Rustup        string
	Cargo         string
	Rustc         string
}

// ForArch returns the pinned rustup bootstrap for one architecture.
func ForArch(cfg config.Config, arch string) (Spec, error) {
	pin := cfg.Lock.Idev.Rust
	if pin.Version == "" || pin.RustupVersion == "" {
		return Spec{}, ErrPinMissing
	}
	archive, ok := cfg.RustArchive(arch)
	if !ok {
		return Spec{}, fmt.Errorf("%w: %s", ErrArch, arch)
	}
	if archive.URL == "" || archive.SHA256 == "" {
		return Spec{}, ErrPinMissing
	}
	if len(pin.Targets) == 0 {
		return Spec{}, ErrPinMissing
	}
	return Spec{
		Version:       pin.Version,
		RustupVersion: pin.RustupVersion,
		Arch:          arch,
		URL:           archive.URL,
		SHA256:        archive.SHA256,
		Targets:       append([]string{}, pin.Targets...),
		Root:          cfg.RustRoot(),
		Cache:         cfg.Path("cache", "downloads"),
		Init:          cfg.RustupInit(),
		RustupHome:    cfg.RustupHome(),
		CargoHome:     cfg.CargoHome(),
		Rustup:        cfg.RustupBin(),
		Cargo:         cfg.CargoBin(),
		Rustc:         cfg.RustcBin(),
	}, nil
}

// HostTriple returns the Linux Rust triple for the running architecture.
func HostTriple() string {
	if runtime.GOARCH == "arm64" {
		return "aarch64-unknown-linux-gnu"
	}
	return "x86_64-unknown-linux-gnu"
}
