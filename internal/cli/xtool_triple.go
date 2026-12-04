package cli

import "strings"

// multiPlatformTriple reports a tvOS, watchOS or visionOS target.
func multiPlatformTriple(args []string) bool {
	for index, arg := range args {
		triple := ""
		if arg == "--triple" && index+1 < len(args) {
			triple = args[index+1]
		}
		if strings.HasPrefix(arg, "--triple=") {
			triple = strings.TrimPrefix(arg, "--triple=")
		}
		for _, prefix := range []string{
			"arm64-apple-tvos", "x86_64-apple-tvos",
			"arm64_32-apple-watchos", "arm64-apple-watchos", "x86_64-apple-watchos",
			"arm64-apple-xros", "x86_64-apple-xros",
		} {
			if triple != "" && strings.HasPrefix(triple, prefix) {
				return true
			}
		}
	}
	return false
}
