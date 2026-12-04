package config

import (
	"encoding/hex"
	"fmt"
	"net/url"
	"strings"
)

func validateRuntime(lock RuntimeLock) error {
	if lock.Base == "" {
		return fmt.Errorf("lock: runtime base is empty")
	}
	for _, arch := range []string{"amd64", "arm64"} {
		spec, ok := lock.Arch[arch]
		if !ok {
			return fmt.Errorf("lock: runtime %s package set is missing", arch)
		}
		if err := validateRuntimeArch(arch, spec); err != nil {
			return err
		}
	}
	for _, name := range []string{"git", "openssl", "libimobiledevice", "usbmuxd", "helpers"} {
		component, ok := lock.Components[name]
		if !ok {
			return fmt.Errorf("lock: runtime component %s is missing", name)
		}
		if component.Version == "" || len(component.Bins) == 0 {
			return fmt.Errorf("lock: runtime component %s is incomplete", name)
		}
	}
	return nil
}

func validateRuntimeArch(arch string, spec RuntimeArch) error {
	if spec.Loader == "" || strings.HasPrefix(spec.Loader, "/") || strings.Contains(spec.Loader, "..") {
		return fmt.Errorf("lock: runtime %s loader is not a relative path", arch)
	}
	if len(spec.Packages) == 0 {
		return fmt.Errorf("lock: runtime %s has no packages", arch)
	}
	seen := map[string]bool{}
	for _, pkg := range spec.Packages {
		if pkg.Name == "" || pkg.Version == "" || seen[pkg.Name] {
			return fmt.Errorf("lock: runtime %s package %q is invalid", arch, pkg.Name)
		}
		seen[pkg.Name] = true
		if !validRuntimeURL(pkg.URL) || !validSHA256(pkg.SHA256) {
			return fmt.Errorf("lock: runtime %s package %s is not pinned by URL and SHA-256", arch, pkg.Name)
		}
	}
	return nil
}

func validRuntimeURL(value string) bool {
	parsed, err := url.Parse(value)
	return err == nil && (parsed.Scheme == "https" || parsed.Scheme == "http") && parsed.Host != ""
}

func validSHA256(value string) bool {
	data, err := hex.DecodeString(value)
	return err == nil && len(data) == 32
}
