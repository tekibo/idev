package next

import (
	"os"
	"strings"

	"github.com/tekibo/idev/internal/platform/config"
)

// repairStep reports a moved root before component steps suggest a reinstall.
func repairStep(cfg config.Config) Step {
	if brokenLink(cfg.Path("bin", "swift")) ||
		brokenLink(cfg.Path("bin", "python3")) ||
		brokenLink(cfg.Path("bin", "pymobiledevice3")) ||
		absoluteShim(cfg.Path("bin", "xtool")) {
		return Step{
			ID:      "repair",
			Label:   "Relocation",
			Detail:  "the private root moved; re-register the wrappers and SDK",
			Command: "idev repair",
		}
	}
	return Step{ID: "repair", Label: "Relocation", Done: true}
}

func brokenLink(path string) bool {
	info, err := os.Lstat(path)
	if err != nil || info.Mode()&os.ModeSymlink == 0 {
		return false
	}
	_, err = os.Stat(path)
	return err != nil
}

func absoluteShim(path string) bool {
	data, err := os.ReadFile(path)
	if err != nil {
		return false
	}
	return strings.Contains(string(data), `export IDEV_HOME="/`)
}
