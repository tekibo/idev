package agents

import (
	"os"
	"path/filepath"

	"github.com/tekibo/idev/internal/platform/config"
)

// RepairLinks re-points the managed agent links after the private root moves.
// A broken link whose target still has the idev skill shape is ours; a live
// link to another install is left alone.
func RepairLinks(cfg config.Config) ([]string, []string, error) {
	skillDir := cfg.Path("skills", skillName)
	if _, err := os.Stat(filepath.Join(skillDir, managedFile)); err != nil {
		return nil, nil, nil
	}
	return linkSkill(skillDir)
}

func staleSkillLink(target string) bool {
	cleaned := filepath.Clean(target)
	if filepath.Base(cleaned) != skillName || filepath.Base(filepath.Dir(cleaned)) != "skills" {
		return false
	}
	_, err := os.Stat(cleaned)
	return os.IsNotExist(err)
}
