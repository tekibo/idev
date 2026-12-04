package doctor

import (
	"fmt"
	"strings"

	"github.com/tekibo/idev/internal/platform/config"
	"github.com/tekibo/idev/internal/platform/execx"
	"github.com/tekibo/idev/internal/platform/system"
)

func privatePython(cfg config.Config) Check {
	return privateVersion("private.python", "Python", cfg.PythonBin(),
		"install the private Python", "--version")
}

func privatePymobile(cfg config.Config) Check {
	check := privateVersion("private.pymobiledevice3", "pymobiledevice3", cfg.PymobileBin(),
		"install the private pymobiledevice3", "version")
	if config.IsExec(cfg.PymobileBin()) && !config.IsExec(cfg.PymobilePython()) {
		check.Status = system.StatusMissing
		check.Version = ""
		check.Detail = "expected: " + cfg.PymobileRoot()
	}
	return check
}

func privateVersion(id, label, path, hint string, args ...string) Check {
	check := Check{
		ID:        id,
		Class:     "private",
		Status:    system.StatusMissing,
		FixableBy: system.FixIdev,
		Hint:      hint,
		Critical:  true,
	}
	if !config.IsExec(path) {
		check.Detail = "expected: " + path
		return check
	}
	output, err := (execx.Exec{}).Output(execx.Command{Name: path, Args: args})
	if err != nil {
		check.Status = system.StatusWarn
		check.Detail = fmt.Sprintf("%s: %v", path, err)
		return check
	}
	check.Status = system.StatusOK
	check.Detail = path
	check.Version = firstLine(string(output))
	check.Version = strings.TrimPrefix(check.Version, label+" ")
	return check
}

func firstLine(text string) string {
	line, _, _ := strings.Cut(strings.TrimSpace(text), "\n")
	return strings.TrimSpace(line)
}
