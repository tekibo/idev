package next

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/tekibo/idev/internal/platform/config"
	"github.com/tekibo/idev/internal/platform/project"
)

func xcodeToolsStep(cfg config.Config, info project.Info) Step {
	step := Step{ID: "xcode-tools", Label: "Xcode tools", Done: true}
	missing := []string{}
	for _, name := range neededXcodeTools(info.Dir) {
		if !config.IsExec(filepath.Join(cfg.XcodeToolsBin(), name)) {
			missing = append(missing, name)
		}
	}
	if len(missing) == 0 {
		return step
	}
	step.Done = false
	step.Detail = "the project needs " + strings.Join(missing, ", ")
	step.Command = "idev setup --xcode-tools"
	return step
}

func neededXcodeTools(dir string) []string {
	if dir == "" {
		return nil
	}
	if config.IsFile(filepath.Join(dir, "Cartfile")) || config.IsFile(filepath.Join(dir, "Cartfile.resolved")) {
		return []string{"carthage"}
	}
	if config.IsFile(filepath.Join(dir, "project.yml")) {
		return []string{"xcodegen"}
	}
	if config.IsFile(filepath.Join(dir, "Project.swift")) || isDir(filepath.Join(dir, "Tuist")) ||
		config.IsFile(filepath.Join(dir, "Tuist.swift")) {
		return []string{"tuist", "xcodegen"}
	}
	return nil
}

func isDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}
