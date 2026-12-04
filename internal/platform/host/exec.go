package host

import (
	"bytes"
	"errors"
	"path/filepath"
	"strings"

	"github.com/tekibo/idev/internal/platform/execx"
)

func output(runner execx.Runner, command execx.Command) (string, error) {
	var stdout, stderr bytes.Buffer
	command.Stdout = &stdout
	command.Stderr = &stderr
	err := runner.Run(command)
	text := stdout.String()
	if strings.TrimSpace(text) == "" {
		text = stderr.String()
	}
	return text, err
}

func versionLine(text string) string {
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if strings.Contains(strings.ToLower(line), "version") ||
			strings.ContainsAny(line, "0123456789") {
			return line
		}
	}
	return firstLine(text)
}

func underHome(path, home string) bool {
	abs, err := filepath.Abs(path)
	if err != nil {
		return false
	}
	home, err = filepath.Abs(home)
	if err != nil || home == "" {
		return false
	}
	return abs == home || strings.HasPrefix(abs, home+string(filepath.Separator))
}

// ErrNotExec is returned when a selected host path is no longer executable.
var ErrNotExec = errors.New("host tool is not executable")
