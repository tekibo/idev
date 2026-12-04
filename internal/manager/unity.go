package manager

import (
	"fmt"
	"path/filepath"

	"github.com/tekibo/idev/internal/platform/config"
	"github.com/tekibo/idev/internal/platform/project"
	"github.com/tekibo/idev/internal/tools/installers/unity"
)

// UnityStatus is one external Unity editor inspection.
type UnityStatus = unity.Status

// UnityStatusCheck reads the project's editor and its iOS support.
func (a *App) UnityStatusCheck(projectDir string) UnityStatus {
	return unity.Inspect(a.Config, absoluteProject(a.Config.Project, projectDir))
}

// UnityExportPlan is one resolved Unity export.
type UnityExportPlan struct {
	Script  string   `json:"script"`
	Args    []string `json:"args"`
	Env     []string `json:"-"`
	Project string   `json:"project"`
	Out     string   `json:"out"`
	Device  bool     `json:"device"`
}

// UnityExportPlanFor validates the external editor and returns the payload command.
func (a *App) UnityExportPlanFor(projectDir, out string, device bool) (UnityExportPlan, error) {
	abs := absoluteProject(a.Config.Project, projectDir)
	info := project.Detect(abs)
	if info.Kind != project.Unity {
		return UnityExportPlan{}, fmt.Errorf("%s is not a Unity project (no ProjectSettings/ProjectVersion.txt)", abs)
	}
	if out == "" {
		out = filepath.Join(abs, "build", "unity-ios")
	}
	var err error
	if out, err = filepath.Abs(out); err != nil {
		return UnityExportPlan{}, err
	}
	if _, err := unity.Verify(a.Config, abs); err != nil {
		return UnityExportPlan{}, err
	}
	script := filepath.Join(a.Config.GamesPayload(), "unity", "export.sh")
	if !config.IsExec(script) {
		return UnityExportPlan{}, fmt.Errorf("%s not found; run idev setup --flow games", script)
	}
	if !config.IsExec(a.Config.PythonBin()) {
		return UnityExportPlan{}, fmt.Errorf("private Python missing at %s; run idev setup --python", a.Config.PythonBin())
	}
	args := []string{abs, out}
	if device {
		args = append(args, "--device")
	}
	env := config.EnvApply(a.Config.BaseEnv(), map[string]string{
		"IDEV_PYTHON": a.Config.PythonBin(),
	})
	return UnityExportPlan{Script: script, Args: args, Env: env, Project: abs, Out: out, Device: device}, nil
}

func absoluteProject(defaultDir, dir string) string {
	if dir == "" {
		dir = defaultDir
	}
	if abs, err := filepath.Abs(dir); err == nil {
		return abs
	}
	return dir
}
