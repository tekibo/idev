package authstate

import (
	"errors"
	"fmt"
)

// migrateBind prepares the private copy and prints the privileged host shim.
// idev never mounts and never runs sudo; the mount is a host-admin step.
func migrateBind(l Layout, opts Options) (Result, error) {
	manifest, err := LoadManifest(l.ManifestPath)
	if err == nil {
		return bindExisting(l, manifest)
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
	manifest = buildManifest(l, items, backup, before)
	manifest.Mode = ModeBind
	manifest.Pending = true
	if err := SaveManifest(l.ManifestPath, manifest); err != nil {
		return Result{}, err
	}
	return Result{
		Migrated:   true,
		Mode:       ModeBind,
		Backup:     backupPath(l, manifest),
		NeedsMount: true,
		Commands:   l.MountCommands(),
		Status:     before,
	}, nil
}

func bindExisting(l Layout, manifest Manifest) (Result, error) {
	if manifest.Mode != ModeBind {
		return Result{}, fmt.Errorf("%w: symlink state already exists", ErrConflict)
	}
	mounted := samePath(l.XtoolLink, l.XtoolState)
	if !mounted {
		return Result{Already: true, Mode: ModeBind, NeedsMount: true, Commands: l.MountCommands()}, nil
	}
	if manifest.Pending {
		manifest.Pending = false
		if err := SaveManifest(l.ManifestPath, manifest); err != nil {
			return Result{}, err
		}
	}
	return Result{Already: true, Mode: ModeBind, Backup: backupPath(l, manifest)}, nil
}

// MountCommandText returns the host commands as printable lines.
func MountCommandText(l Layout) string {
	out := ""
	for index, command := range l.MountCommands() {
		if index > 0 {
			out += "\n"
		}
		out += command
	}
	return out
}
