package repair

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/tekibo/idev/internal/platform/config"
	"github.com/tekibo/idev/internal/tools/installers/installutil"
)

// repairVenv makes a moved pymobiledevice3 venv resolve on the new root. The
// venv keeps the base interpreter link, pyvenv.cfg and console-script shebangs
// in absolute form; all three are rewritten without reinstalling packages.
func repairVenv(cfg config.Config, oldRoots []string) (bool, error) {
	root := cfg.PymobileRoot()
	if !config.IsFile(filepath.Join(root, "pyvenv.cfg")) {
		return false, nil
	}
	if config.IsExec(cfg.PythonBin()) {
		if err := installutil.RelLink(filepath.Join(root, "bin", "python3"), cfg.PythonBin()); err != nil {
			return true, err
		}
		_ = installutil.RelLink(filepath.Join(root, "bin", "python"), filepath.Join(root, "bin", "python3"))
	}
	cfgPath := filepath.Join(root, "pyvenv.cfg")
	data, err := os.ReadFile(cfgPath)
	if err != nil {
		return true, err
	}
	changed := rewriteRoots(string(data), oldRoots, cfg.Home)
	if changed != string(data) {
		if err := os.WriteFile(cfgPath, []byte(changed), 0644); err != nil {
			return true, err
		}
	}
	if err := rewriteScripts(filepath.Join(root, "bin"), oldRoots, cfg.Home); err != nil {
		return true, err
	}
	return true, nil
}

func rewriteRoots(text string, oldRoots []string, home string) string {
	const sentinel = "\x00idev-home\x00"
	text = strings.ReplaceAll(text, home, sentinel)
	for _, old := range oldRoots {
		text = strings.ReplaceAll(text, old, home)
	}
	return strings.ReplaceAll(text, sentinel, home)
}

func venvStaleRoots(cfg config.Config) []string {
	root := cfg.PymobileRoot()
	roots := map[string]bool{}
	add := func(text string) {
		text = strings.ReplaceAll(text, "=", " ")
		for _, field := range strings.Fields(text) {
			if old := rootFromTarget(field, cfg.Home); old != "" {
				roots[old] = true
			}
		}
	}
	if data, err := os.ReadFile(filepath.Join(root, "pyvenv.cfg")); err == nil {
		add(string(data))
	}
	entries, _ := os.ReadDir(filepath.Join(root, "bin"))
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		path := filepath.Join(root, "bin", entry.Name())
		if data, err := os.ReadFile(path); err == nil && strings.HasPrefix(string(data), "#!") {
			line, _, _ := strings.Cut(string(data), "\n")
			add(line)
		}
	}
	out := make([]string, 0, len(roots))
	for old := range roots {
		out = append(out, old)
	}
	return out
}

func rewriteScripts(directory string, oldRoots []string, home string) error {
	entries, err := os.ReadDir(directory)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		path := filepath.Join(directory, entry.Name())
		if _, err := os.Lstat(path); err != nil {
			continue
		}
		info, err := os.Stat(path)
		if err != nil || !info.Mode().IsRegular() {
			continue
		}
		data, err := os.ReadFile(path)
		if err != nil || !strings.HasPrefix(string(data), "#!") {
			continue
		}
		line, rest, found := strings.Cut(string(data), "\n")
		if !found {
			continue
		}
		rewritten := rewriteRoots(line, oldRoots, home)
		if rewritten == line {
			continue
		}
		if err := os.WriteFile(path, []byte(rewritten+"\n"+rest), info.Mode()); err != nil {
			return err
		}
	}
	return nil
}
