package authstate

import (
	"fmt"
	"path/filepath"
	"time"
)

func migrateExisting(l Layout, manifest Manifest, opts Options) (Result, error) {
	if manifest.Pending {
		return Result{Already: true, Mode: manifest.Mode, NeedsMount: true, Commands: l.MountCommands()}, nil
	}
	if opts.Adopt {
		return adopt(l, manifest, opts)
	}
	if err := checkManifest(l, manifest); err != nil {
		return Result{}, err
	}
	if err := ensureLinks(l, manifest); err != nil {
		return Result{}, err
	}
	if opts.Status != nil && manifest.Status.Available {
		current, err := readStatus(opts.Status)
		if err != nil {
			return Result{}, err
		}
		if !StatusEqual(manifest.Status, current) {
			return Result{}, fmt.Errorf("%w: the account changed outside idev; run idev auth migrate --adopt", ErrConflict)
		}
	}
	return Result{Already: true, Mode: manifest.Mode, Backup: backupPath(l, manifest)}, nil
}

func presentItems(items []*item) []*item {
	out := make([]*item, 0, len(items))
	for _, entry := range items {
		if entry != nil {
			out = append(out, entry)
		}
	}
	return out
}

func readStatus(status StatusFunc) (Status, error) {
	if status == nil {
		return Status{}, nil
	}
	snapshot, err := status()
	if err != nil {
		return Status{}, err
	}
	return snapshot, nil
}

func buildManifest(l Layout, items []*item, backup string, status Status) Manifest {
	manifest := Manifest{
		Mode:       ModeSymlink,
		MigratedAt: time.Now().UTC().Format(time.RFC3339),
		Backup:     backup,
		Status:     status,
		Links:      []string{l.XtoolLink, l.PymobileLink, l.PymobileXDG},
	}
	for _, entry := range items {
		switch entry.name {
		case "xtool":
			manifest.Xtool = entry.tree
			manifest.Token = entry.token
		case "pymobiledevice3":
			manifest.Pymobile = entry.tree
		}
	}
	return manifest
}

func backupPath(l Layout, manifest Manifest) string {
	if manifest.Backup == "" {
		return ""
	}
	if filepath.IsAbs(manifest.Backup) {
		return manifest.Backup
	}
	return filepath.Join(l.StateRoot, manifest.Backup)
}
