package runtime

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/tekibo/idev/internal/platform/config"
	"github.com/tekibo/idev/internal/platform/execx"
)

type probe struct {
	name string
	args []string
	want string
}

var probes = []probe{
	{"git", []string{"--version"}, "git version"},
	{"openssl", []string{"version"}, "OpenSSL"},
	{"ideviceinfo", []string{"--version"}, "ideviceinfo"},
	{"usbmuxd", []string{"--help"}, "usbmuxd"},
	{"zip", []string{"-v"}, "Zip"},
	{"rsync", []string{"--version"}, "rsync"},
	{"make", []string{"--version"}, "GNU Make"},
	{"file", []string{"--version"}, "file-"},
	{"jq", []string{"--version"}, "jq-"},
}

func verifySpec(spec Spec, runner execx.Runner) error {
	if !isFile(spec.Loader) {
		return fmt.Errorf("runtime: musl loader is missing at %s", spec.Loader)
	}
	for name, component := range spec.Components {
		for _, bin := range component.Bins {
			path := filepath.Join(spec.Bin, bin)
			if !isExec(path) {
				return fmt.Errorf("runtime: %s wrapper is missing", name+"."+bin)
			}
		}
	}
	for _, item := range probes {
		output, err := runner.Output(execx.Command{
			Name: filepath.Join(spec.Bin, item.name),
			Args: item.args,
			Env:  specEnv(spec),
		})
		if err != nil {
			return fmt.Errorf("runtime: %s: %w", item.name, err)
		}
		if !strings.Contains(string(output), item.want) {
			return fmt.Errorf("runtime: %s did not report %q", item.name, item.want)
		}
	}
	return nil
}

func specEnv(spec Spec) []string {
	return config.EnvWith(map[string]string{
		"IDEV_HOME": filepath.Dir(spec.Root),
		"PATH":      spec.Bin + string(os.PathListSeparator) + os.Getenv("PATH"),
	})
}

func isExec(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir() && info.Mode()&0111 != 0
}
