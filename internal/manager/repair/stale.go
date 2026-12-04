package repair

import (
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/tekibo/idev/internal/platform/authstate"
	"github.com/tekibo/idev/internal/platform/config"
)

var rootMarkers = []string{
	"/state/auth-backup", "/state/auth.json", "/state/xtool", "/state/pymobiledevice3",
	"/skills/idev", "/.local/share/pymobiledevice3", "/toolchains/", "/python/",
	"/pymobile3-venv/", "/cocoapods/", "/node/", "/lib/xtool/", "/xcode/",
	"/apple-tools/", "/react-native/", "/cache/", "/bin/",
}

func staleRoots(cfg config.Config) []string {
	roots := map[string]bool{}
	layout := authstate.For(cfg)
	links := []string{
		layout.XtoolLink, layout.PymobileLink, layout.PymobileXDG,
		filepath.Join(config.UserHome(), ".claude", "skills", "idev"),
		filepath.Join(config.UserHome(), ".agents", "skills", "idev"),
		filepath.Join(config.UserHome(), ".local", "bin", "idev"),
		cfg.SDKRegistration(),
		cfg.PymobilePython(),
		filepath.Join(cfg.PymobileRoot(), "bin", "python3"),
	}
	entries, _ := os.ReadDir(cfg.Path("bin"))
	for _, entry := range entries {
		links = append(links, cfg.Path("bin", entry.Name()))
	}
	for _, link := range links {
		target := linkTarget(link)
		if root := rootFromTarget(target, cfg.Home); root != "" {
			roots[root] = true
		}
	}
	for _, root := range venvStaleRoots(cfg) {
		roots[root] = true
	}
	if data, err := os.ReadFile(cfg.XtoolLink()); err == nil {
		for _, line := range strings.Split(string(data), "\n") {
			line = strings.TrimSpace(line)
			line = strings.TrimPrefix(line, "export ")
			key, value, ok := strings.Cut(line, "=")
			if !ok || key != "IDEV_HOME" {
				continue
			}
			value = strings.Trim(value, `"'`)
			if root := rootFromTarget(value, cfg.Home); root != "" {
				roots[root] = true
			}
		}
	}
	out := make([]string, 0, len(roots))
	for root := range roots {
		out = append(out, root)
	}
	sort.Strings(out)
	return out
}

func linkTarget(path string) string {
	info, err := os.Lstat(path)
	if err != nil || info.Mode()&os.ModeSymlink == 0 {
		return ""
	}
	target, err := os.Readlink(path)
	if err != nil {
		return ""
	}
	if !filepath.IsAbs(target) {
		target = filepath.Join(filepath.Dir(path), target)
	}
	return filepath.Clean(target)
}

func rootFromTarget(target, current string) string {
	if target == "" || !filepath.IsAbs(target) || under(current, target) {
		return ""
	}
	slashed := filepath.ToSlash(target)
	for _, marker := range rootMarkers {
		index := strings.Index(slashed, marker)
		if index <= 0 {
			continue
		}
		candidate := filepath.FromSlash(slashed[:index])
		if config.ValidateHome(candidate) == nil {
			return candidate
		}
	}
	return ""
}

func under(root, path string) bool {
	relative, err := filepath.Rel(root, path)
	if err != nil {
		return false
	}
	return relative != ".." && !strings.HasPrefix(relative, ".."+string(filepath.Separator))
}
