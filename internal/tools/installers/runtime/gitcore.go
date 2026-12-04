package runtime

import (
	"bytes"
	"os"
	"path/filepath"
)

func writeGitCore(spec Spec) error {
	source := filepath.Join(spec.RootFS, "usr", "libexec", "git-core")
	entries, err := os.ReadDir(source)
	if err != nil {
		return err
	}
	gitInfo, err := os.Stat(filepath.Join(spec.RootFS, "usr", "bin", "git"))
	if err != nil {
		return err
	}
	for _, entry := range entries {
		path := filepath.Join(source, entry.Name())
		info, err := os.Stat(path)
		if err != nil {
			return err
		}
		if info.IsDir() {
			continue
		}
		real, copySource, err := gitCoreTarget(path, gitInfo)
		if err != nil {
			return err
		}
		if copySource != "" {
			data, err := os.ReadFile(copySource)
			if err != nil {
				return err
			}
			if err := writeExec(filepath.Join(spec.GitCore, entry.Name()), string(data)); err != nil {
				return err
			}
			continue
		}
		if err := writeWrapper(spec, spec.GitCore, entry.Name(), real, ":"); err != nil {
			return err
		}
	}
	return nil
}

func gitCoreTarget(path string, gitInfo os.FileInfo) (string, string, error) {
	info, err := os.Stat(path)
	if err != nil {
		return "", "", err
	}
	if os.SameFile(info, gitInfo) {
		return filepath.Join(filepath.Dir(filepath.Dir(filepath.Dir(path))), "bin", "git"), "", nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return "", "", err
	}
	if bytes.HasPrefix(data, []byte("\x7fELF")) {
		return path, "", nil
	}
	return "", path, nil
}
