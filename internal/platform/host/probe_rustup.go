package host

import (
	"strings"

	"github.com/tekibo/idev/internal/platform/execx"
)

func rustupTools(runner execx.Runner, home string, tools map[string]Tool) {
	if !tools["cargo"].Found || !tools["rustc"].Found {
		if rustup, err := execx.LookPath("rustup"); err == nil {
			for _, name := range []string{"cargo", "rustc"} {
				if tools[name].Found {
					continue
				}
				out, err := output(runner, execx.Command{
					Name: rustup, Args: []string{"which", name}, Env: probeEnv(home),
				})
				path := strings.TrimSpace(out)
				if err == nil && fileExists(path) {
					version := ""
					if out, verr := output(runner, execx.Command{Name: path, Args: []string{"--version"}, Env: probeEnv(home)}); verr == nil {
						version = versionLine(out)
					}
					tools[name] = Tool{Name: name, Path: path, Found: true, Adequate: true,
						Version: version, Manager: "rustup"}
				}
			}
		}
	}
}
