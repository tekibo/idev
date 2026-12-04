package host

import (
	"os"
	"path/filepath"
	"strings"
)

// probeEnv keeps host tool probes read-only: tool config/home writes go to a
// private probe directory under $IDEV_HOME instead of the user's home.
func probeEnv(home string) []string {
	root := filepath.Join(home, "cache", "host-probe")
	_ = os.MkdirAll(root, 0755)
	overrides := map[string]string{
		"HOME":                        root,
		"XDG_CONFIG_HOME":             filepath.Join(root, "config"),
		"XDG_CACHE_HOME":              filepath.Join(root, "cache"),
		"XDG_DATA_HOME":               filepath.Join(root, "data"),
		"DOTNET_CLI_HOME":             filepath.Join(root, "dotnet"),
		"DOTNET_CLI_TELEMETRY_OPTOUT": "1",
		"DOTNET_NOLOGO":               "1",
	}
	env := os.Environ()
	filtered := env[:0]
	for _, entry := range env {
		key, _, _ := strings.Cut(entry, "=")
		if _, replace := overrides[key]; !replace {
			filtered = append(filtered, entry)
		}
	}
	for key, value := range overrides {
		filtered = append(filtered, key+"="+value)
	}
	return filtered
}
