package authstate

import (
	"errors"
	"fmt"
	"path/filepath"
)

func Migrate(l Layout, opts Options) (Result, error) {
	if err := l.RequireHome(); err != nil {
		return Result{}, err
	}
	if err := l.RequireLinkedState(); err != nil {
		return Result{}, err
	}
	if opts.Mode == "" {
		opts.Mode = ModeSymlink
	}
	if opts.Mode == ModeBind {
		return migrateBind(l, opts)
	}
	manifest, err := LoadManifest(l.ManifestPath)
	if err == nil {
		return migrateExisting(l, manifest, opts)
	}
	if !errors.Is(err, ErrNoManifest) {
		return Result{}, err
	}
	items, err := discover(l)
	if err != nil {
		return Result{}, err
	}
	items = presentItems(items)
	if len(items) == 0 {
		return Result{}, nil
	}
	before, err := readStatus(opts.Status)
	if err != nil {
		return Result{}, err
	}
	if err := prepareItems(l, items); err != nil {
		rollback(l, items, "")
		return Result{}, err
	}
	backup, err := backupItems(l, items)
	if err != nil {
		rollback(l, items, "")
		return Result{}, err
	}
	if err := swapItems(l, items); err != nil {
		rollback(l, items, backup)
		return Result{}, err
	}
	if err := verifyItems(l, items); err != nil {
		rollback(l, items, backup)
		return Result{}, err
	}
	after, err := readStatus(opts.Status)
	if err != nil || !StatusEqual(before, after) {
		rollback(l, items, backup)
		if err != nil {
			return Result{}, err
		}
		return Result{}, fmt.Errorf("%w: account status changed during the migration", ErrConflict)
	}
	if err := refreshItems(items); err != nil {
		rollback(l, items, backup)
		return Result{}, err
	}
	manifest = buildManifest(l, items, backup, after)
	if err := SaveManifest(l.ManifestPath, manifest); err != nil {
		rollback(l, items, backup)
		return Result{}, err
	}
	result := Result{Migrated: true, Mode: ModeSymlink, Status: after}
	if backup != "" {
		result.Backup = filepath.Join(l.StateRoot, backup)
	}
	return result, nil
}

// Ensure repairs links and migrates an unmigrated state.
func Ensure(l Layout, status StatusFunc) (Result, error) {
	if err := l.RequireHome(); err != nil {
		return Result{}, err
	}
	if err := l.RequireLinkedState(); err != nil {
		return Result{}, err
	}
	manifest, err := LoadManifest(l.ManifestPath)
	if errors.Is(err, ErrNoManifest) {
		return Migrate(l, Options{Mode: ModeSymlink, Status: status})
	}
	if err != nil {
		return Result{}, err
	}
	if manifest.Pending {
		return Result{Already: true, Mode: manifest.Mode, NeedsMount: true, Commands: l.MountCommands()}, nil
	}
	if err := checkManifest(l, manifest); err != nil {
		return Result{}, err
	}
	if err := ensureLinks(l, manifest); err != nil {
		return Result{}, err
	}
	return Result{Already: true, Mode: manifest.Mode, Backup: backupPath(l, manifest)}, nil
}
