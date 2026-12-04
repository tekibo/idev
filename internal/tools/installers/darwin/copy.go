package darwin

import (
	"os"
	"path/filepath"

	"github.com/tekibo/idev/internal/platform/config"
	"github.com/tekibo/idev/internal/tools/installers/installutil"
)

var executableTools = []string{"xcstringstool", "ibtool", "momc"}

var pythonTools = []string{"nibarchive.py", "keyorder.py", "xcstrings_symbols.py"}

func installTools(spec Spec, actool string) error {
	for _, bin := range spec.Bins {
		if err := os.MkdirAll(bin, 0755); err != nil {
			return err
		}
		if err := installutil.CopyFile(actool, filepath.Join(bin, "actool"), 0755); err != nil {
			return err
		}
		for _, name := range executableTools {
			if err := installutil.CopyFile(filepath.Join(spec.Payload, "tools", name), filepath.Join(bin, name), 0755); err != nil {
				return err
			}
		}
		for _, name := range pythonTools {
			if err := installutil.CopyFile(filepath.Join(spec.Payload, "tools", name), filepath.Join(bin, name), 0644); err != nil {
				return err
			}
		}
	}
	if spec.MacToolsBin == "" {
		return nil
	}
	if !hasPlatformBin(spec.Bins, spec.MacToolsBin) {
		return nil
	}
	return installutil.CopyFile(filepath.Join(spec.Payload, "tools", "ibmac.py"), filepath.Join(spec.MacToolsBin, "ibmac.py"), 0644)
}

func hasPlatformBin(bins []string, want string) bool {
	for _, bin := range bins {
		if bin == want {
			return true
		}
	}
	return false
}

func toolsInstalled(spec Spec) bool {
	if len(spec.Bins) == 0 {
		return false
	}
	for _, bin := range spec.Bins {
		if !config.IsExec(filepath.Join(bin, "actool")) {
			return false
		}
		for _, name := range executableTools {
			if !config.IsExec(filepath.Join(bin, name)) {
				return false
			}
		}
		for _, name := range pythonTools {
			if !config.IsFile(filepath.Join(bin, name)) {
				return false
			}
		}
	}
	return true
}

func installOAM(spec Spec, server string) error {
	if err := os.MkdirAll(filepath.Dir(spec.OAMServer), 0755); err != nil {
		return err
	}
	if err := installutil.CopyFile(server, spec.OAMServer, 0755); err != nil {
		return err
	}
	if err := os.MkdirAll(spec.Plugins, 0755); err != nil {
		return err
	}
	for _, name := range []string{"libSwiftDataMacros.so", "libFoundationMacros.so"} {
		if err := os.WriteFile(filepath.Join(spec.Plugins, name), nil, 0644); err != nil {
			return err
		}
	}
	return nil
}
