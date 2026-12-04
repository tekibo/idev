package doctor

import (
	"fmt"

	"github.com/tekibo/idev/internal/platform/authstate"
	"github.com/tekibo/idev/internal/platform/system"
)

func authTree(id, path string, want authstate.Tree, hint string) Check {
	check := Check{ID: id, Class: "auth", FixableBy: system.FixUser, Critical: true}
	if want.SHA256 == "" {
		check.Status = system.StatusOK
		check.Detail = "not present"
		return check
	}
	if err := authstate.VerifyTree(path, want); err != nil {
		check.Status = system.StatusMissing
		check.Detail = err.Error()
		check.Hint = hint
		return check
	}
	check.Status = system.StatusOK
	check.Detail = fmt.Sprintf("%s (%d files)", path, want.Files)
	return check
}

func authToken(layout authstate.Layout, manifest authstate.Manifest) Check {
	check := Check{ID: "auth.token", Class: "auth", FixableBy: system.FixUser, Critical: true}
	if manifest.Token.SHA256 == "" {
		check.Status = system.StatusOK
		check.Detail = "no token recorded"
		return check
	}
	token := authstate.StateTokenPath(layout)
	got, err := authstate.HashFile(token)
	if err != nil || !authstate.SameTree(got, manifest.Token) {
		check.Status = system.StatusMissing
		check.Detail = "token hash changed or token is missing at " + token
		check.Hint = "verify with idev auth status; run idev auth migrate --adopt after an intentional login"
		return check
	}
	check.Status = system.StatusOK
	check.Detail = token
	return check
}

func authLink(id, link, state string, expected bool) Check {
	check := Check{ID: id, Class: "auth", FixableBy: system.FixIdev, Critical: true}
	if !expected {
		check.Status = system.StatusOK
		check.Detail = "not present"
		return check
	}
	ok, err := authstate.LinkOK(link, state)
	if err != nil || !ok {
		check.Status = system.StatusMissing
		check.Detail = link + " does not resolve to " + state
		check.Hint = "run idev auth migrate"
		return check
	}
	check.Status = system.StatusOK
	check.Detail = link + " -> " + state
	return check
}

func authBackup(layout authstate.Layout, manifest authstate.Manifest) Check {
	check := Check{ID: "auth.backup", Class: "auth", FixableBy: system.FixUser}
	if manifest.Backup == "" {
		check.Status = system.StatusOK
		check.Detail = "backup confirmed"
		return check
	}
	path := authstate.BackupPath(layout, manifest)
	if authstate.BackupExists(layout, manifest) {
		check.Status = system.StatusOK
		check.Detail = "backup kept at " + path
		check.Hint = "run idev auth confirm when satisfied"
		return check
	}
	check.Status = system.StatusWarn
	check.Detail = "backup path is recorded but missing: " + path
	return check
}
