package project

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var dotnetTarget = regexp.MustCompile(`(?i)net[0-9.]+-ios`)

// hasDotnetProject finds a net*-ios .csproj at the project root.
func hasDotnetProject(dir string) (string, bool) {
	matches, _ := filepath.Glob(filepath.Join(dir, "*.csproj"))
	for _, path := range matches {
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		if dotnetTarget.Match(data) {
			return path, true
		}
	}
	return "", false
}

func inspectDotnet(dir, path string) Info {
	return Info{
		Kind:        Dotnet,
		Dir:         dir,
		Name:        strings.TrimSuffix(filepath.Base(path), ".csproj"),
		Label:       LabelFor(Dotnet),
		ProjectPath: path,
		PackageFile: path,
	}
}
