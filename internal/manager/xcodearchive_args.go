package manager

import (
	"path/filepath"
	"strings"
)

// IsXcodeArchiveRequest reports whether xcarchive should build a project
// through the arm instead of packaging a built .app. An explicit project,
// workspace, archive path or export always wins; a bare .app positional and
// packager-only flags keep the xtool/RN packager path.
func IsXcodeArchiveRequest(args []string) bool {
	if hasXcodeArg(args, "-project") || hasXcodeArg(args, "-workspace") ||
		hasXcodeArg(args, "-archivePath") || hasXcodeArg(args, "-exportArchive") {
		return true
	}
	for _, arg := range args {
		switch arg {
		case "--dsym", "--name", "--signing-identity", "--team", "--creation-date":
			return false
		}
	}
	if len(positionalArgs(args)) > 0 {
		return false
	}
	return hasProjectInDir()
}

func positionalArgs(args []string) []string {
	values := map[string]bool{
		"-o": true, "--output": true, "--dsym": true, "--name": true, "--scheme": true,
		"--signing-identity": true, "--team": true, "--creation-date": true,
		"-project": true, "-workspace": true, "-scheme": true, "-configuration": true,
		"-destination": true, "-sdk": true, "-derivedDataPath": true, "-archivePath": true,
		"-exportPath": true, "-exportOptionsPlist": true, "-xcconfig": true, "-resultBundlePath": true,
	}
	positional := []string{}
	for index := 0; index < len(args); index++ {
		arg := args[index]
		if values[arg] {
			index++
			continue
		}
		if !strings.HasPrefix(arg, "-") {
			positional = append(positional, arg)
		}
	}
	return positional
}

func hasProjectInDir() bool {
	projects, err := filepath.Glob("*.xcodeproj")
	if err != nil {
		return false
	}
	workspaces, _ := filepath.Glob("*.xcworkspace")
	return len(projects) > 0 || len(workspaces) > 0
}

// xcodeContainerName returns the project or workspace stem for a default
// archive name: the explicit -project/-workspace, or the one in the directory.
func xcodeContainerName(args []string) string {
	for index := 0; index+1 < len(args); index++ {
		if args[index] != "-project" && args[index] != "-workspace" {
			continue
		}
		return containerStem(args[index+1])
	}
	for _, pattern := range []string{"*.xcworkspace", "*.xcodeproj"} {
		matches, _ := filepath.Glob(pattern)
		if len(matches) == 1 {
			return containerStem(matches[0])
		}
	}
	return ""
}

func containerStem(path string) string {
	name := filepath.Base(path)
	return strings.TrimSuffix(strings.TrimSuffix(name, ".xcodeproj"), ".xcworkspace")
}

func hasXcodeArg(args []string, name string) bool {
	for _, arg := range args {
		if arg == name {
			return true
		}
	}
	return false
}

func isXcodeAction(arg string) bool {
	switch arg {
	case "build", "clean", "archive", "analyze", "install", "build-for-testing":
		return true
	}
	return false
}
