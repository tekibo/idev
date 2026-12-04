package help

func runtimeCommand() *Command {
	return &Command{
		Name:    "runtime",
		Group:   "System",
		Summary: "Report the private native runtime and run its usbmuxd.",
		Usage:   "idev runtime <status|usbmuxd> [options]",
		Children: []*Command{
			{Name: "status", Summary: "Report each private runtime component.", Usage: "idev runtime status [--json]", Options: []Option{
				opt("--json", "Emit the runtime report as JSON."),
			}},
			{Name: "usbmuxd", Summary: "Run the private usbmuxd in the foreground.", Usage: "idev runtime usbmuxd [--socket PATH]", Options: []Option{
				opt("--socket PATH", "UNIX socket path. Default: $IDEV_HOME/run/usbmuxd.sock."),
			}},
		},
	}
}
