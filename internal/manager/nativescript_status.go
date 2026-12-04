package manager

import (
	"os"
	"path/filepath"

	"github.com/tekibo/idev/internal/platform/config"
)

// NativescriptStatus reports the arm prerequisites without changing them.
type NativescriptStatus struct {
	Payload       bool   `json:"payload"`
	Node          bool   `json:"node"`
	Python        bool   `json:"python"`
	Pod           bool   `json:"pod"`
	Xcodeproj     bool   `json:"xcodeproj"`
	Xcode         bool   `json:"xcode_arm"`
	Generator     bool   `json:"generator"`
	Root          string `json:"root"`
	GeneratorPath string `json:"generator_path"`
	Provenance    string `json:"provenance,omitempty"`
}

// NativescriptStatus reads the arm state.
func (a *App) NativescriptStatus() NativescriptStatus {
	root := a.Config.NativescriptRoot()
	generator := a.Config.NativescriptGenerator()
	provenance := filepath.Join(filepath.Dir(generator), "provenance.txt")
	status := NativescriptStatus{
		Payload:       config.IsFile(filepath.Join(root, "prepare.sh")),
		Node:          config.IsExec(a.Config.NodeBin()),
		Python:        config.IsExec(a.Config.PythonBin()),
		Pod:           config.IsExec(a.Config.PodLink()),
		Xcodeproj:     xcodeprojGem(a.Config),
		Xcode:         config.IsExec(a.Config.XcodeBuildBin()),
		Generator:     config.IsExec(filepath.Join(generator, "objc-metadata-generator")),
		Root:          root,
		GeneratorPath: generator,
	}
	if data, err := os.ReadFile(provenance); err == nil {
		status.Provenance = string(data)
	}
	return status
}

func xcodeprojGem(cfg config.Config) bool {
	matches, _ := filepath.Glob(filepath.Join(cfg.GemRoot(), "specifications", "xcodeproj-*.gemspec"))
	return len(matches) > 0
}
