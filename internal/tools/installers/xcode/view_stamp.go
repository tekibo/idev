package xcode

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/tekibo/idev/internal/platform/config"
)

type viewStamp struct {
	Recipe     int    `json:"recipe"`
	Source     string `json:"source"`
	SDKVersion string `json:"sdk_version,omitempty"`
	Info       string `json:"info,omitempty"`
	Version    string `json:"version,omitempty"`
}

const viewRecipe = 1

func stampFor(cfg config.Config, source string) viewStamp {
	stamp := viewStamp{Recipe: viewRecipe, Source: source}
	if data, err := os.ReadFile(filepath.Join(source, "darwin-sdk-version.txt")); err == nil {
		stamp.SDKVersion = string(data)
	}
	stamp.Info = fileState(filepath.Join(source, "info.json"))
	for _, candidate := range []string{
		filepath.Join(source, "Xcode.app", "Contents", "version.plist"),
		filepath.Join(source, "version.plist"),
	} {
		if state := fileState(candidate); state != "" {
			stamp.Version = state
			break
		}
	}
	return stamp
}

func fileState(path string) string {
	info, err := os.Stat(path)
	if err != nil {
		return ""
	}
	return fmt.Sprintf("%d/%d", info.Size(), info.ModTime().UnixNano())
}

func viewCurrent(cfg config.Config, spec Spec, want viewStamp) bool {
	data, err := os.ReadFile(spec.SDKStamp)
	if err != nil {
		return false
	}
	var have viewStamp
	if json.Unmarshal(data, &have) != nil || have != want {
		return false
	}
	for _, path := range []string{
		filepath.Join(spec.SDKView, "info.json"),
		filepath.Join(spec.SDKView, "Developer", "usr", "bin", "xcodebuild"),
	} {
		if !config.IsFile(path) {
			return false
		}
	}
	if want.Version != "" && !config.IsFile(filepath.Join(spec.SDKView, "version.plist")) {
		return false
	}
	return true
}

func writeStamp(path string, stamp viewStamp) error {
	data, err := json.MarshalIndent(stamp, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}

func samePath(left, right string) bool {
	leftAbs, err := filepath.Abs(left)
	if err != nil {
		return false
	}
	rightAbs, err := filepath.Abs(right)
	if err != nil {
		return false
	}
	return filepath.Clean(leftAbs) == filepath.Clean(rightAbs)
}
