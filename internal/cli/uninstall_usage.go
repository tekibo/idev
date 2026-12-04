package cli

import (
	"fmt"
	"os"
	"strings"
)

// uninstallUsage prints one usage error.
func uninstallUsage(message string) int {
	fmt.Fprintf(os.Stderr, "idev uninstall: %s\n", message)
	fmt.Fprintln(os.Stderr, "Usage: idev uninstall [--dry-run|--latest] [--json] [--keep <id>]... [--purge-auth] [--confirm PHRASE]")
	return 2
}

// uninstallConfirm returns the exact phrase for the requested uninstall mode.
func uninstallConfirm(purgeAuth bool) string {
	if purgeAuth {
		return "remove idev and auth"
	}
	return "remove idev"
}

// splitKeep parses one comma-separated keep value.
func splitKeep(value string) []string {
	keep := []string{}
	for _, part := range strings.Split(value, ",") {
		part = strings.TrimSpace(part)
		if part != "" {
			keep = append(keep, part)
		}
	}
	return keep
}
