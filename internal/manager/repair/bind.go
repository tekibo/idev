package repair

import (
	"strings"
)

// bindPlan prints the host-admin fallback for a tool that hardcodes the old
// root. idev never runs these commands and never elevates privileges.
func bindPlan(home string, oldRoots []string) []string {
	commands := []string{}
	for _, old := range oldRoots {
		commands = append(commands,
			"mkdir -p "+shellQuote(old),
			"mount --bind "+shellQuote(home)+" "+shellQuote(old),
		)
	}
	return commands
}

func shellQuote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", `'\''`) + "'"
}
