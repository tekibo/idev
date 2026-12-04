package cli

// setupBody wraps the setup command with the auth preservation gate.
func setupBody(args []string) int {
	if hasHelp(args) || hasDryRun(args) {
		return setupCommand(args)
	}
	code := setupCommand(args)
	if code != 0 {
		return code
	}
	return authPostVerify("idev setup")
}

func setupAuthPreflight(dryRun bool) int {
	if dryRun {
		return 0
	}
	if !requireHostFloor() {
		return 1
	}
	return authPreflight("idev setup", true)
}
