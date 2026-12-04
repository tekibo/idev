package project

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var nativescriptID = regexp.MustCompile(`(?m)\bid\s*:\s*['"]([^'"]+)['"]`)

// nativescriptProject reports a NativeScript app: the framework dependency
// plus the CLI dependency or a NativeScript config file.
func nativescriptProject(dir string, pkg packageJSON) bool {
	core := dependency(pkg, "@nativescript/core")
	cli := dependency(pkg, "nativescript")
	if core == "" {
		return false
	}
	if cli != "" {
		return true
	}
	return hasFile(dir, "nativescript.config.ts") || hasFile(dir, "nativescript.config.js") ||
		hasFile(dir, "nsconfig.json")
}

// inspectNativescript builds the project fields for a NativeScript app.
func inspectNativescript(dir string, pkg packageJSON) Info {
	info := Info{
		Kind:  NativeScript,
		Dir:   dir,
		Name:  nodeName(dir, pkg),
		Label: LabelFor(NativeScript),
	}
	info.NativeDir, info.ProjectPath, info.Scheme = nativescriptNative(dir)
	info.Workflow = "nativescript"
	info.BundleID, info.BundleIDSource = nativescriptBundleID(dir, info.ProjectPath)
	info.PackageManager = packageManager(dir, dir)
	if info.BundleID == "" {
		addWarning(&info, "No iOS bundle ID was found in nativescript.config.ts or App_Resources.")
	}
	return info
}

func nativescriptNative(dir string) (string, string, string) {
	iosDir := filepath.Join(dir, "platforms", "ios")
	if info, err := os.Stat(iosDir); err != nil || !info.IsDir() {
		return "", "", ""
	}
	project := firstGlob(filepath.Join(iosDir, "*.xcodeproj"))
	scheme := firstScheme(project)
	if scheme == "" && project != "" {
		scheme = strings.TrimSuffix(filepath.Base(project), ".xcodeproj")
	}
	return iosDir, project, scheme
}

func nativescriptBundleID(dir, projectPath string) (string, string) {
	for _, name := range []string{"nativescript.config.ts", "nativescript.config.js"} {
		if id := configBundleID(filepath.Join(dir, name)); id != "" {
			return id, name
		}
	}
	if id := infoPlistBundleID(filepath.Join(dir, "App_Resources", "iOS")); id != "" {
		return id, "App_Resources/iOS/Info.plist"
	}
	if id := projectBundleID(projectPath); id != "" {
		return id, "project.pbxproj"
	}
	return "", ""
}

func configBundleID(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	match := nativescriptID.FindStringSubmatch(string(data))
	if len(match) < 2 || strings.Contains(match[1], "$") {
		return ""
	}
	return match[1]
}
