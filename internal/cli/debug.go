package cli

import (
	helptree "github.com/tekibo/idev/internal/cli/help"
	"github.com/tekibo/idev/internal/manager"
)

// IPSSymbolicate runs the crash report symbolication helper.
func IPSSymbolicate(args []string) int {
	if upstreamHelp(args) {
		return helptree.Show([]string{"ips-symbolicate"}, JSON)
	}
	manager := manager.New()
	command, err := manager.IPSSymbolicateCommand(args)
	return runUpstream("ips-symbolicate", manager, command, err)
}

// TailnetTunnel runs the RemotePairing tailnet tunnel helper.
func TailnetTunnel(args []string) int {
	if upstreamHelp(args) {
		return helptree.Show([]string{"tailnet-tunnel"}, JSON)
	}
	manager := manager.New()
	command, err := manager.TailnetTunnelCommand(args)
	return runUpstream("tailnet-tunnel", manager, command, err)
}
