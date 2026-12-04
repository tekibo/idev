// Package build routes a detected project to its build arm.
package build

import (
	"path/filepath"

	"github.com/tekibo/idev/internal/platform/config"
	"github.com/tekibo/idev/internal/platform/project"
)

// Route is one project-kind to arm decision. Args are appended to the arm's
// existing CLI entry point; Command is the equivalent idev invocation.
type Route struct {
	Kind    string   `json:"kind"`
	Label   string   `json:"label"`
	Project string   `json:"project"`
	Arm     string   `json:"arm,omitempty"`
	Args    []string `json:"args,omitempty"`
	Command []string `json:"command,omitempty"`
	Routed  bool     `json:"routed"`
	Reason  string   `json:"reason,omitempty"`
}

// RouteFor detects the project kind and returns the route to its arm. An empty
// dir means the configured project directory.
func RouteFor(cfg config.Config, dir string) Route {
	if dir == "" {
		dir = cfg.Project
	}
	if abs, err := filepath.Abs(dir); err == nil {
		dir = abs
	}
	info := project.Detect(dir)
	route := Route{Kind: string(info.Kind), Label: info.Label, Project: info.Dir}
	route.Arm, route.Args, route.Routed = armFor(info)
	if !route.Routed {
		route.Reason = reasonFor(info)
		return route
	}
	route.Command = append([]string{"idev", entryFor(route.Arm)}, route.Args...)
	return route
}

func armFor(info project.Info) (string, []string, bool) {
	switch info.Kind {
	case project.SwiftUI:
		return "xtool", []string{"build"}, true
	case project.ReactNative:
		return "rn", []string{"build-ios"}, true
	case project.NativeScript:
		return "nativescript", []string{"build"}, true
	case project.Expo:
		return "expo", []string{"run:ios"}, true
	case project.Flutter:
		return "flutter", []string{"build", info.Dir}, true
	case project.KMP:
		if info.KMPApp {
			// A KMP xtool app links the shared framework first and ships
			// through the apple-tools script; the generic xtool build would
			// not link it.
			return "kmp", []string{"build-app", "--device", info.Dir}, true
		}
		return "kmp", []string{info.Dir}, true
	case project.Dotnet:
		return "dotnet", []string{"build"}, true
	case project.Rust:
		return "rust", []string{"build", info.Dir}, true
	case project.Godot:
		return "godot", []string{"build", info.Dir}, true
	case project.Unity:
		return "unity", []string{"build", info.Dir}, true
	case project.Capacitor:
		return "capacitor", []string{"build"}, true
	case project.Cordova:
		return "cordova", []string{"build"}, true
	case project.Xcode:
		return "xcodebuild", []string{"build"}, true
	default:
		return "", nil, false
	}
}

func entryFor(arm string) string {
	if arm == "xtool" {
		return "swift"
	}
	return arm
}

func reasonFor(info project.Info) string {
	switch info.Kind {
	case project.SwiftPackage:
		return "Swift package without xtool.yml; add xtool.yml to build an iOS app"
	default:
		return "no supported project in " + info.Dir +
			"; expected xtool.yml, Cargo.toml, pubspec.yaml, package.json with expo/react-native/nativescript/capacitor/cordova, a Kotlin Multiplatform Gradle build, project.godot, a Unity ProjectSettings/ProjectVersion.txt, or a net*-ios .csproj"
	}
}
