package config

import "fmt"

// validateRust requires the toolchain, both Linux bootstraps, and the two
// iOS targets to be pinned.
func validateRust(pin RustPin) error {
	if pin.Version == "" || pin.RustupVersion == "" {
		return fmt.Errorf("lock: Rust toolchain or rustup version is empty")
	}
	for _, arch := range []string{"amd64", "arm64"} {
		archive := pin.AMD64
		if arch == "arm64" {
			archive = pin.ARM64
		}
		if archive.URL == "" || !validSHA256(archive.SHA256) {
			return fmt.Errorf("lock: rustup %s bootstrap is not pinned by URL and SHA-256", arch)
		}
	}
	for _, target := range []string{"aarch64-apple-ios", "aarch64-apple-ios-sim"} {
		if !containsString(pin.Targets, target) {
			return fmt.Errorf("lock: Rust iOS target %s is missing", target)
		}
	}
	return nil
}

func containsString(values []string, value string) bool {
	for _, candidate := range values {
		if candidate == value {
			return true
		}
	}
	return false
}
