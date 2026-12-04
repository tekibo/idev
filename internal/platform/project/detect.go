package project

import "path/filepath"

// Detect classifies one project directory.
func Detect(dir string) Info {
	if info, ok := detectFront(dir); ok {
		return info
	}
	if info, ok := inspectNode(dir, dir); ok {
		return info
	}
	if info, ok := detectRust(dir); ok {
		return info
	}
	if info, ok := detectLate(dir); ok {
		return info
	}
	return unknownInfo(dir)
}

// Inspect returns the detected project fields.
func Inspect(dir string) Info {
	return Detect(dir)
}

func detectFront(dir string) (Info, bool) {
	if hasFile(dir, "xtool.yml") {
		if hasKMPApp(dir) {
			return inspectKMPApp(dir), true
		}
		return inspectXtool(dir), true
	}
	if hasFile(dir, "pubspec.yaml") {
		return inspectFlutter(dir), true
	}
	if hasKMPProject(dir) {
		return inspectKMP(dir), true
	}
	if path, ok := hasDotnetProject(dir); ok {
		return inspectDotnet(dir, path), true
	}
	if hasFile(dir, "project.godot") {
		return inspectGodot(dir), true
	}
	if hasFile(dir, filepath.Join("ProjectSettings", "ProjectVersion.txt")) {
		return inspectUnity(dir), true
	}
	return Info{}, false
}

func detectLate(dir string) (Info, bool) {
	if path := hasXcodeProject(dir); path != "" {
		return inspectXcode(dir, path), true
	}
	if hasFile(dir, "Package.swift") {
		return inspectSwiftPackage(dir), true
	}
	return Info{}, false
}

func workspaceRoot(dir string) (Info, bool) {
	if info, ok := detectFront(dir); ok {
		return info, true
	}
	if info, ok := detectRust(dir); ok {
		return info, true
	}
	return detectLate(dir)
}

func unknownInfo(dir string) Info {
	return Info{
		Kind:  Unknown,
		Dir:   dir,
		Name:  filepath.Base(dir),
		Label: LabelFor(Unknown),
	}
}
