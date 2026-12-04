package help

func buildCommands() []*Command {
	commands := []*Command{
		buildCommand(),
		expoCommand(),
		rnCommand(),
		iosCommand(),
		startCommand(),
	}
	return append(commands, nativeCommands()...)
}
