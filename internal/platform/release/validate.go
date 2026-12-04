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
	return nil
}

func validSUM(value string) bool {
	data, err := hex.DecodeString(value)
	return err == nil && len(data) == 32
}
