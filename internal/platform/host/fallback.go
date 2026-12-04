package host

import (
	"os"
	"path/filepath"
)

// fallback resolves a tool from standard manager environment hints when it is
// not on PATH. It is deliberately generic: nvm/fnm/asdf/volta, sdkman/gradle,
// rustup/cargo and official SDK homes, never a personal layout.
func fallback(name string) (string, string) {
	switch name {
	case "node", "npm":
		for _, root := range []string{os.Getenv("FNM_MULTISHELL_PATH"), os.Getenv("NVM_BIN"), filepath.Join(os.Getenv("VOLTA_HOME"), "bin")} {
			if root == "" {
				continue
			}
			path := filepath.Join(root, name)
			if fileExists(path) {
				return path, "manager environment"
			}
		}
		if root := os.Getenv("FNM_DIR"); root != "" {
			matches, _ := filepath.Glob(filepath.Join(root, "node-versions", "*", "installation", "bin", name))
			if len(matches) > 0 {
				return matches[len(matches)-1], "FNM_DIR"
			}
		}
	case "gradle":
		if root := os.Getenv("GRADLE_HOME"); root != "" {
			path := filepath.Join(root, "bin", "gradle")
			if fileExists(path) {
				return path, "GRADLE_HOME"
			}
		}
	case "java":
		if root := os.Getenv("JAVA_HOME"); root != "" {
			path := filepath.Join(root, "bin", "java")
			if fileExists(path) {
				return path, "JAVA_HOME"
			}
		}
	case "cargo", "rustc":
		if root := os.Getenv("CARGO_HOME"); root != "" {
			path := filepath.Join(root, "bin", name)
			if fileExists(path) {
				return path, "CARGO_HOME"
			}
		}
	case "dotnet":
		if root := os.Getenv("DOTNET_ROOT"); root != "" {
			path := filepath.Join(root, "dotnet")
			if fileExists(path) {
				return path, "DOTNET_ROOT"
			}
		}
	case "flutter":
		if root := os.Getenv("FLUTTER_ROOT"); root != "" {
			path := filepath.Join(root, "bin", "flutter")
			if fileExists(path) {
				return path, "FLUTTER_ROOT"
			}
		}
	}
	return "", ""
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}
