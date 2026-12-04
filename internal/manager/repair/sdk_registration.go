package repair

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/tekibo/idev/internal/platform/config"
	"github.com/tekibo/idev/internal/tools/installers/installutil"
)

func repairRegistration(cfg config.Config, oldRoots []string) (Action, error) {
	registration := cfg.SDKRegistration()
	info, err := os.Lstat(registration)
	if err != nil || info.Mode()&os.ModeSymlink == 0 {
		return Action{}, nil
	}
	target, err := os.Readlink(registration)
	if err != nil {
		return Action{}, err
	}
	if !filepath.IsAbs(target) {
		target = filepath.Join(filepath.Dir(registration), target)
	}
	target = filepath.Clean(target)
	if !config.IsFile(filepath.Join(target, "info.json")) {
		for _, old := range oldRoots {
			if !under(old, target) {
				continue
			}
			remapped := filepath.Join(cfg.Home, strings.TrimPrefix(target, old))
			if config.IsFile(filepath.Join(remapped, "info.json")) {
				target = remapped
				break
			}
		}
	}
	if !config.IsFile(filepath.Join(target, "info.json")) {
		return Action{}, nil
	}
	if err := installutil.RelLink(registration, target); err != nil {
		return Action{}, err
	}
	return repaired("sdk", registration), nil
}
