package uninstall

import (
	"github.com/tekibo/idev/internal/platform/authstate"
	"github.com/tekibo/idev/internal/platform/config"
)

// authPaths returns the auth state, its hardcoded-path shims, and the backup.
func authPaths(cfg config.Config) []string {
	layout := authstate.For(cfg)
	return []string{
		layout.XtoolState,
		layout.PymobileState,
		layout.ManifestPath,
		layout.BackupRoot,
		layout.XtoolLink,
		layout.PymobileLink,
		layout.PymobileXDG,
	}
}
