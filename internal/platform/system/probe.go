package system

import (
	"os"
	"os/exec"
	"strings"

	"github.com/tekibo/idev/internal/platform/execx"
)

var coreutils = []string{
	"cat", "chmod", "cp", "cut", "date", "env", "head", "id", "ln", "ls",
	"mkdir", "mktemp", "mv", "readlink", "rm", "sort", "stat", "tail",
	"touch", "tr", "uname", "wc",
}

var glibcLoaders = []string{
	"/lib64/ld-linux-x86-64.so.2",
	"/lib/x86_64-linux-gnu/ld-linux-x86-64.so.2",
	"/lib/ld-linux-x86-64.so.2",
	"/lib/ld-linux-aarch64.so.1",
	"/lib64/ld-linux-aarch64.so.1",
	"/lib/aarch64-linux-gnu/ld-linux-aarch64.so.1",
	"/lib64/libc.so.6",
	"/lib/libc.so.6",
	"/lib/x86_64-linux-gnu/libc.so.6",
	"/lib/aarch64-linux-gnu/libc.so.6",
}

func missingCommands(names []string) []string {
	missing := make([]string, 0, len(names))
	for _, name := range names {
		if _, err := exec.LookPath(name); err != nil {
			missing = append(missing, name)
		}
	}
	return missing
}

func glibcProbe() (string, string) {
	path := ""
	for _, candidate := range glibcLoaders {
		if _, err := os.Stat(candidate); err == nil {
			path = candidate
			break
		}
	}
	if path == "" {
		return "", ""
	}
	return glibcVersion(), path
}

func glibcVersion() string {
	for _, candidate := range []string{"ldd", "/usr/bin/ldd", "/bin/ldd"} {
		path, err := exec.LookPath(candidate)
		if err != nil {
			continue
		}
		output, err := (execx.Exec{}).Output(execx.Command{
			Name: path,
			Args: []string{"--version"},
		})
		if err != nil {
			continue
		}
		line := strings.SplitN(strings.TrimSpace(string(output)), "\n", 2)[0]
		if fields := strings.Fields(line); len(fields) > 0 {
			return "glibc " + fields[len(fields)-1]
		}
	}
	return ""
}

func join(values []string) string {
	return strings.Join(values, ", ")
}
