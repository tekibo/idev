package cli

import (
	"fmt"

	"github.com/tekibo/idev/internal/manager"
)

// Version prints the CLI version.
func Version() int {
	fmt.Printf("idev %s\n", manager.New().Version())
	return 0
}
