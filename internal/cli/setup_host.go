package cli

import (
	"fmt"
	"os"

	"github.com/tekibo/idev/internal/manager"
)

// requireHostFloor stops setup before any write when the host is below the
// floor. It names the missing item and never offers a package command.
func requireHostFloor() bool {
	floor := manager.New().HostFloor()
	if floor.OK {
		return true
	}
	fmt.Fprintln(os.Stderr, "idev setup: host floor is incomplete")
	for _, check := range floor.Checks {
		if check.OK() {
			continue
		}
		fmt.Fprintf(os.Stderr, "  %s: %s\n", check.ID, check.Detail)
	}
	fmt.Fprintln(os.Stderr, "The host must provide these; idev setup writes only under $IDEV_HOME.")
	return false
}
