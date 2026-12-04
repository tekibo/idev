package project

import (
	"os"
	"path/filepath"
	"strings"
)

func detectRust(dir string) (Info, bool) {
	crate := dir
	if !hasFile(crate, "Cargo.toml") && hasFile(filepath.Join(dir, "src-tauri"), "Cargo.toml") {
		crate = filepath.Join(dir, "src-tauri")
	}
	data, err := os.ReadFile(filepath.Join(crate, "Cargo.toml"))
	if err != nil {
		return Info{}, false
	}
	name, bundle, display := rustPackage(string(data))
	if name == "" {
		return Info{}, false
	}
	if display == "" {
		display = name
	}
	return Info{
		Kind:           Rust,
		Dir:            dir,
		Name:           display,
		Label:          LabelFor(Rust),
		BundleID:       bundle,
		BundleIDSource: "Cargo.toml",
		ProjectPath:    crate,
	}, true
}

func rustPackage(text string) (name, bundle, display string) {
	section := ""
	for _, raw := range strings.Split(text, "\n") {
		line := strings.TrimSpace(strings.SplitN(raw, "#", 2)[0])
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			section = strings.TrimSpace(line[1 : len(line)-1])
			continue
		}
		key, value, ok := tomlKV(line)
		if !ok {
			continue
		}
		switch section {
		case "package":
			if key == "name" {
				name = value
			}
		case "package.metadata.ios":
			switch key {
			case "bundle-id":
				bundle = value
			case "display-name":
				display = value
			}
		}
	}
	return name, bundle, display
}

func tomlKV(line string) (string, string, bool) {
	key, value, ok := strings.Cut(line, "=")
	if !ok {
		return "", "", false
	}
	key = strings.TrimSpace(key)
	value = strings.TrimSpace(value)
	value = strings.Trim(value, `"'`)
	return key, value, key != "" && value != ""
}
