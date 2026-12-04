package project

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// Capacitor config files; capacitor.config.json also carries an ios.path.
var capacitorConfigs = []string{"capacitor.config.ts", "capacitor.config.js", "capacitor.config.json"}

// shellKind reports the node shell family of a package.json project.
func shellKind(dir string, pkg packageJSON) (Kind, bool) {
	if dependency(pkg, "@capacitor/ios") != "" ||
		(dependency(pkg, "@capacitor/core") != "" && hasAnyFile(dir, capacitorConfigs)) {
		return Capacitor, ionicProject(dir, pkg)
	}
	if dependency(pkg, "cordova-ios") != "" && hasFile(dir, "config.xml") {
		return Cordova, false
	}
	return Unknown, false
}

// ionicProject reports the Ionic frameworks of a Capacitor app.
func ionicProject(dir string, pkg packageJSON) bool {
	if hasFile(dir, "ionic.config.json") {
		return true
	}
	for _, name := range []string{"@ionic/react", "@ionic/vue", "@ionic/angular", "@ionic/core", "@ionic/cli"} {
		if dependency(pkg, name) != "" {
			return true
		}
	}
	return false
}

// shellNative returns the Xcode project directory a shell CLI writes.
func shellNative(dir string, kind Kind) string {
	switch kind {
	case Cordova:
		return filepath.Join(dir, "platforms", "ios")
	case Capacitor:
		ios := capacitorIOSPath(dir)
		return filepath.Join(dir, ios, "App")
	}
	return ""
}

// ShellNativeDir returns the Xcode project directory a node shell writes.
func ShellNativeDir(dir string, kind Kind) string {
	return shellNative(dir, kind)
}

// shellWorkflow reports whether the native project exists yet.
func shellWorkflow(kind Kind, nativeDir string) string {
	if nativeDir == "" {
		return WorkflowShellMissing
	}
	return WorkflowShellIOS
}

func hasAnyFile(dir string, names []string) bool {
	for _, name := range names {
		if hasFile(dir, name) {
			return true
		}
	}
	return false
}

// capacitorIOSPath returns the ios directory Capacitor writes, default ios.
func capacitorIOSPath(dir string) string {
	data, err := os.ReadFile(filepath.Join(dir, "capacitor.config.json"))
	if err != nil {
		return "ios"
	}
	var config struct {
		IOS struct {
			Path string `json:"path"`
		} `json:"ios"`
	}
	if json.Unmarshal(data, &config) != nil || config.IOS.Path == "" {
		return "ios"
	}
	return config.IOS.Path
}

func shellLabel(kind Kind, ionic bool) string {
	if kind == Capacitor && ionic {
		return "Ionic"
	}
	return LabelFor(kind)
}

func existingDir(path string) string {
	if path == "" {
		return ""
	}
	if info, err := os.Stat(path); err == nil && info.IsDir() {
		return path
	}
	return ""
}
