package uninstall

import "github.com/tekibo/idev/internal/platform/config"

// rustPaths returns the private rustup root and its manager wrappers.
func rustPaths(cfg config.Config) []string {
	return []string{
		cfg.RustRoot(),
		cfg.RustWrapper("rustup"),
		cfg.RustWrapper("cargo"),
		cfg.RustWrapper("rustc"),
	}
}
