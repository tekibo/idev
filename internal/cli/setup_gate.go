package cli

// setupBody wraps the setup command with the auth preservation gate.
func setupBody(args []string) int {
	if hasHelp(args) || hasDryRun(args) {
		return setupCommand(args)
	}
	if code := authPreflight("idev setup", true); code != 0 {
		return code
	}
	code := setupCommand(args)
	if code != 0 {
		return code
	}
	return authPostVerify("idev setup")
}
