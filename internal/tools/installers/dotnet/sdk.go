package dotnet

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/tekibo/idev/internal/platform/config"
	"github.com/tekibo/idev/internal/platform/execx"
)

const versionScript = `import plistlib,sys
print(plistlib.load(open(sys.argv[1],"rb"))["Version"])`

// sdkSettings returns the iPhoneOS SDKSettings.plist path.
func sdkSettings(cfg config.Config) (string, error) {
	root := cfg.SDKRoot()
	if root == "" {
		return "", fmt.Errorf("Darwin SDK not found at %s; run idev sdk install <Xcode.xip>", cfg.Path(".config", "swiftpm", "swift-sdks", "darwin.artifactbundle"))
	}
	path := filepath.Join(root, "Developer", "Platforms", "iPhoneOS.platform", "Developer", "SDKs", "iPhoneOS.sdk", "SDKSettings.plist")
	if !config.IsFile(path) {
		return "", fmt.Errorf("Darwin SDK has no SDKSettings.plist at %s", path)
	}
	return path, nil
}

// SDKVersion reads the Darwin SDK version with the private Python.
func SDKVersion(cfg config.Config, runner execx.Runner) (string, error) {
	path, err := sdkSettings(cfg)
	if err != nil {
		return "", err
	}
	if !config.IsExec(cfg.PythonBin()) {
		return "", fmt.Errorf("private Python missing at %s; run idev setup --python", cfg.PythonBin())
	}
	output, err := runner.Output(execx.Command{
		Name: cfg.PythonBin(),
		Args: []string{"-I", "-c", versionScript, path},
	})
	if err != nil {
		return "", fmt.Errorf("read %s: %w", path, err)
	}
	version := strings.TrimSpace(string(output))
	if version == "" {
		return "", fmt.Errorf("SDKSettings.plist has no Version: %s", path)
	}
	return version, nil
}

// hostRID maps the Go architecture to the .NET host RID.
func hostRID(arch string) (string, error) {
	switch arch {
	case "amd64":
		return "linux-x64", nil
	case "arm64":
		return "linux-arm64", nil
	default:
		return "", fmt.Errorf("unsupported .NET host architecture %q", arch)
	}
}
