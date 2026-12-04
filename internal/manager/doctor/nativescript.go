package doctor

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/tekibo/idev/internal/platform/config"
	"github.com/tekibo/idev/internal/platform/execx"
	"github.com/tekibo/idev/internal/platform/system"
)

func nativescriptCheck(cfg config.Config, runner execx.Runner) Check {
	check := Check{
		ID:        "private.nativescript",
		Class:     "private",
		FixableBy: system.FixIdev,
		Hint:      "run idev nativescript setup",
	}
	root := cfg.NativescriptRoot()
	if !config.IsFile(filepath.Join(root, "prepare.sh")) {
		check.Status = system.StatusMissing
		check.Detail = "expected " + root
		return check
	}
	missing := []string{}
	for _, required := range []struct {
		label string
		path  string
	}{
		{"Node", cfg.NodeBin()}, {"Python", cfg.PythonBin()}, {"pod", cfg.PodLink()},
		{"xcodebuild", cfg.XcodeBuildBin()},
	} {
		if !config.IsExec(required.path) {
			missing = append(missing, fmt.Sprintf("%s at %s", required.label, required.path))
		}
	}
	matches, _ := filepath.Glob(filepath.Join(cfg.GemRoot(), "specifications", "xcodeproj-*.gemspec"))
	if len(matches) == 0 {
		missing = append(missing, "the xcodeproj gem in the CocoaPods layer")
	}
	generator := filepath.Join(cfg.NativescriptGenerator(), "objc-metadata-generator")
	provenance := ""
	if data, err := os.ReadFile(filepath.Join(filepath.Dir(cfg.NativescriptGenerator()), "provenance.txt")); err == nil {
		provenance = strings.TrimSpace(string(data))
	}
	if len(missing) > 0 {
		check.Status = system.StatusWarn
		check.Detail = "incomplete: " + strings.Join(missing, ", ")
		return check
	}
	check.Status = system.StatusOK
	check.Detail = root
	check.Version = cfg.Lock.Idev.Nativescript.Commit
	if config.IsExec(generator) {
		check.Detail = root + "; metadata generator ready"
	} else {
		check.Status = system.StatusWarn
		check.Detail = root + "; metadata generator not built at " + generator
		check.Hint = "idev nativescript setup --generator"
	}
	if provenance != "" {
		check.Detail += " (" + strings.Split(provenance, "\n")[0] + ")"
	}
	return check
}

// Nativescript returns the NativeScript arm check.
func Nativescript(cfg config.Config, runner execx.Runner) Check {
	return nativescriptCheck(cfg, runner)
}
