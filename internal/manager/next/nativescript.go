package next

import (
	"path/filepath"

	"github.com/tekibo/idev/internal/platform/config"
	"github.com/tekibo/idev/internal/platform/project"
)

func nativescriptStep(cfg config.Config, info project.Info) Step {
	if info.Kind != project.NativeScript {
		return Step{ID: "nativescript", Label: "NativeScript arm", Done: true}
	}
	if !config.IsFile(cfg.NativescriptScript("prepare.sh")) {
		return Step{
			ID: "nativescript", Label: "NativeScript arm",
			Detail: "the payload is not installed", Command: "idev setup --flow nativescript",
		}
	}
	generator := filepath.Join(cfg.NativescriptGenerator(), "objc-metadata-generator")
	if !config.IsExec(generator) {
		return Step{
			ID: "nativescript", Label: "NativeScript arm",
			Detail:  "the metadata generator is not built at " + generator,
			Command: "idev nativescript setup --generator",
		}
	}
	return Step{ID: "nativescript", Label: "NativeScript arm", Done: true}
}
