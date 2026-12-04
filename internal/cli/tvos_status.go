package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/tekibo/idev/internal/manager"
)

func tvosStatus(args []string) int {
	asJSON, browse := false, true
	for _, arg := range args {
		switch arg {
		case "--json":
			asJSON = true
		case "--no-browse":
			browse = false
		case "-h", "--help":
			return 0
		default:
			fmt.Fprintf(os.Stderr, "idev tvos status: unknown option %q\n", arg)
			return 2
		}
	}
	app := manager.New()
	status := app.TunnelStatus(browse)
	if asJSON || JSON {
		output, err := json.MarshalIndent(status, "", "  ")
		if err != nil {
			fmt.Fprintf(os.Stderr, "idev tvos status: %v\n", err)
			return 2
		}
		fmt.Println(string(output))
	} else {
		printTunnelStatus(status)
	}
	if status.Error != "" {
		return 1
	}
	return 0
}

func printTunnelStatus(status manager.TunnelStatus) {
	version := ""
	if status.Version != "" {
		version = " (" + status.Version + ")"
	}
	fmt.Printf("pymobiledevice3: %s%s\n", status.Pymobile, version)
	if status.Error != "" {
		fmt.Printf("transport:       unavailable: %s\n", status.Error)
		return
	}
	userspace := "missing"
	if status.Userspace {
		userspace = "available (--remotepairing, no root)"
	}
	fmt.Printf("userspace:       %s\n", userspace)
	fmt.Printf("tunneld:         %s (%s)\n", status.Tunneld, reachable(status.TunneldReachable))
	fmt.Printf("pairing records: %d\n", status.PairingRecords)
	if len(status.PairingIDs) > 0 {
		fmt.Printf("pairing ids:     %s\n", strings.Join(status.PairingIDs, ", "))
	}
	switch {
	case status.BrowseError != "":
		fmt.Printf("devices:         browse failed: %s\n", status.BrowseError)
	case status.DeviceReachable:
		fmt.Printf("devices:         %s\n", strings.Join(status.Devices, ", "))
	default:
		fmt.Println("devices:         none reachable on the local network")
	}
}

func reachable(ok bool) string {
	if ok {
		return "reachable"
	}
	return "not reachable; optional"
}
