package dotnet

import (
	"bytes"
	"encoding/xml"
	"os"
	"path/filepath"
	"sort"
)

// writePlist writes a flat string dictionary as an XML plist.
func writePlist(path string, values map[string]string) error {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	var body bytes.Buffer
	body.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n")
	body.WriteString(`<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">` + "\n")
	body.WriteString("<plist version=\"1.0\"><dict>\n")
	for _, key := range keys {
		body.WriteString("<key>")
		if err := xml.EscapeText(&body, []byte(key)); err != nil {
			return err
		}
		body.WriteString("</key><string>")
		if err := xml.EscapeText(&body, []byte(values[key])); err != nil {
			return err
		}
		body.WriteString("</string>\n")
	}
	body.WriteString("</dict></plist>\n")
	return os.WriteFile(path, body.Bytes(), 0644)
}

// createXcodeApp writes the Xcode.app stand-in the iOS tasks validate.
func createXcodeApp(root, bundle, version string) error {
	app := filepath.Join(root, "Xcode.app")
	if err := os.RemoveAll(app); err != nil {
		return err
	}
	contents := filepath.Join(app, "Contents")
	if err := os.MkdirAll(filepath.Join(contents, "MacOS"), 0755); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Join(contents, "Developer"), 0755); err != nil {
		return err
	}
	for _, name := range []string{"Platforms", "Toolchains"} {
		source := filepath.Join(bundle, "Developer", name)
		if err := os.Symlink(source, filepath.Join(contents, "Developer", name)); err != nil {
			return err
		}
	}
	stub := "#!/bin/sh\necho \"Xcode does not run on Linux: this Xcode.app is the Darwin SDK, for .NET for iOS (idev dotnet)\" >&2\nexit 1\n"
	if err := os.WriteFile(filepath.Join(contents, "MacOS", "Xcode"), []byte(stub), 0755); err != nil {
		return err
	}
	info := map[string]string{
		"CFBundleIdentifier":         "com.apple.dt.Xcode",
		"CFBundleName":               "Xcode",
		"CFBundleShortVersionString": version,
		"DTXcode":                    dtXcode(version),
	}
	if err := writePlist(filepath.Join(contents, "Info.plist"), info); err != nil {
		return err
	}
	versionPlist := map[string]string{
		"CFBundleShortVersionString": version,
		"ProductBuildVersion":        "linux",
		"ProjectName":                "IDEFrameworks",
	}
	return writePlist(filepath.Join(contents, "version.plist"), versionPlist)
}

func dtXcode(version string) string {
	digits := make([]byte, 0, len(version))
	for index := 0; index < len(version); index++ {
		if version[index] != '.' {
			digits = append(digits, version[index])
		}
	}
	for len(digits) < 4 {
		digits = append(digits, '0')
	}
	return string(digits)
}
