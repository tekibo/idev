package cli

import "github.com/tekibo/idev/internal/manager"

// XCArchive builds a project through the generic Xcode arm when the arguments
// name one, otherwise it packages a built .app and its dSYMs as an .xcarchive.
func XCArchive(args []string) int {
	app := manager.New()
	if manager.IsXcodeArchiveRequest(args) {
		command, err := app.XcodeArchiveCommand(args)
		return runUpstream("xcarchive", app, command, err)
	}
	command, err := app.XCArchiveCommand(args)
	return runUpstream("xcarchive", app, command, err)
}

// ShipMac builds, signs, and optionally notarizes a macOS .app.
func ShipMac(args []string) int {
	manager := manager.New()
	command, err := manager.ShipMacCommand(args)
	return runUpstream("ship-mac", manager, command, err)
}

// SimctlRemote builds a simulator app and drives a remote Mac simulator.
func SimctlRemote(args []string) int {
	manager := manager.New()
	command, err := manager.SimctlRemoteCommand(args)
	return runUpstream("simctl-remote", manager, command, err)
}

// Tomacco registers the optional Tomacco frontend.
func Tomacco(args []string) int {
	manager := manager.New()
	command, err := manager.TomaccoCommand(args)
	return runUpstream("tomacco", manager, command, err)
}
