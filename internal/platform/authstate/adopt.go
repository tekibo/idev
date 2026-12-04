package authstate

import (
	"path/filepath"
	"time"
)

func adopt(l Layout, manifest Manifest, opts Options) (Result, error) {
	if err := l.RequireState(l.XtoolState); err != nil {
		return Result{}, err
	}
	tree, err := HashTree(l.XtoolState)
	if err != nil {
		return Result{}, err
	}
	manifest.Xtool = tree
	token := filepath.Join(l.XtoolState, "data", "XTLAuthToken")
	if isRealFile(token) {
		manifest.Token, err = HashFile(token)
		if err != nil {
			return Result{}, err
		}
	}
	if exists(l.PymobileState) {
		manifest.Pymobile, err = HashTree(l.PymobileState)
		if err != nil {
			return Result{}, err
		}
	}
	if err := ensureLinks(l, manifest); err != nil {
		return Result{}, err
	}
	if opts.Status != nil {
		status, err := readStatus(opts.Status)
		if err != nil {
			return Result{}, err
		}
		manifest.Status = status
	}
	manifest.MigratedAt = time.Now().UTC().Format(time.RFC3339)
	if err := SaveManifest(l.ManifestPath, manifest); err != nil {
		return Result{}, err
	}
	return Result{Already: true, Adopted: true, Mode: manifest.Mode, Backup: backupPath(l, manifest)}, nil
}

// Verify checks hashes, links, and the recorded account without mutating.
