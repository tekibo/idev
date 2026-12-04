package cli

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/tekibo/idev/internal/manager"
)

// System reports the host floor.
func System(args []string) int {
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "Usage: idev system plan [--json]")
		return 2
	}
	switch args[0] {
	case "plan":
		return systemPlan(args[1:])
	case "-h", "--help":
		fmt.Println("Usage: idev system plan [--json]")
		return 0
	default:
		fmt.Fprintf(os.Stderr, "idev system: unknown command %q\n", args[0])
		return 2
	}
}

func systemPlan(args []string) int {
	asJSON := false
	for _, arg := range args {
		switch arg {
		case "--json":
			asJSON = true
		case "-h", "--help":
			fmt.Println("Usage: idev system plan [--json]")
			return 0
		default:
			fmt.Fprintf(os.Stderr, "idev system: unknown option %q\n", arg)
			return 2
		}
	}
	floor := manager.New().HostFloor()
	if asJSON {
		data, err := json.MarshalIndent(floor, "", "  ")
		if err != nil {
			fmt.Fprintf(os.Stderr, "idev system: %v\n", err)
			return 2
		}
		fmt.Println(string(data))
		if !floor.OK {
			return 1
		}
		return 0
	}
	printHostFloor(floor)
	if !floor.OK {
		return 1
	}
	return 0
}

func printHostFloor(floor manager.HostFloor) {
	fmt.Printf("host:   %s\n", floor.Host)
	fmt.Printf("distro: %s\n", floor.Distro)
	if floor.OK {
		fmt.Println("floor:  ok")
	} else {
		fmt.Println("floor:  incomplete")
	}
	for _, check := range floor.Checks {
		status := "ok"
		if !check.OK() {
			status = "missing"
		}
		fmt.Printf("  %-7s %s", status, check.ID)
		if check.Detail != "" {
			fmt.Printf(": %s", check.Detail)
		}
		fmt.Println()
	}
	if !floor.OK {
		fmt.Println("\nThe host floor is a host requirement, not an idev setup step.")
	}
}
