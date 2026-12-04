package cli

import "strings"

func doctorLabel(id string) string {
	labels := map[string]string{
		"private.source_config":    "Source config",
		"private.source_pins":      "Source pins",
		"private.flows":            "Flows",
		"private.swift":            "Swift",
		"private.runtime":          "Native runtime",
		"private.git":              "git",
		"private.openssl":          "OpenSSL",
		"private.libimobiledevice": "libimobiledevice",
		"private.usbmuxd":          "usbmuxd",
		"private.usbmuxd_socket":   "usbmuxd socket",
		"private.helpers":          "Helper binaries",
		"private.node":             "Node",
		"private.dotnet":           ".NET for iOS",
		"private.xtool":            "xtool",
		"private.python":           "Python",
		"private.pymobiledevice3":  "pymobiledevice3",
		"private.tvos_tunnel":      "Apple TV tunnel",
		"private.tvos_device":      "Apple TV reachability",
		"private.pod":              "CocoaPods",
		"private.rcodesign":        "rcodesign",
		"private.ipsw":             "ipsw",
		"private.apple_tools":      "Darwin tools and OAM",
		"private.swift_build":      "Swift Build",
		"private.swbbuildservice":  "SWBBuildService",
		"private.sdk":              "Darwin SDK",
		"private.flutter_arm":      "Flutter",
		"private.kmp":              "Kotlin Multiplatform",
		"private.reactnative":      "React Native & Expo",
		"private.ipad_screen":      "iPad screen viewer",
	}
	if label, ok := labels[id]; ok {
		return label
	}
	for _, prefix := range []string{"host.", "system.", "project.", "device.", "auth."} {
		if strings.HasPrefix(id, prefix) {
			return strings.ReplaceAll(strings.TrimPrefix(id, prefix), "_", "-")
		}
	}
	return id
}
