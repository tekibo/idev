package auth

import (
	"errors"
	"fmt"

	"github.com/tekibo/idev/internal/platform/authstate"
	"github.com/tekibo/idev/internal/platform/config"
	"github.com/tekibo/idev/internal/platform/execx"
	"github.com/tekibo/idev/internal/platform/redact"
	"github.com/tekibo/idev/internal/tools/xtool"
)

// ReadStatus runs xtool auth status and parses it.
func ReadStatus(cfg config.Config, runner execx.Runner) (AuthStatus, error) {
	client := xtool.NewWithRunner(cfg, runner)
	if !client.Available() {
		return AuthStatus{}, xtool.ErrMissing
	}
	output, err := client.Output([]string{"auth", "status"})
	if err != nil {
		return AuthStatus{}, err
	}
	return Parse(redact.RedactText(string(output))), nil
}

// AuthStatus reads xtool auth status and the migration metadata.
func (s *Service) AuthStatus() (AuthStatus, error) {
	layout := authstate.For(s.Config)
	if err := layout.RequireHome(); err != nil {
		return AuthStatus{}, err
	}
	if err := layout.RequireLinkedState(); err != nil {
		return AuthStatus{}, err
	}
	var status AuthStatus
	var err error
	status, err = ReadStatus(s.Config, s.Runner)
	if err != nil {
		return AuthStatus{}, err
	}
	manifest, ok := authstate.Inspect(layout)
	if !ok {
		if config.IsFile(authstate.StateTokenPath(layout)) {
			return AuthStatus{}, fmt.Errorf("%w: %s; run idev auth migrate", authstate.ErrNoManifest, layout.ManifestPath)
		}
		status.State = layout.XtoolState
		return status, nil
	}
	if err := authstate.CheckLayout(layout); err != nil {
		return AuthStatus{}, err
	}
	status.Migrated = true
	status.Mode = manifest.Mode
	status.State = layout.XtoolState
	status.Backup = authstate.BackupPath(layout, manifest)
	status.BackupExists = authstate.BackupExists(layout, manifest)
	status.Confirmed = authstate.Confirmed(manifest)
	return status, nil
}

func (s *Service) statusSnapshot() (authstate.Status, error) {
	status, err := ReadStatus(s.Config, s.Runner)
	if errors.Is(err, xtool.ErrMissing) {
		return authstate.Status{Available: false}, nil
	}
	if err != nil {
		return authstate.Status{}, err
	}
	return authstate.Status{
		Available: true,
		SignedIn:  status.SignedIn,
		Account:   status.Account,
		Team:      status.Team,
		Expiry:    status.Expiry,
		Parsed:    status.Parsed,
	}, nil
}

// AuthText returns the redacted raw status for the text command.
func (s *Service) AuthText() (string, error) {
	status, err := s.AuthStatus()
	if err != nil {
		return "", err
	}
	return status.Raw, nil
}
