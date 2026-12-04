package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/tekibo/idev/internal/manager"
)

func rustCheck(app *manager.App, asJSON bool) int {
	status := app.RustStatus()
	if asJSON {
		data, _ := json.MarshalIndent(status, "", "  ")
		fmt.Println(string(data))
	} else {
		if !status.Installed {
			fmt.Fprintf(os.Stderr, "rust: not installed; run idev rust setup\n")
		} else {
			fmt.Printf("rustc: %s\n", status.Version)
			fmt.Printf("targets: %s\n", strings.Join(status.Targets, ", "))
		}
	}
	if !status.Installed || len(status.Missing) > 0 {
		if !asJSON && len(status.Missing) > 0 {
			fmt.Fprintf(os.Stderr, "rust: missing targets: %s\n", strings.Join(status.Missing, ", "))
		}
		return 1
	}
	if err := app.RustCheck(); err != nil {
		fmt.Fprintf(os.Stderr, "idev rust setup --check: %v\n", err)
		return 1
	}
	if !asJSON {
		fmt.Println("link: simulator and device ok")
	}
	return 0
}
