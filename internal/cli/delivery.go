package cli

import "github.com/tekibo/idev/internal/manager"

// XCArchive packages a built .app and its dSYMs as an .xcarchive.
func XCArchive(args []string) int {
	manager := manager.New()
	command, err := manager.XCArchiveCommand(args)
	return runUpstream("xcarchive", manager, command, err)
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
