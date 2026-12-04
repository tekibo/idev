package help

func buildCommands() []*Command {
	commands := []*Command{
		buildCommand(),
		xcodeBuildCommand(),
		xcbuildCommand(),
		xcframeworkCommand(),
		expoCommand(),
		rnCommand(),
		iosCommand(),
		startCommand(),
	}
	return append(commands, nativeCommands()...)
}
