package host

import (
	"strings"

	"github.com/tekibo/idev/internal/platform/execx"
)

func rustProvider(runner execx.Runner, tools map[string]Tool, home string) Provider {
	if !tools["rustc"].Adequate || !tools["cargo"].Adequate {
		return Provider{Source: SourcePrivate, Detail: "private Rust fallback; a host rustup/cargo with aarch64-apple-ios and aarch64-apple-ios-sim would avoid the download"}
	}
	for _, target := range []string{"aarch64-apple-ios", "aarch64-apple-ios-sim"} {
		if err := runner.Run(execx.Command{
			Name: tools["rustc"].Path,
			Args: []string{"--print", "target-libdir", "--target", target}, Env: probeEnv(home),
		}); err != nil {
			return Provider{Source: SourcePrivate, Detail: "private Rust fallback; host Rust lacks " + target + " (rustup target add " + target + ")"}
		}
	}
	return Provider{Source: SourceHost, Path: tools["rustc"].Path, Version: tools["rustc"].Version,
		Detail: "host Rust with iOS targets"}
}

func dotnetProvider(runner execx.Runner, tools map[string]Tool, home string) Provider {
	if !tools["dotnet"].Adequate {
		return Provider{Source: SourcePrivate, Detail: "private .NET fallback; a host .NET SDK with the iOS workload would avoid the download"}
	}
	out, err := output(runner, execx.Command{Name: tools["dotnet"].Path, Args: []string{"workload", "list"}, Env: probeEnv(home)})
	if err != nil || !strings.Contains(strings.ToLower(out), "ios") {
		return Provider{Source: SourcePrivate, Detail: "private .NET fallback; host .NET lacks the iOS workload (dotnet workload install ios)"}
	}
	return Provider{Source: SourceHost, Path: tools["dotnet"].Path, Version: tools["dotnet"].Version,
		Detail: "host .NET SDK with iOS workload"}
}
