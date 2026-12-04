package host

import (
	"os"
	"strings"

	"github.com/tekibo/idev/internal/platform/execx"
)

// Tool is one probed host tool.
type Tool struct {
	Name     string `json:"name"`
	Path     string `json:"path,omitempty"`
	Version  string `json:"version,omitempty"`
	Minimum  string `json:"minimum,omitempty"`
	Found    bool   `json:"found"`
	Adequate bool   `json:"adequate"`
	Detail   string `json:"detail,omitempty"`
	Manager  string `json:"manager,omitempty"`
}

// Spec is one host probe.
type Spec struct {
	Name    string
	Command string
	Args    []string
	Minimum string
}

var specs = []Spec{
	{"git", "git", []string{"--version"}, "2.30.0"},
	{"python3", "python3", []string{"--version"}, "3.10.0"},
	{"node", "node", []string{"--version"}, "20.0.0"},
	{"npm", "npm", []string{"--version"}, "10.0.0"},
	{"ruby", "ruby", []string{"--version"}, "3.1.0"},
	{"rustc", "rustc", []string{"--version"}, "1.75.0"},
	{"cargo", "cargo", []string{"--version"}, "1.75.0"},
	{"dotnet", "dotnet", []string{"--version"}, "8.0.0"},
	{"java", "java", []string{"-version"}, ""},
	{"gradle", "gradle", []string{"--version"}, ""},
	{"clang", "clang", []string{"--version"}, ""},
	{"openssl", "openssl", []string{"version"}, "3.0.0"},
	{"make", "make", []string{"--version"}, ""},
	{"zip", "zip", []string{"-v"}, ""},
	{"rsync", "rsync", []string{"--version"}, ""},
	{"jq", "jq", []string{"--version"}, ""},
	{"file", "file", []string{"--version"}, ""},
	{"ideviceinfo", "ideviceinfo", []string{"--version"}, ""},
	{"usbmuxd", "usbmuxd", []string{"--help"}, ""},
	{"flutter", "flutter", []string{"--version"}, ""},
	{"godot", "godot", []string{"--version"}, ""},
	{"unity", "unity", []string{"--version"}, ""},
}

// lookup resolves a command without treating a private idev tool as host.
func lookup(name, home string) (string, string, bool) {
	if path, err := execx.LookPath(name); err == nil && !underHome(path, home) {
		return path, "", true
	}
	if path, manager := fallback(name); path != "" && !underHome(path, home) {
		return path, manager, true
	}
	return "", "", false
}

// Specs returns the host probe list for diagnostics.
func Specs() []Spec {
	out := make([]Spec, len(specs))
	copy(out, specs)
	return out
}

// ProbeAll probes every eligible host tool. Home is excluded so a private
// fallback installed by idev is never mistaken for a host tool.
func ProbeAll(runner execx.Runner, home string) map[string]Tool {
	tools := make(map[string]Tool, len(specs))
	for _, spec := range specs {
		tools[spec.Name] = Probe(runner, home, spec)
	}
	rustupTools(runner, home, tools)
	if editor := os.Getenv("UNITY_EDITOR"); editor != "" {
		if info, err := os.Stat(editor); err == nil && !info.IsDir() {
			tools["unity"] = Tool{Name: "unity", Path: editor, Found: true, Adequate: true,
				Version: "UNITY_EDITOR"}
		}
	}
	return tools
}

// Probe runs one host tool probe.
func Probe(runner execx.Runner, home string, spec Spec) Tool {
	tool := Tool{Name: spec.Name, Minimum: spec.Minimum}
	path, manager, ok := lookup(spec.Command, home)
	if !ok {
		tool.Detail = spec.Name + " not found on PATH or a standard manager location"
		return tool
	}
	tool.Path = path
	tool.Manager = manager
	tool.Found = true
	output, err := output(runner, execx.Command{
		Name: path,
		Args: append([]string{}, spec.Args...),
		Env:  probeEnv(home),
	})
	tool.Version = versionLine(output)
	if err != nil && tool.Version == "" {
		tool.Detail = firstLine(err.Error())
		return tool
	}
	tool.Adequate = versionOK(tool.Version, spec.Minimum)
	tool.Detail = strings.TrimSpace(tool.Version)
	if tool.Detail == "" {
		tool.Detail = path
	}
	if spec.Minimum != "" && !tool.Adequate {
		tool.Detail += " (needs " + spec.Minimum + "+)"
	}
	return tool
}
