package help

func buildCommands() []*Command {
	commands := []*Command{
		buildCommand(),
		xcodeBuildCommand(),
		expoCommand(),
		rnCommand(),
		iosCommand(),
		startCommand(),
	}
	return append(commands, nativeCommands()...)
}
