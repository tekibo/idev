package rust

import "strings"

func missingTargets(required, installed []string) []string {
	have := map[string]bool{}
	for _, target := range installed {
		have[target] = true
	}
	missing := []string{}
	for _, target := range required {
		if !have[target] {
			missing = append(missing, target)
		}
	}
	return missing
}

func firstLine(text string) string {
	line, _, _ := strings.Cut(strings.TrimSpace(text), "\n")
	return strings.TrimSpace(line)
}
