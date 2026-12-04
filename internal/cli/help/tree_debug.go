package help

func deviceRunCommand() *Command {
	return &Command{
		Name:    "device-run",
		Group:   "Devices",
		Summary: "Build, install, launch, debug and symbolicate an xtool app on a device.",
		Usage:   "idev device-run [--lldb|--attach] [--console [SECONDS]] [--symbolicate [DIR]] [args...]",
		Description: "The default USB path and --lldb's userspace tunnel need no root. LLDB runs " +
			"from a cached shadow toolchain, so Swift p, po and expression work against the " +
			"iPhoneOS SDK; LLDB_PLAIN=1 keeps the toolchain lldb and frame variable only. " +
			"--over-tailnet is the explicit privileged TUN exception; the privileged " +
			"kernel-tunnel flag is documented in docs/DEVICE-RUN.md. Console and symbolicate " +
			"need the RSD address of --rsd or --over-tailnet. See docs/DEVICE-RUN.md and " +
			"docs/OVER-TAILNET.md for the measured limits.",
		Options: []Option{
			opt("--lldb", "Start a userspace LLDB session with Swift expressions."),
			opt("--attach", "Attach to the installed app; implies --lldb and skips build/install."),
			opt("--console [SECONDS]", "Stream the app's output, then report and stop it."),
			opt("--symbolicate [DIR]", "Pull crash reports and resolve them with the app's binaries."),
			opt("--rsd HOST PORT PKG", "Install and launch a signed package over an existing RSD address."),
			opt("--over-tailnet HOST PKG", "Install and launch over a Tailscale RemotePairing tunnel (needs root)."),
			opt("--network", "Try the mDNS wireless path; blocked for Linux hosts on iOS 26 and older."),
			opt("--udid UDID", "Select the device."),
		},
		Env: []Env{
			{Name: "LLDB_PLAIN", Description: "Set to 1 to skip the shadow toolchain and Swift expressions."},
			{Name: "LLDB_CMDS", Description: "Extra LLDB commands, one per line, after the attach."},
			{Name: "LLDB_LOAD_LEVEL", Description: "minimal (default) or complete symbol loading."},
			{Name: "LLDB_PYTHONHOME", Description: "CPython matching the lldb build, when the host lacks one."},
			{Name: "DDI_DIR", Description: "Existing personalized Developer Disk Image directory."},
		},
		Examples: []Example{
			example("Debug the app with Swift expressions", "idev device-run --lldb"),
			example("Watch the app's output for 30 seconds", "idev device-run --console 30"),
			example("Launch over RSD and symbolicate a crash", "idev device-run --rsd HOST PORT App.ipa --symbolicate"),
		},
	}
}

func ipsSymbolicateCommand() *Command {
	return &Command{
		Name:        "ips-symbolicate",
		Group:       "Tools",
		Summary:     "Resolve an iOS .ips crash report against local Mach-O binaries.",
		Usage:       "idev ips-symbolicate REPORT.ips [--binary PATH]...",
		Passthrough: true,
		Description: "Reads the modern JSON .ips form only. A frame resolves against a --binary " +
			"whose LC_UUID matches the image; pass the app executable and each framework. " +
			"Function symbols only: no dSYM, DWARF, source names or line numbers.",
		Options: []Option{
			req("REPORT.ips", "Crash report pulled from the device."),
			opt("--binary PATH", "Mach-O file to resolve frames against. Repeat per binary."),
		},
		Examples: []Example{
			example("Symbolicate one report", "idev ips-symbolicate crash.ips --binary Payload/App.app/App"),
		},
	}
}

func tailnetTunnelCommand() *Command {
	return &Command{
		Name:        "tailnet-tunnel",
		Group:       "Devices",
		Summary:     "Pair and open a RemotePairing tunnel to an iPhone over Tailscale.",
		Usage:       "idev tailnet-tunnel pair | idev tailnet-tunnel HOST [--port P] [--hold SECONDS] [--udid U]",
		Passthrough: true,
		Description: "pair runs over USB and needs no root. The tunnel needs a TUN device and " +
			"therefore host root: that is the explicit privileged exception, not the default " +
			"device path. iOS 27+, a Wi-Fi connection, Tailscale on the phone, and a " +
			"copied pairing record on every host. See docs/OVER-TAILNET.md.",
		Options: []Option{
			opt("pair", "Write a host-independent pairing record over USB."),
			req("HOST", "Phone's tailnet address, for example 100.x.y.z."),
			opt("--port P", "RemotePairing port. Default: scan 49152-49167."),
			def("--hold SECONDS", "Seconds to keep the tunnel open.", "3600"),
			opt("--udid UDID", "Pick one pairing record when several exist."),
		},
		Examples: []Example{
			example("Pair over USB once", "idev tailnet-tunnel pair"),
			example("Print an RSD address and hold the tunnel", "idev tailnet-tunnel 100.64.0.5 --hold 600"),
		},
	}
}
