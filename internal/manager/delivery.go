package manager

import (
	"fmt"

	proj "github.com/tekibo/idev/internal/platform/project"
)

// ShipCommand returns the xtool ship script command. The protected RN and Expo
// arms never route through the generic ship path; their own engines ship.
func (a *App) ShipCommand(args []string, extraEnv map[string]string) (UpstreamCommand, error) {
	switch a.ProjectType() {
	case proj.ReactNative:
		return UpstreamCommand{}, fmt.Errorf(
			"React Native project: ship through idev rn; the generic idev ship path is xtool-only")
	case proj.Expo:
		return UpstreamCommand{}, fmt.Errorf(
			"Expo project: ship through idev expo; the generic idev ship path is xtool-only")
	}
	command, err := a.scriptCommand(a.Config.Path("apple-tools", "ship.sh"), args,
		"run idev setup --apple-tools")
	if err != nil {
		return UpstreamCommand{}, err
	}
	command.Env = a.Config.SwiftBuildEnvWith(extraEnv)
	return command, nil
}

// XCArchiveCommand returns the standard .xcarchive packager.
func (a *App) XCArchiveCommand(args []string) (UpstreamCommand, error) {
	return a.pythonTool("xcarchive", args)
}

// ShipMacCommand returns the macOS bundle and notarization script.
func (a *App) ShipMacCommand(args []string) (UpstreamCommand, error) {
	return a.scriptCommand(a.Config.Path("apple-tools", "ship-mac.sh"), args,
		"run idev setup --apple-tools")
}

// SimctlRemoteCommand returns the remote-simulator script.
func (a *App) SimctlRemoteCommand(args []string) (UpstreamCommand, error) {
	return a.scriptCommand(a.Config.Path("apple-tools", "tools", "simctl-remote.sh"), args,
		"run idev setup --apple-tools")
}

// TomaccoCommand returns the optional Tomacco frontend registration.
func (a *App) TomaccoCommand(args []string) (UpstreamCommand, error) {
	return a.pythonTool("tomacco-frontend.py", args)
}
