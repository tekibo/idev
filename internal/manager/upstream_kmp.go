package manager

// KMPCommand returns the Kotlin Multiplatform framework or app command in the
// Swift Build environment: DEVELOPER_DIR would make ship.sh's SwiftPM backend
// register the SDK platforms twice.
func (a *App) KMPCommand(args []string) (UpstreamCommand, error) {
	script := "build-framework.sh"
	if len(args) > 0 && args[0] == "build-app" {
		script, args = "build-app.sh", args[1:]
	}
	command, err := a.scriptCommand(a.Config.Path("kmp", script), args,
		"run idev setup --flow kmp")
	if err != nil {
		return command, err
	}
	command.Env = a.Config.SwiftBuildEnv()
	return command, nil
}
