package host

import (
	"os"
	"strings"

	"github.com/tekibo/idev/internal/platform/execx"
)

var runtimeTools = []string{"git", "openssl", "make", "zip", "rsync", "jq", "file", "ideviceinfo", "usbmuxd"}

// Decide probes the host and returns the provider selection. A private
// selection is always recorded for components with no adequate host tool.
func Decide(runner execx.Runner, home string) State {
	state := State{Schema: 1, Providers: map[string]Provider{}}
	tools := ProbeAll(runner, home)
	state.Providers["node"] = nodeProvider(tools)
	state.Providers["python"] = pick(tools["python3"], "python")
	state.Providers["ruby"] = rubyProvider(runner, tools["ruby"], home)
	state.Providers["runtime"] = runtimeProvider(tools)
	state.Providers["rust"] = rustProvider(runner, tools, home)
	state.Providers["dotnet"] = dotnetProvider(runner, tools, home)
	state.Providers["godot"] = pick(tools["godot"], "godot")
	state.Providers["flutter"] = externalProvider(tools["flutter"])
	state.Providers["lsp"] = Provider{Source: SourcePrivate, Detail: "private SourceKit-LSP (matches the pinned Swift)"}
	state.Providers["swift"] = Provider{Source: SourcePrivate, Detail: "private pinned Swift toolchain"}
	return state
}

var knownComponents = []string{"node", "python", "ruby", "runtime", "rust", "dotnet", "lsp", "swift", "godot"}

// PrivateState returns a fully private selection.
func PrivateState() State {
	state := State{Schema: 1, Providers: map[string]Provider{}}
	for _, id := range knownComponents {
		state.Providers[id] = Provider{Source: SourcePrivate, Detail: "forced private"}
	}
	return state
}

func pick(tool Tool, id string) Provider {
	if tool.Found && tool.Adequate {
		return Provider{Source: SourceHost, Path: tool.Path, Version: tool.Version,
			Detail: "host " + tool.Path + " (" + tool.Version + ")"}
	}
	detail := "private fallback"
	if tool.Found {
		detail = "host " + tool.Path + " is below the " + id + " minimum"
	}
	return Provider{Source: SourcePrivate, Detail: detail}
}

func externalProvider(tool Tool) Provider {
	if tool.Found && tool.Adequate {
		return Provider{Source: SourceHost, Path: tool.Path, Version: tool.Version,
			Detail: "host " + tool.Path + " (" + tool.Version + ")"}
	}
	return Provider{Source: SourceMissing, Detail: "external project toolchain not found; idev does not bundle it"}
}

func nodeProvider(tools map[string]Tool) Provider {
	if tools["node"].Adequate && tools["npm"].Adequate {
		detail := "host " + tools["node"].Path + " (npm " + tools["npm"].Version + ")"
		if tools["node"].Manager != "" {
			detail += " via " + tools["node"].Manager
		}
		return Provider{Source: SourceHost, Path: tools["node"].Path, Version: tools["node"].Version, Detail: detail}
	}
	return Provider{Source: SourcePrivate, Detail: "private Node fallback; a host Node (nvm/fnm/asdf/volta) would avoid the download"}
}

func rubyProvider(runner execx.Runner, tool Tool, home string) Provider {
	if !tool.Found || !tool.Adequate {
		return Provider{Source: SourcePrivate, Detail: "private Ruby"}
	}
	out, err := output(runner, execx.Command{
		Name: tool.Path, Args: []string{"-rrbconfig", "-e", `print RbConfig::CONFIG["rubyhdrdir"]`}, Env: probeEnv(home),
	})
	headers := strings.TrimSpace(out)
	if err != nil || headers == "" {
		return Provider{Source: SourcePrivate, Detail: "host Ruby reports no development headers"}
	}
	if _, err := execx.LookPath("gem"); err != nil {
		return Provider{Source: SourcePrivate, Detail: "host Ruby has no gem command"}
	}
	if info, err := os.Stat(headers); err != nil || !info.IsDir() {
		return Provider{Source: SourcePrivate, Detail: "host Ruby development headers missing at " + headers}
	}
	return Provider{Source: SourceHost, Path: tool.Path, Version: tool.Version,
		Detail: "host Ruby with development headers"}
}

func runtimeProvider(tools map[string]Tool) Provider {
	missing := []string{}
	for _, name := range runtimeTools {
		tool := tools[name]
		if !tool.Found || !tool.Adequate {
			missing = append(missing, name)
		}
	}
	if len(missing) == 0 {
		return Provider{Source: SourceHost, Detail: "host runtime tools: " + strings.Join(runtimeTools, ", ")}
	}
	return Provider{Source: SourcePrivate, Detail: "private runtime fallback for: " + strings.Join(missing, ", ")}
}
