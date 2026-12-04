package release

import (
	"encoding/hex"
	"fmt"
)

func validateManifest(manifest Manifest) error {
	if manifest.Version == "" {
		return fmt.Errorf("release: manifest version is empty")
	}
	for name, component := range manifest.Components {
		if component.Version == "" || component.URL == "" {
			return fmt.Errorf("release: component %s is not pinned", name)
		}
		if !validSUM(component.SHA256) {
			return fmt.Errorf("release: component %s has no SHA-256", name)
		}
		if _, blocked := manifest.Blocked[name]; blocked {
			return fmt.Errorf("release: component %s is both published and blocked", name)
		}
	}
	for name, blocked := range manifest.Blocked {
		if blocked.Reason == "" {
			return fmt.Errorf("release: blocked component %s has no reason", name)
		}
	}
	if manifest.Runtime != nil {
		if err := validateRuntime(manifest.Runtime); err != nil {
			return err
		}
	}
	return nil
}

func validateRuntime(runtime *Runtime) error {
	if runtime.Base == "" {
		return fmt.Errorf("release: runtime base is empty")
	}
	if len(runtime.Arch) == 0 {
		return fmt.Errorf("release: runtime has no architecture pins")
	}
	for arch, spec := range runtime.Arch {
		if spec.Loader == "" || len(spec.Packages) == 0 {
			return fmt.Errorf("release: runtime %s is incomplete", arch)
		}
		for _, pkg := range spec.Packages {
			if pkg.Name == "" || pkg.Version == "" {
				return fmt.Errorf("release: runtime %s has an unnamed package", arch)
			}
			if pkg.URL == "" || !validSUM(pkg.SHA256) {
				return fmt.Errorf("release: runtime %s package %s is not pinned", arch, pkg.Name)
			}
		}
	}
	for name, component := range runtime.Components {
		if component.Version == "" || len(component.Bins) == 0 {
			return fmt.Errorf("release: runtime component %s is incomplete", name)
		}
	}
	return nil
}

func validSUM(value string) bool {
	data, err := hex.DecodeString(value)
	return err == nil && len(data) == 32
}
