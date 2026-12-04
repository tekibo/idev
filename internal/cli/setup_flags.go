package cli

import (
	"fmt"
	"os"
)

const setupUsage = "Usage: idev setup [--flow <name>] [--nativescript] [--no-expo] [--force] [--private] [--install-self] [--base] [--runtime] [--swift] [--node] [--xtool] [--multi-platform] [--source] [--apple-tools] [--python] [--pymobile] [--cocoapods] [--payloads] [--rcodesign] [--ipsw] [--swift-build] [--xcode] [--xcode-tools] [--dotnet] [--rust] [--games] [--shells] [--dry-run]"

type setupOptions struct {
	force          bool
	installSelf    bool
	swiftOnly      bool
	xtoolOnly      bool
	multiPlatform  bool
	xtoolSource    bool
	runtimeOnly    bool
	appleToolsOnly bool
	pythonOnly     bool
	pymobileOnly   bool
	cocoapodsOnly  bool
	payloadsOnly   bool
	baseOnly       bool
	asJSON         bool
	dryRun         bool
	private        bool
	b8             []string
}

func parseSetupOptions(args []string) (setupOptions, bool, error) {
	options := setupOptions{}
	for _, arg := range args {
		switch arg {
		case "-f", "--force":
			options.force = true
		case "--install-self":
			options.installSelf = true
		case "--swift":
			options.swiftOnly = true
		case "--xtool":
			options.xtoolOnly = true
		case "--multi-platform":
			options.multiPlatform = true
			options.xtoolOnly = true
		case "--source":
			options.xtoolSource = true
		case "--runtime":
			options.runtimeOnly = true
		case "--apple-tools":
			options.appleToolsOnly = true
		case "--python":
			options.pythonOnly = true
		case "--pymobile":
			options.pymobileOnly = true
		case "--cocoapods":
			options.cocoapodsOnly = true
		case "--payloads":
			options.payloadsOnly = true
		case "--base":
			options.baseOnly = true
		case "--rcodesign", "--ipsw", "--swift-build", "--node", "--xcode", "--xcode-tools", "--dotnet", "--rust", "--games", "--shells":
			options.b8 = append(options.b8, arg)
		case "--dry-run":
			options.dryRun = true
		case "--private":
			options.private = true
			_ = os.Setenv("IDEV_PRIVATE", "1")
		case "--json":
			options.asJSON = true
		case "-h", "--help":
			return options, true, nil
		default:
			return options, false, fmt.Errorf("unknown option %q", arg)
		}
	}
	if options.xtoolSource && !options.xtoolOnly && !options.baseOnly {
		return options, false, fmt.Errorf("--source requires --xtool or --base")
	}
	return options, false, nil
}
