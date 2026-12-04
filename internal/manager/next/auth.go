package next

import (
	"strings"

	"github.com/tekibo/idev/internal/manager/doctor"
)

func authStep(checks map[string]doctor.Check) Step {
	if check, ok := checks["auth.home"]; !ok || !check.OK() {
		detail := "the private root is missing"
		if ok {
			detail = check.Detail
		}
		return Step{ID: "auth", Label: "Auth state", Detail: detail, Command: "idev doctor"}
	}
	for _, id := range []string{"auth.state", "auth.xtool_link", "auth.pairing_link"} {
		check, ok := checks[id]
		if !ok {
			continue
		}
		if check.Hint == "run idev repair" {
			return Step{
				ID:      "auth",
				Label:   "Auth state",
				Detail:  "the private root moved; re-register the wrappers and auth links",
				Command: "idev repair",
			}
		}
		if check.Hint == "run idev auth migrate" {
			return Step{
				ID:      "auth",
				Label:   "Auth state",
				Detail:  "the xtool token or pairing records are outside the private root",
				Command: "idev auth migrate",
			}
		}
	}
	if check, ok := checks["auth.backup"]; ok && strings.Contains(check.Detail, "backup kept") {
		return Step{
			ID:      "auth",
			Label:   "Auth state",
			Detail:  check.Detail,
			Command: "idev auth confirm",
		}
	}
	return Step{ID: "auth", Label: "Auth state", Done: true}
}
