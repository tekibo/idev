package cli

import (
	"fmt"
	"os"

	helptree "github.com/tekibo/idev/internal/cli/help"
)

// dispatchExtra runs the remaining parsed commands.
func dispatchExtra(args []string) int {
	switch args[0] {
	case "flutter":
		return Flutter(args[1:])
	case "dotnet":
		return Dotnet(args[1:])
	case "rust":
		return Rust(args[1:])
	case "nativescript":
		return Nativescript(args[1:])
	case "capacitor":
		return Capacitor(args[1:])
	case "ionic":
		return Ionic(args[1:])
	case "cordova":
		return Cordova(args[1:])
	case "kmp":
		return KMP(args[1:])
	case "godot":
		return Godot(args[1:])
	case "unity":
		return Unity(args[1:])
	case "host-manifests":
		return HostManifests(args[1:])
	case "simview":
		return SimView(args[1:])
	case "machoload":
		return MachoLoad(args[1:])
	case "compile-app-icon":
		return CompileAppIcon(args[1:])
	case "ips-symbolicate":
		return IPSSymbolicate(args[1:])
	case "tailnet-tunnel":
		return TailnetTunnel(args[1:])
	case "tvos":
		return Tvos(args[1:])
	case "xcodeproj2xtool":
		return XcodeProject(args[1:])
	case "asc":
		return Asc(args[1:])
	case "provision-dev":
		return ProvisionDev(args[1:])
	case "sign-dev":
		return SignDev(args[1:])
	case "sdk-free":
		return SDKFree(args[1:])
	case "project":
		return Project(args[1:])
	case "uninstall":
		return Uninstall(args[1:])
	case "repair":
		return Repair(args[1:])
	default:
		fmt.Fprintf(os.Stderr, "idev: unknown command %q\n\n", args[0])
		helptree.Show(nil, JSON)
		return 2
	}
}
