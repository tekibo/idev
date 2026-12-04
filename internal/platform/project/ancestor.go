package project

import "path/filepath"

// DetectNodeAncestor returns the React Native or Expo project containing dir.
// The generic xcode arm uses it to refuse a project it must not build.
func DetectNodeAncestor(dir string) (Info, bool) {
	abs, err := filepath.Abs(dir)
	if err == nil {
		dir = abs
	}
	for {
		if info, ok := inspectNode(dir, dir); ok && (info.Kind == ReactNative || info.Kind == Expo) {
			return info, true
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return Info{}, false
		}
		dir = parent
	}
}
