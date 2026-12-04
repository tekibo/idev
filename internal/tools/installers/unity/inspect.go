// Package unity discovers the external Unity editor and its iOS support.
package unity

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/tekibo/idev/internal/platform/config"
)

// Status is one external Unity editor inspection.
type Status struct {
	ProjectVersion string `json:"project_version,omitempty"`
	Editor         string `json:"editor,omitempty"`
	Home           string `json:"home,omitempty"`
	IOSSupport     bool   `json:"ios_support"`
	Installed      bool   `json:"installed"`
}

// ErrEditor reports a missing Unity editor.
var ErrEditor = fmt.Errorf("unity: the Unity editor is external; set UNITY_EDITOR or install " +
	"Unity/Hub/Editor/<version>/Editor/Unity, then run idev unity doctor")

// ErrIOSSupport reports an editor without iOS Build Support.
var ErrIOSSupport = fmt.Errorf("unity: the editor has no iOS Build Support; " +
	"install the iOS module with the Unity Hub or `unity install-modules -v <version> -m ios`")

// Inspect reads the project's editor version and the external editor.
func Inspect(cfg config.Config, projectDir string) Status {
	status := Status{ProjectVersion: projectVersion(projectDir), Home: editorHome()}
	status.Editor = editorPath(status.ProjectVersion, status.Home)
	if status.Editor == "" {
		status.Editor = anyEditor(status.Home)
	}
	if status.Editor == "" {
		return status
	}
	status.Installed = config.IsExec(status.Editor)
	status.IOSSupport = hasIOSSupport(filepath.Dir(status.Editor))
	return status
}

// Verify checks the editor and its iOS module for one project.
func Verify(cfg config.Config, projectDir string) (Status, error) {
	status := Inspect(cfg, projectDir)
	if !status.Installed {
		return status, ErrEditor
	}
	if !status.IOSSupport {
		return status, ErrIOSSupport
	}
	return status, nil
}

func projectVersion(dir string) string {
	data, err := os.ReadFile(filepath.Join(dir, "ProjectSettings", "ProjectVersion.txt"))
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(string(data), "\n") {
		key, value, ok := strings.Cut(line, ":")
		if ok && strings.TrimSpace(key) == "m_EditorVersion" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

func editorHome() string {
	if home := os.Getenv("UNITY_HOME"); home != "" {
		return home
	}
	return config.UserHome()
}

func editorPath(version, home string) string {
	if explicit := os.Getenv("UNITY_EDITOR"); explicit != "" {
		return explicit
	}
	if version == "" {
		return ""
	}
	return filepath.Join(home, "Unity", "Hub", "Editor", version, "Editor", "Unity")
}

// anyEditor finds an installed Hub editor when no project version is known.
func anyEditor(home string) string {
	matches, _ := filepath.Glob(filepath.Join(home, "Unity", "Hub", "Editor", "*", "Editor", "Unity"))
	for _, match := range matches {
		if config.IsExec(match) {
			return match
		}
	}
	return ""
}

func hasIOSSupport(editorDir string) bool {
	candidates := []string{
		filepath.Join(editorDir, "Data", "PlaybackEngines", "iOSSupport"),
		filepath.Join(editorDir, "..", "..", "PlaybackEngines", "iOSSupport"),
	}
	for _, candidate := range candidates {
		if info, err := os.Stat(candidate); err == nil && info.IsDir() {
			return true
		}
	}
	matches, _ := filepath.Glob(filepath.Join(editorDir, "Data", "PlaybackEngines", "*[Ii][Oo][Ss]*"))
	return len(matches) > 0
}
