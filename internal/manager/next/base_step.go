package next

import (
	"strings"

	"github.com/tekibo/idev/internal/manager/doctor"
	"github.com/tekibo/idev/internal/platform/config"
)

func baseStep(cfg config.Config, checks map[string]doctor.Check) Step {
	ids := []string{
		"private.runtime", "private.git", "private.openssl",
		"private.libimobiledevice", "private.usbmuxd", "private.helpers",
		"private.swift", "private.node", "private.xtool", "private.python",
		"private.pymobiledevice3", "private.rcodesign", "private.ipsw",
	}
	missing := []string{}
	for _, id := range ids {
		if check, ok := checks[id]; !ok || !check.OK() {
			missing = append(missing, strings.TrimPrefix(id, "private."))
		}
	}
	if !config.IsFile(cfg.Path("apple-tools", "ship.sh")) {
		missing = append(missing, "apple-tools")
	}
	if len(missing) == 0 {
		return Step{ID: "base", Label: "Private toolchain", Done: true}
	}
	command := "idev setup --base"
	if check, ok := checks["private.runtime"]; !ok || !check.OK() {
		command = "idev setup --runtime"
	} else if len(missing) == 1 {
		commands := map[string]string{
			"runtime":         "idev setup --runtime",
			"node":            "idev setup --node",
			"python":          "idev setup --python",
			"pymobiledevice3": "idev setup --pymobile",
		}
		if single, ok := commands[missing[0]]; ok {
			command = single
		}
	}
	return Step{
		ID:      "base",
		Label:   "Private toolchain",
		Detail:  "missing: " + strings.Join(missing, ", "),
		Command: command,
	}
}
