package authstate

import (
	"errors"
	"fmt"
)

func Verify(l Layout, status StatusFunc) error {
	if err := l.RequireHome(); err != nil {
		return err
	}
	manifest, err := LoadManifest(l.ManifestPath)
	if errors.Is(err, ErrNoManifest) {
		if exists(l.XtoolState) || isRealFile(l.XtoolToken) {
			return fmt.Errorf("%w: %s; run idev auth migrate", ErrNoManifest, l.XtoolState)
		}
		return nil
	}
	if err != nil {
		return err
	}
	if err := checkManifest(l, manifest); err != nil {
		return err
	}
	if err := verifyLinks(l, manifest); err != nil {
		return err
	}
	if manifest.Status.Available && status != nil {
		current, err := readStatus(status)
		if err != nil {
			return err
		}
		if !StatusEqual(manifest.Status, current) {
			return fmt.Errorf("%w: account status changed; run idev auth migrate --adopt", ErrConflict)
		}
	}
	return nil
}

// Inspect reads the manifest without failing when no migration exists.
func Inspect(l Layout) (Manifest, bool) {
	manifest, err := LoadManifest(l.ManifestPath)
	if err != nil {
		return Manifest{}, false
	}
	return manifest, true
}

// Confirmed reports whether a backup is still waiting for confirmation.
