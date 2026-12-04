package config

import (
	"sort"
	"strings"
)

// EnvApply overlays key=value entries on one environment slice. A nil overlay
// returns the slice unchanged so existing commands keep their exact env.
func EnvApply(env []string, overrides map[string]string) []string {
	if len(overrides) == 0 {
		return env
	}
	filtered := make([]string, 0, len(env)+len(overrides))
	for _, entry := range env {
		key, _, _ := strings.Cut(entry, "=")
		if _, replace := overrides[key]; !replace {
			filtered = append(filtered, entry)
		}
	}
	keys := make([]string, 0, len(overrides))
	for key := range overrides {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		filtered = append(filtered, key+"="+overrides[key])
	}
	return filtered
}
