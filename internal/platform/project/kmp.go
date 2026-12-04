package project

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

var kmpMarkers = []string{
	`kotlin("multiplatform")`,
	"org.jetbrains.kotlin.multiplatform",
	"kotlin-multiplatform",
}

// hasKMPProject reports a Gradle root whose modules declare the Kotlin
// Multiplatform plugin. A bare Gradle or Android project is not KMP.
func hasKMPProject(dir string) bool {
	if !fileExists(filepath.Join(dir, "settings.gradle")) &&
		!fileExists(filepath.Join(dir, "settings.gradle.kts")) {
		return false
	}
	found := false
	_ = filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || found {
			return nil
		}
		if entry.IsDir() {
			if skippedDirs[entry.Name()] || entry.Name() == ".gradle" || entry.Name() == "build" {
				return fs.SkipDir
			}
			return nil
		}
		switch entry.Name() {
		case "build.gradle", "build.gradle.kts":
		default:
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return nil
		}
		for _, marker := range kmpMarkers {
			if strings.Contains(string(data), marker) {
				found = true
				break
			}
		}
		return nil
	})
	return found
}

func inspectKMP(dir string) Info {
	return Info{
		Kind:  KMP,
		Dir:   dir,
		Name:  filepath.Base(dir),
		Label: LabelFor(KMP),
	}
}

// hasKMPApp reports an xtool project whose xtool.env points at a Gradle
// build: the app must go through the KMP arm (build-app), not the generic
// xtool build, so the shared framework is linked first.
func hasKMPApp(dir string) bool {
	data, err := os.ReadFile(filepath.Join(dir, "xtool.env"))
	if err != nil {
		return false
	}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimPrefix(strings.TrimSpace(line), "export ")
		value, ok := strings.CutPrefix(line, "KMP_GRADLE_ROOT=")
		if !ok {
			continue
		}
		return strings.Trim(strings.TrimSpace(value), `"'`) != ""
	}
	return false
}

// inspectKMPApp returns the app variant of a Kotlin Multiplatform project.
func inspectKMPApp(dir string) Info {
	info := inspectKMP(dir)
	info.KMPApp = true
	info.XtoolFile = filepath.Join(dir, "xtool.yml")
	return info
}
