package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"github.com/tekibo/idev/internal/manager"
)

// Runtime reports or runs the private native runtime.
func Runtime(args []string) int {
	if len(args) == 0 || args[0] == "-h" || args[0] == "--help" {
		fmt.Println("Usage: idev runtime <status|usbmuxd> [options]")
		return 0
	}
	switch args[0] {
	case "status":
		return runtimeStatus(args[1:])
	case "usbmuxd":
		return runtimeUsbmuxd(args[1:])
	default:
		fmt.Fprintf(os.Stderr, "idev runtime: unknown command %q\n", args[0])
		return 2
	}
}

func runtimeStatus(args []string) int {
	m := manager.New()
	status := m.RuntimeStatus()
	if len(args) > 0 && args[0] == "--json" {
		data, err := json.MarshalIndent(status, "", "  ")
		if err != nil {
			fmt.Fprintf(os.Stderr, "idev runtime: %v\n", err)
			return 2
		}
		fmt.Println(string(data))
		if !status.Installed {
			return 1
		}
		return 0
	}
	if !status.Installed {
		fmt.Fprintf(os.Stderr, "idev runtime: not installed at %s; run idev setup --runtime\n", status.Root)
		return 1
	}
	fmt.Printf("Runtime: %s %s\n", status.Base, status.Arch)
	fmt.Printf("Root:    %s\n", status.Root)
	fmt.Printf("Loader:  %s\n", status.Loader)
	printRuntimeSocket(status)
	for _, component := range status.Components {
		state := "missing"
		if component.Installed {
			state = "ok"
		}
		fmt.Printf("%-18s %-24s %s\n", component.Name, state, component.Version)
	}
	return 0
}

func printRuntimeSocket(status manager.RuntimeStatus) {
	switch {
	case status.HostSocket:
		fmt.Println("Socket:  host /var/run/usbmuxd")
	case status.Socket != "":
		fmt.Printf("Socket:  private %s\n", status.Socket)
	default:
		fmt.Println("Socket:  none; run idev runtime usbmuxd")
	}
}

func runtimeUsbmuxd(args []string) int {
	socket := ""
	for index := 0; index < len(args); index++ {
		switch args[index] {
		case "--socket":
			if index+1 >= len(args) {
				fmt.Fprintln(os.Stderr, "idev runtime usbmuxd: --socket needs a path")
				return 2
			}
			socket = args[index+1]
			index++
		case "-h", "--help":
			fmt.Println("Usage: idev runtime usbmuxd [--socket PATH]")
			return 0
		default:
			fmt.Fprintf(os.Stderr, "idev runtime usbmuxd: unknown option %q\n", args[index])
			return 2
		}
	}
	m := manager.New()
	if err := m.RunUsbmuxd(context.Background(), socket, os.Stdout, os.Stderr); err != nil {
		fmt.Fprintf(os.Stderr, "idev runtime usbmuxd: %v\n", err)
		return 1
	}
	return 0
}
