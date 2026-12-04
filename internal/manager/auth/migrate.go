package auth

import (
	"os"

	"github.com/tekibo/idev/internal/platform/authstate"
)

// Migrate copes the auth state into the private root and swaps the hardcoded
// paths. The token contents are copied byte-for-byte and never rewritten.
func (s *Service) Migrate(mode string, adopt bool) (authstate.Result, error) {
	layout := authstate.For(s.Config)
	return authstate.Migrate(layout, authstate.Options{
		Mode:   mode,
		Adopt:  adopt,
		Status: s.statusSnapshot,
	})
}

// Preflight is the setup, update and repair auth gate. It migrates a legacy
// state, repairs a stale symlink after a move, and fails closed when absent.
func (s *Service) Preflight(create bool) (authstate.Result, error) {
	layout := authstate.For(s.Config)
	if create {
		if err := ensureRoot(layout); err != nil {
			return authstate.Result{}, err
		}
	}
	return authstate.Ensure(layout, s.statusSnapshot)
}

func ensureRoot(layout authstate.Layout) error {
	if _, err := os.Stat(layout.Home); err == nil {
		return nil
	}
	if layout.HomeSet {
		return layout.RequireHome()
	}
	return os.MkdirAll(layout.Home, 0755)
}

// Verify is the post-setup, post-update auth gate.
func (s *Service) Verify() error {
	layout := authstate.For(s.Config)
	return authstate.Verify(layout, s.statusSnapshot)
}

// Confirm removes the migration backup after the user accepts the state.
func (s *Service) Confirm() (string, error) {
	layout := authstate.For(s.Config)
	return authstate.Confirm(layout, s.statusSnapshot)
}

// Layout exposes the resolved auth paths for diagnostics.
func (s *Service) Layout() authstate.Layout {
	return authstate.For(s.Config)
}
