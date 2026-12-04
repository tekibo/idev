package doctor

import (
	"strings"

	"github.com/tekibo/idev/internal/platform/config"
	"github.com/tekibo/idev/internal/platform/execx"
	"github.com/tekibo/idev/internal/platform/system"
)

type runtimeProbeSpec struct {
	CheckID string
	Bin     string
	Args    []string
	Accept  string
	Hint    string
}

var runtimeProbes = []runtimeProbeSpec{
	{"private.git", "git", []string{"--version"}, "git version", "run idev setup --runtime"},
	{"private.openssl", "openssl", []string{"version"}, "OpenSSL", "run idev setup --runtime"},
	{"private.libimobiledevice", "ideviceinfo", []string{"--version"}, "ideviceinfo", "run idev setup --runtime"},
	{"private.usbmuxd", "usbmuxd", []string{"--help"}, "usbmuxd", "run idev setup --runtime"},
	{"private.helpers", "", nil, "", "run idev setup --runtime"},
}

func runtimeProbe(cfg config.Config, item runtimeProbeSpec) Check {
	if item.Bin == "" {
		return helpersCheck(cfg)
	}
	check := Check{
		ID:        item.CheckID,
		Class:     "private",
		Status:    system.StatusMissing,
		FixableBy: system.FixIdev,
		Hint:      item.Hint,
		Critical:  true,
	}
	path := cfg.Path("bin", item.Bin)
	if !config.IsExec(path) {
		check.Detail = "missing " + path
		return check
	}
	output, err := (execx.Exec{}).Output(execx.Command{Name: path, Args: item.Args, Env: cfg.NativeEnv()})
	if err != nil {
		check.Detail = err.Error()
		return check
	}
	line := firstLine(string(output))
	if !strings.Contains(string(output), item.Accept) {
		check.Detail = line
		return check
	}
	check.Status = system.StatusOK
	check.Detail = line
	return check
}
