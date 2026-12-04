package help

func tvosCommand() *Command {
	return &Command{
		Name:    "tvos",
		Group:   "Devices",
		Summary: "Install and launch Apple TV apps over a userspace tunnel.",
		Usage:   "idev tvos <pair|install|launch|status> [options]",
		Description: "The default transport is pymobiledevice3's in-process userspace RemotePairing tunnel " +
			"(--remotepairing): no TUN device, no root, and no daemon. --tunnel connects to an existing " +
			"tunneld instead (UDID@HOST:PORT for a remote one). A privileged kernel tunneld is an explicit " +
			"manual exception documented in docs/TVOS.md; idev never starts it. iOS wireless installs are out of scope.",
		Env: []Env{
			{Name: "IDEV_TUNNELD", Description: "Shared tunneld endpoint probed by status. Default: 127.0.0.1:49151."},
		},
		Children: []*Command{
			{
				Name:    "pair",
				Summary: "Pair over the network with an Apple TV and write a RemotePairing record.",
				Usage:   "idev tvos pair [--name NAME] [--udid ID]",
				Options: []Option{
					opt("--name NAME", "Only pair with the device advertising this name."),
					opt("--udid ID", "Only pair with this RemotePairing identifier."),
				},
				Examples: []Example{
					example("Pair the Apple TV on the local network", "idev tvos pair"),
				},
			},
			{
				Name:    "install",
				Summary: "Install a signed tvOS app and launch it over a tunnel.",
				Usage:   "idev tvos install --bundle <app> --bundle-id <id> [--udid ID|--tunnel SPEC] [--dev-server-url URL]",
				Options: []Option{
					req("--bundle PATH", "Signed .app or .ipa for Apple TV."),
					req("--bundle-id ID", "Bundle identifier to launch."),
					opt("--udid ID", "RemotePairing record identifier (remote_<id>.plist), not the hardware UDID."),
					opt("--pairing-id ID", "Alias for --udid."),
					opt("--tunnel SPEC", "Use an existing tunneld: UDID or UDID@HOST:PORT."),
					opt("--dev-server-url URL", "Initial dev-server URL for a dev client."),
				},
				Examples: []Example{
					example("Install over the userspace tunnel", "idev tvos install --bundle App.app --bundle-id com.example.app"),
					example("Install through an existing tunneld", "idev tvos install --bundle App.app --bundle-id com.example.app --tunnel ID@build-host:49151"),
				},
			},
			{
				Name:    "launch",
				Summary: "Launch an installed app over a tunnel.",
				Usage:   "idev tvos launch --bundle-id <id> [--udid ID|--tunnel SPEC]",
				Options: []Option{
					req("--bundle-id ID", "Installed bundle identifier."),
					opt("--udid ID", "RemotePairing record identifier."),
					opt("--tunnel SPEC", "Use an existing tunneld: UDID or UDID@HOST:PORT."),
				},
			},
			{
				Name:    "status",
				Summary: "Report the userspace transport, tunneld and reachable devices.",
				Usage:   "idev tvos status [--json] [--no-browse]",
				Options: []Option{
					opt("--json", "Emit the tunnel status as JSON."),
					opt("--no-browse", "Skip the RemotePairing bonjour browse."),
				},
			},
		},
	}
}
