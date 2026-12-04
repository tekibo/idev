package cli

import (
	"fmt"
	"os"

	"github.com/tekibo/idev/internal/manager"
)

type tvosOptions struct {
	bundle   string
	bundleID string
	udid     string
	tunnel   string
	devURL   string
}

func (o tvosOptions) transport() (manager.TunnelOptions, int) {
	if o.udid != "" && o.tunnel != "" {
		fmt.Fprintln(os.Stderr, "idev tvos: --udid (userspace) and --tunnel (existing tunneld) are mutually exclusive")
		return manager.TunnelOptions{}, 2
	}
	mode := manager.TunnelUserspace
	if o.tunnel != "" {
		mode = manager.TunnelTunneld
	}
	return manager.TunnelOptions{
		Mode:    mode,
		UDID:    o.udid,
		Tunneld: o.tunnel,
		DevURL:  o.devURL,
	}, -1
}

func parseTvosOptions(args []string, install bool) (tvosOptions, int) {
	opts := tvosOptions{}
	for index := 0; index < len(args); index++ {
		switch args[index] {
		case "--bundle":
			index++
			if index >= len(args) {
				return opts, tvosUsage("--bundle needs a path")
			}
			opts.bundle = args[index]
		case "--bundle-id":
			index++
			if index >= len(args) {
				return opts, tvosUsage("--bundle-id needs an identifier")
			}
			opts.bundleID = args[index]
		case "--udid", "--pairing-id":
			index++
			if index >= len(args) {
				return opts, tvosUsage(args[index-1] + " needs an identifier")
			}
			opts.udid = args[index]
		case "--tunnel":
			index++
			if index >= len(args) {
				return opts, tvosUsage("--tunnel needs UDID or UDID@HOST:PORT")
			}
			opts.tunnel = args[index]
		case "--dev-server-url":
			index++
			if index >= len(args) || !install {
				return opts, tvosUsage("--dev-server-url needs a URL and applies to install")
			}
			opts.devURL = args[index]
		case "-h", "--help":
			return opts, 0
		default:
			return opts, tvosUsage("unknown option " + args[index])
		}
	}
	return opts, -1
}

func tvosUsage(message string) int {
	fmt.Fprintf(os.Stderr, "idev tvos: %s\n", message)
	return 2
}
