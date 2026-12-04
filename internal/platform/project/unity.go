package project

import (
	"os"
	"path/filepath"
	"strings"
)

func inspectUnity(dir string) Info {
	info := Info{
		Kind:           Unity,
		Dir:            dir,
		Name:           filepath.Base(dir),
		Label:          LabelFor(Unity),
		BundleIDSource: "ProjectSettings/ProjectSettings.asset",
	}
	if data, err := os.ReadFile(filepath.Join(dir, "ProjectSettings", "ProjectSettings.asset")); err == nil {
		name, bundle := unitySettings(string(data))
		if name != "" {
			info.Name = name
		}
		info.BundleID = bundle
	}
	if info.BundleID == "" {
		info.BundleIDSource = ""
		addWarning(&info, "No iOS application identifier was found in ProjectSettings.asset.")
	}
	return info
}

// unitySettings reads productName and the iPhone applicationIdentifier.
func unitySettings(text string) (string, string) {
	name := ""
	bundle := ""
	inIdentifiers := false
	indent := -1
	for _, raw := range strings.Split(text, "\n") {
		line := strings.TrimRight(raw, "\r")
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "productName:") {
			name = strings.Trim(strings.TrimSpace(strings.TrimPrefix(trimmed, "productName:")), `"'`)
		}
		if trimmed == "applicationIdentifier:" {
			inIdentifiers = true
			indent = -1
			continue
		}
		if !inIdentifiers {
			continue
		}
		if trimmed == "" {
			continue
		}
		current := len(line) - len(strings.TrimLeft(line, " "))
		if indent < 0 {
			indent = current
		}
		if current < indent {
			inIdentifiers = false
			continue
		}
		key, value, ok := strings.Cut(trimmed, ":")
		if ok && strings.TrimSpace(key) == "iPhone" {
			bundle = strings.Trim(strings.TrimSpace(value), `"'`)
		}
	}
	return name, bundle
}
