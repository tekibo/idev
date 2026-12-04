package config

import (
	"os"
	"path/filepath"
	"strings"
)

// SDKRequiredPlatforms are the platforms a full multi-platform SDK ships.
var SDKRequiredPlatforms = []string{
	"iPhoneOS", "MacOSX", "AppleTVOS", "WatchOS", "XROS",
	"iPhoneSimulator", "AppleTVSimulator", "WatchSimulator", "XRSimulator",
}

// SDKStamp returns the stamp in the registered Darwin SDK bundle.
func (c Config) SDKStamp() string {
	return SDKStampAt(c.SDKRoot())
}

// SDKStampAt returns the stamp in one Darwin SDK bundle.
func SDKStampAt(root string) string {
	if root == "" {
		return ""
	}
	data, err := os.ReadFile(filepath.Join(root, "darwin-sdk-version.txt"))
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(data))
}

// SDKPlatforms lists the platform names in the registered Darwin SDK.
func (c Config) SDKPlatforms() []string {
	return SDKPlatformsAt(c.SDKRoot())
}

// SDKPlatformsAt lists the platform names in one Darwin SDK bundle.
func SDKPlatformsAt(root string) []string {
	if root == "" {
		return nil
	}
	entries, err := os.ReadDir(filepath.Join(root, "Developer", "Platforms"))
	if err != nil {
		return nil
	}
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() && strings.HasSuffix(entry.Name(), ".platform") {
			names = append(names, strings.TrimSuffix(entry.Name(), ".platform"))
		}
	}
	return names
}

// SDKMissingPlatforms lists the required platforms the SDK does not ship.
func (c Config) SDKMissingPlatforms() []string {
	return MissingPlatforms(c.SDKPlatforms())
}

// MissingPlatforms lists the required platforms absent from present.
func MissingPlatforms(present []string) []string {
	missing := make([]string, 0, len(SDKRequiredPlatforms))
	for _, want := range SDKRequiredPlatforms {
		if !contains(present, want) {
			missing = append(missing, want)
		}
	}
	return missing
}

// SDKMultiPlatformCurrent reports the multi-platform stamp and every platform.
func (c Config) SDKMultiPlatformCurrent() bool {
	if c.SDKRoot() == "" {
		return false
	}
	return c.SDKStamp() == c.MultiPlatform().SDKStamp && len(c.SDKMissingPlatforms()) == 0
}

// SDKPlatformPath returns one platform's Developer directory.
func (c Config) SDKPlatformPath(platform string) string {
	root := c.SDKRoot()
	if root == "" {
		return ""
	}
	return filepath.Join(root, "Developer", "Platforms", platform+".platform", "Developer")
}

func contains(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}
