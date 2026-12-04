package authstate

import (
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// Confirm verifies the state and removes the migration backup.
func Confirm(l Layout, status StatusFunc) (string, error) {
	if err := l.RequireHome(); err != nil {
		return "", err
	}
	manifest, err := LoadManifest(l.ManifestPath)
	if err != nil {
		return "", err
	}
	backup := backupPath(l, manifest)
	if backup == "" {
		return "", ErrNoBackup
	}
	if err := checkManifest(l, manifest); err != nil {
		return "", err
	}
	if err := verifyLinks(l, manifest); err != nil {
		return "", err
	}
	if manifest.Status.Available && status != nil {
		current, err := readStatus(status)
		if err != nil {
			return "", err
		}
		if !StatusEqual(manifest.Status, current) {
			return "", fmt.Errorf("%w: account status changed; run idev auth migrate --adopt", ErrConflict)
		}
	}
	if err := os.RemoveAll(backup); err != nil {
		return "", err
	}
	manifest.Backup = ""
	manifest.ConfirmedAt = time.Now().UTC().Format(time.RFC3339)
	if err := SaveManifest(l.ManifestPath, manifest); err != nil {
		return "", err
	}
	return backup, nil
}

// BackupPath returns the absolute backup path recorded in the manifest.
func BackupPath(l Layout, manifest Manifest) string {
	return backupPath(l, manifest)
}

// BackupExists reports whether a recorded backup is still present.
func BackupExists(l Layout, manifest Manifest) bool {
	path := backupPath(l, manifest)
	if path == "" {
		return false
	}
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

// StateTokenPath returns the authoritative token path.
func StateTokenPath(l Layout) string {
	return filepath.Join(l.XtoolState, "data", "XTLAuthToken")
}
