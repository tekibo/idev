// Package authstate keeps Apple auth state under the private root and exposes
// the paths xtool and pymobiledevice3 expect through a symlink or bind mount.
package authstate

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/tekibo/idev/internal/platform/config"
)

// Modes for the hardcoded path shim.
const (
	ModeSymlink = "symlink"
	ModeBind    = "bind"
)

// Errors report a missing or conflicting auth state.
var (
	ErrHomeMissing  = errors.New("private root is missing")
	ErrStateMissing = errors.New("auth state is missing")
	ErrLinkMissing  = errors.New("auth state is not linked")
	ErrConflict     = errors.New("auth state conflict")
	ErrNoManifest   = errors.New("auth state was never migrated")
	ErrNoBackup     = errors.New("no auth backup to confirm")
)

// Layout holds the private and hardcoded auth paths for one run.
type Layout struct {
	Home          string
	HomeSet       bool
	StateRoot     string
	XtoolState    string
	PymobileState string
	ManifestPath  string
	BackupRoot    string
	XtoolLink     string
	XtoolToken    string
	PymobileLink  string
	PymobileXDG   string
}

// For builds the layout for one config.
func For(cfg config.Config) Layout {
	userHome := config.UserHome()
	return Layout{
		Home:          cfg.Home,
		HomeSet:       cfg.HomeSet,
		StateRoot:     cfg.Path("state"),
		XtoolState:    cfg.Path("state", "xtool"),
		PymobileState: cfg.Path("state", "pymobiledevice3"),
		ManifestPath:  cfg.Path("state", "auth.json"),
		BackupRoot:    cfg.Path("state", "auth-backup"),
		XtoolLink:     filepath.Join(userHome, ".config", "xtool"),
		XtoolToken:    filepath.Join(userHome, ".config", "xtool", "data", "XTLAuthToken"),
		PymobileLink:  filepath.Join(userHome, ".pymobiledevice3"),
		PymobileXDG:   cfg.Path(".local", "share", "pymobiledevice3"),
	}
}

// RequireHome fails closed when the private root is not mounted.
func (l Layout) RequireHome() error {
	if l.Home == "" {
		return fmt.Errorf("%w: mount the idev volume at an absolute path", ErrHomeMissing)
	}
	info, err := os.Stat(l.Home)
	if err != nil || !info.IsDir() {
		return fmt.Errorf("%w: mount the idev volume at %s", ErrHomeMissing, l.Home)
	}
	return nil
}

// RequireState fails closed when a recorded state tree disappeared.
func (l Layout) RequireState(state string) error {
	info, err := os.Stat(state)
	if err != nil || !info.IsDir() {
		return fmt.Errorf("%w: %s; mount the idev volume at %s", ErrStateMissing, state, l.Home)
	}
	return nil
}

// RequireLink fails closed instead of letting a tool see an empty config.
func (l Layout) RequireLink(link, state string) error {
	ok, err := linked(link, state)
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("%w: %s -> %s; run idev auth migrate", ErrLinkMissing, link, state)
	}
	return nil
}

// MountCommands returns the host shim for a filesystem without symlinks.
func (l Layout) MountCommands() []string {
	commands := []string{}
	if exists(l.XtoolState) {
		commands = append(commands,
			"mkdir -p "+l.XtoolLink,
			"mount --bind "+l.XtoolState+" "+l.XtoolLink,
		)
	}
	if exists(l.PymobileState) {
		commands = append(commands,
			"mkdir -p "+l.PymobileLink,
			"mount --bind "+l.PymobileState+" "+l.PymobileLink,
		)
	}
	return commands
}
