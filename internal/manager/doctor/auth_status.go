package doctor

import (
	"errors"

	"github.com/tekibo/idev/internal/manager/auth"
	"github.com/tekibo/idev/internal/platform/authstate"
	"github.com/tekibo/idev/internal/platform/config"
	"github.com/tekibo/idev/internal/platform/execx"
	"github.com/tekibo/idev/internal/platform/system"
	"github.com/tekibo/idev/internal/tools/xtool"
)

func authStatus(cfg config.Config, manifest authstate.Manifest) Check {
	check := Check{ID: "auth.status", Class: "auth", FixableBy: system.FixUser}
	status, err := auth.ReadStatus(cfg, execx.Exec{})
	if errors.Is(err, xtool.ErrMissing) {
		check.Status = system.StatusWarn
		check.Detail = "xtool is not installed"
		check.Hint = "run idev setup --xtool"
		return check
	}
	if err != nil {
		check.Status = system.StatusMissing
		check.Detail = err.Error()
		return check
	}
	check.Status = system.StatusOK
	check.Detail = "signed in"
	if !status.SignedIn {
		check.Status = system.StatusWarn
		check.Detail = "signed out"
		check.Hint = "sign in through xtool only when needed"
	}
	if manifest.Status.Available {
		current := authstate.Status{Available: true, SignedIn: status.SignedIn, Account: status.Account, Team: status.Team, Expiry: status.Expiry}
		if !authstate.StatusEqual(manifest.Status, current) {
			check.Status = system.StatusMissing
			check.Detail = "account, team or expiry changed"
			check.Hint = "run idev auth status; run idev auth migrate --adopt after an intentional login"
		}
	}
	return check
}
