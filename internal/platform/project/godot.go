package project

import (
	"os"
	"path/filepath"
	"strings"
)

func inspectGodot(dir string) Info {
	info := Info{
		Kind:           Godot,
		Dir:            dir,
		Name:           filepath.Base(dir),
		Label:          LabelFor(Godot),
		BundleIDSource: "export_presets.cfg",
	}
	if data, err := os.ReadFile(filepath.Join(dir, "project.godot")); err == nil {
		if name := godotConfig(string(data)); name != "" {
			info.Name = name
		}
	}
	if data, err := os.ReadFile(filepath.Join(dir, "export_presets.cfg")); err == nil {
		info.BundleID = godotBundle(string(data))
	}
	if info.BundleID == "" {
		info.BundleIDSource = ""
		addWarning(&info, "No iOS bundle identifier was found in export_presets.cfg; add an iOS preset in the editor.")
	}
	return info
}

// godotConfig reads the display name from project.godot's [application] section.
func godotConfig(text string) string {
	section := ""
	name := ""
	for _, raw := range strings.Split(text, "\n") {
		line := strings.TrimSpace(raw)
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			section = strings.TrimSpace(line[1 : len(line)-1])
			continue
		}
		if section != "application" {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		if strings.TrimSpace(key) == "config/name" {
			name = strings.Trim(strings.TrimSpace(value), `"`)
		}
	}
	return name
}

// godotBundle reads the iOS preset's bundle identifier.
func godotBundle(text string) string {
	platform := ""
	for _, raw := range strings.Split(text, "\n") {
		line := strings.TrimSpace(raw)
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			if strings.HasPrefix(line, "platform=") {
				platform = strings.Trim(strings.TrimSpace(strings.TrimPrefix(line, "platform=")), `"`)
			}
			continue
		}
		if strings.TrimSpace(key) == "platform" {
			platform = strings.Trim(strings.TrimSpace(value), `"`)
		}
		if platform == "iOS" && strings.TrimSpace(key) == "application/bundle_identifier" {
			return strings.Trim(strings.TrimSpace(value), `"`)
		}
	}
	return ""
}
