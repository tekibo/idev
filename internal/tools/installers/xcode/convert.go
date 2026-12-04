package xcode

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/tekibo/idev/internal/platform/config"
	"github.com/tekibo/idev/internal/platform/execx"
)

const plistScript = `import plistlib,sys
for p in sys.argv[1:]:
    raw = open(p, "rb").read()
    if raw.startswith(b"bplist00"):
        continue
    with open(p, "wb") as f:
        plistlib.dump(plistlib.loads(raw), f, fmt=plistlib.FMT_BINARY)
`

func convertSDKSettings(cfg config.Config, runner execx.Runner, view string) error {
	if !config.IsExec(cfg.PythonBin()) {
		return ErrPythonMissing
	}
	settings := plistFiles(view)
	if len(settings) == 0 {
		return nil
	}
	args := append([]string{"-I", "-c", plistScript}, settings...)
	return runner.Run(execx.Command{
		Name:   cfg.PythonBin(),
		Args:   args,
		Env:    cfg.BaseEnv(),
		Stdout: os.Stdout,
		Stderr: os.Stderr,
	})
}

func plistFiles(view string) []string {
	files := []string{}
	platforms, _ := os.ReadDir(filepath.Join(view, "Developer", "Platforms"))
	for _, platform := range platforms {
		if !platform.IsDir() || !strings.HasSuffix(platform.Name(), ".platform") {
			continue
		}
		sdks := filepath.Join(view, "Developer", "Platforms", platform.Name(), "Developer", "SDKs")
		entries, _ := os.ReadDir(sdks)
		for _, sdk := range entries {
			if !sdk.IsDir() || sdk.Type()&os.ModeSymlink != 0 || !strings.HasSuffix(sdk.Name(), ".sdk") {
				continue
			}
			path := filepath.Join(sdks, sdk.Name(), "SDKSettings.plist")
			info, err := os.Lstat(path)
			if err != nil || info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
				continue
			}
			data, err := os.ReadFile(path)
			if err == nil && !strings.HasPrefix(string(data), "bplist00") {
				files = append(files, path)
			}
		}
	}
	return files
}
