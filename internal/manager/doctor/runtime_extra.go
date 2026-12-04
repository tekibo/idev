package doctor

import (
	"strings"

	"github.com/tekibo/idev/internal/platform/config"
	"github.com/tekibo/idev/internal/platform/execx"
	"github.com/tekibo/idev/internal/platform/system"
)

func helpersCheck(cfg config.Config) Check {
	check := Check{
		ID: "private.helpers", Class: "private", Status: system.StatusOK,
		FixableBy: system.FixIdev, Hint: "run idev setup --runtime", Critical: true,
	}
	lines := []string{}
	missing := []string{}
	probes := map[string][]string{
		"zip": {"-v"}, "rsync": {"--version"}, "make": {"--version"},
		"file": {"--version"}, "jq": {"--version"},
	}
	for _, name := range []string{"zip", "rsync", "make", "file", "jq"} {
		path := cfg.Path("bin", name)
		if !config.IsExec(path) {
			missing = append(missing, name)
			continue
		}
		output, err := (execx.Exec{}).Output(execx.Command{Name: path, Args: probes[name], Env: cfg.NativeEnv()})
		if err != nil {
			missing = append(missing, name)
			continue
		}
		line := firstLine(string(output))
		if name == "zip" {
			line = zipLine(string(output))
		}
		lines = append(lines, line)
	}
	if len(missing) > 0 {
		check.Status = system.StatusMissing
		check.Detail = "missing: " + strings.Join(missing, ", ")
		return check
	}
	check.Detail = strings.Join(lines, "; ")
	return check
}

func xtoolCheck(cfg config.Config) Check {
	check := Check{
		ID: "private.xtool", Class: "private", Status: system.StatusMissing,
		FixableBy: system.FixIdev, Hint: "run idev setup --xtool", Critical: true,
	}
	path := cfg.XtoolBin()
	if !config.IsExec(path) {
		check.Detail = "missing " + path
		return check
	}
	output, err := (execx.Exec{}).Output(execx.Command{Name: cfg.XtoolLink(), Args: []string{"--version"}, Env: cfg.SwiftEnv()})
	if err != nil {
		check.Detail = err.Error()
		return check
	}
	if !strings.Contains(string(output), cfg.Lock.AppleDev.XtoolSHA) {
		check.Detail = firstLine(string(output)) + " does not match pin " + cfg.Lock.AppleDev.XtoolSHA
		return check
	}
	check.Status = system.StatusOK
	check.Detail = firstLine(string(output))
	return check
}

func firstLine(value string) string {
	for _, line := range strings.Split(value, "\n") {
		if strings.TrimSpace(line) != "" {
			return strings.TrimSpace(line)
		}
	}
	return ""
}

func zipLine(value string) string {
	for _, line := range strings.Split(value, "\n") {
		if strings.Contains(line, "This is Zip") {
			return strings.TrimSpace(line)
		}
	}
	return firstLine(value)
}
