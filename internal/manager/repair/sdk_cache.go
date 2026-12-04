package repair

import (
	"bytes"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/tekibo/idev/internal/platform/config"
	"github.com/tekibo/idev/internal/platform/execx"
)

func installCachedSDK(cfg config.Config, runner execx.Runner, bundle string) error {
	var output bytes.Buffer
	return runner.Run(execx.Command{
		Name: cfg.XtoolBin(), Args: []string{"sdk", "install", bundle},
		Env: cfg.BaseEnv(), Stdout: &output, Stderr: &output,
	})
}

func latestCachedSDK(cache string) string {
	entries, err := os.ReadDir(cache)
	if err != nil {
		return ""
	}
	type candidate struct {
		path string
		mod  time.Time
	}
	found := []candidate{}
	for _, entry := range entries {
		name := entry.Name()
		if !strings.HasSuffix(name, ".xtoolsdk") && name != "darwin.artifactbundle" {
			continue
		}
		path := filepath.Join(cache, name)
		if !config.IsFile(filepath.Join(path, "info.json")) {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			continue
		}
		found = append(found, candidate{path: path, mod: info.ModTime()})
	}
	sort.Slice(found, func(left, right int) bool {
		return found[left].mod.After(found[right].mod)
	})
	if len(found) == 0 {
		return ""
	}
	return found[0].path
}
