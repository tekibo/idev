package xcode

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/tekibo/idev/internal/tools/installers/installutil"
)

func linkView(source, target string) error {
	real := realDirs(source)
	return filepath.WalkDir(source, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		relative, err := filepath.Rel(source, path)
		if err != nil {
			return err
		}
		if relative == "." {
			return os.MkdirAll(target, 0755)
		}
		destination := filepath.Join(target, relative)
		if entry.IsDir() {
			if real[filepath.ToSlash(relative)] {
				return os.MkdirAll(destination, 0755)
			}
			if err := linkPath(source, target, path, destination); err != nil {
				return err
			}
			return fs.SkipDir
		}
		if filepath.Base(relative) == "SDKSettings.plist" {
			return installutil.CopyFile(path, destination, 0644)
		}
		return linkPath(source, target, path, destination)
	})
}

// realDirs lists the directories the view materializes; every other directory
// stays a symlink to the shared SDK.
func realDirs(source string) map[string]bool {
	real := map[string]bool{
		"Developer": true, "Developer/usr": true, "Developer/usr/bin": true,
		"Developer/Platforms":                                             true,
		"Developer/Toolchains":                                            true,
		"Developer/Toolchains/XcodeDefault.xctoolchain":                   true,
		"Developer/Toolchains/XcodeDefault.xctoolchain/usr":               true,
		"Developer/Toolchains/XcodeDefault.xctoolchain/usr/include":       true,
		"Developer/Toolchains/XcodeDefault.xctoolchain/usr/include/swift": true,
		"Developer/Toolchains/XcodeDefault.xctoolchain/usr/lib":           true,
		filepath.ToSlash(filepath.Join("Developer", "Toolchains", "XcodeDefault.xctoolchain", "usr", "lib", "swift")): true,
	}
	platforms, _ := os.ReadDir(filepath.Join(source, "Developer", "Platforms"))
	for _, platform := range platforms {
		if !platform.IsDir() || platform.Type()&os.ModeSymlink != 0 || !strings.HasSuffix(platform.Name(), ".platform") {
			continue
		}
		base := filepath.ToSlash(filepath.Join("Developer", "Platforms", platform.Name()))
		real[base] = true
		for _, suffix := range []string{"Developer", "Developer/SDKs", "Developer/usr", "Developer/usr/bin"} {
			real[base+"/"+suffix] = true
		}
		sdks, _ := os.ReadDir(filepath.Join(source, base, "Developer", "SDKs"))
		for _, sdk := range sdks {
			if sdk.IsDir() && sdk.Type()&os.ModeSymlink == 0 && strings.HasSuffix(sdk.Name(), ".sdk") {
				real[base+"/Developer/SDKs/"+sdk.Name()] = true
			}
		}
	}
	return real
}

func linkPath(sourceRoot, viewRoot, sourcePath, targetPath string) error {
	if info, err := os.Lstat(sourcePath); err == nil && info.Mode()&os.ModeSymlink != 0 {
		if resolved, err := filepath.EvalSymlinks(sourcePath); err == nil {
			if relative, err := filepath.Rel(sourceRoot, resolved); err == nil && !strings.HasPrefix(relative, "..") {
				viewTarget := filepath.Join(viewRoot, relative)
				if _, err := os.Lstat(viewTarget); err == nil {
					return symlink(viewTarget, targetPath)
				}
			}
		}
	}
	return symlink(sourcePath, targetPath)
}

func symlink(target, path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	_ = os.Remove(path)
	relative, err := filepath.Rel(filepath.Dir(path), target)
	if err != nil {
		return err
	}
	return os.Symlink(relative, path)
}
