package help

func buildCommands() []*Command {
	commands := []*Command{
		buildCommand(),
		xcodeBuildCommand(),
		xcbuildCommand(),
		expoCommand(),
		rnCommand(),
		iosCommand(),
		startCommand(),
	}
	return append(commands, nativeCommands()...)
}
