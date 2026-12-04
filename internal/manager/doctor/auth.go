package doctor

import (
	"os"

	"github.com/tekibo/idev/internal/platform/authstate"
	"github.com/tekibo/idev/internal/platform/config"
	"github.com/tekibo/idev/internal/platform/system"
)

func authChecks(cfg config.Config) []Check {
	layout := authstate.For(cfg)
	checks := []Check{authHome(layout)}
	if err := layout.RequireHome(); err != nil {
		return checks
	}
	manifest, migrated := authstate.Inspect(layout)
	if !migrated {
		return append(checks, authUnmigrated(layout)...)
	}
	checks = append(checks,
		authTree("auth.xtool", layout.XtoolState, manifest.Xtool, "backup or restore the xtool state"),
		authTree("auth.pairing", layout.PymobileState, manifest.Pymobile, "backup or restore the pairing records"),
		authToken(layout, manifest),
		authLink("auth.xtool_link", layout.XtoolLink, layout.XtoolState, manifest.Xtool.SHA256 != ""),
		authLink("auth.pairing_link", layout.PymobileLink, layout.PymobileState, manifest.Pymobile.SHA256 != ""),
		authBackup(layout, manifest),
	)
	return append(checks, authStatus(cfg, manifest))
}

func authHome(layout authstate.Layout) Check {
	check := Check{ID: "auth.home", Class: "auth", Critical: true, FixableBy: system.FixUser}
	if err := layout.RequireHome(); err != nil {
		check.Status = system.StatusMissing
		check.Detail = err.Error()
		check.Hint = "mount the idev volume at " + layout.Home
		return check
	}
	check.Status = system.StatusOK
	check.Detail = layout.Home
	return check
}

func authUnmigrated(layout authstate.Layout) []Check {
	state := Check{
		ID: "auth.state", Class: "auth", Status: system.StatusOK,
		Detail: "no auth state to migrate", FixableBy: system.FixUser,
	}
	if err := layout.RequireLinkedState(); err != nil {
		state.Status = system.StatusMissing
		state.Detail = err.Error()
		state.Hint = "mount the idev volume at " + layout.Home
		state.Critical = true
	}
	checks := []Check{state}
	if _, err := os.Lstat(layout.XtoolLink); err == nil {
		checks = append(checks, Check{
			ID: "auth.xtool_link", Class: "auth", Status: system.StatusWarn,
			Detail: layout.XtoolLink + " is outside the private root",
			Hint:   "run idev auth migrate", FixableBy: system.FixIdev,
		})
	}
	if _, err := os.Lstat(layout.PymobileLink); err == nil {
		checks = append(checks, Check{
			ID: "auth.pairing_link", Class: "auth", Status: system.StatusWarn,
			Detail: layout.PymobileLink + " is outside the private root",
			Hint:   "run idev auth migrate", FixableBy: system.FixIdev,
		})
	}
	return checks
}
