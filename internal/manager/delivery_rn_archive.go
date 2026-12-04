package manager

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// ReactNativeArchiveCommand builds the apple-tools xcarchive invocation for a
// finished RN build. It only reads the RN build products; the RN engine and
// install path are untouched.
func (a *App) ReactNativeArchiveCommand(delivery ReactNativeDelivery) (UpstreamCommand, error) {
	if !delivery.Archive {
		return UpstreamCommand{}, fmt.Errorf("no --xcarchive requested")
	}
	products, err := a.rnProductsDir(delivery)
	if err != nil {
		return UpstreamCommand{}, err
	}
	scheme := rnArgValue(delivery.Args, "--scheme")
	app, err := rnArchiveApp(products, scheme)
	if err != nil {
		return UpstreamCommand{}, err
	}
	output := delivery.ArchivePath
	if output == "" {
		name := strings.TrimSuffix(filepath.Base(app), ".app")
		output = filepath.Join(a.Config.Project, "ios", "build", name+".xcarchive")
	} else if !filepath.IsAbs(output) {
		output = filepath.Join(a.Config.Project, output)
	}
	args := []string{app, "-o", output}
	for _, dsym := range rnDSYMs(products) {
		args = append(args, "--dsym", dsym)
	}
	if scheme != "" {
		args = append(args, "--scheme", scheme)
	}
	return a.pythonHelper(a.Config.PythonBin(), "xcarchive", args)
}

// rnProductsDir finds the Swift Build products directory for the build that
// just ran, honouring --buildFolder and the RN CLI's ios/build default.
func (a *App) rnProductsDir(delivery ReactNativeDelivery) (string, error) {
	configuration := rnArgValue(delivery.Args, "--mode")
	if configuration == "" {
		configuration = "Debug"
	}
	platform := "iphoneos"
	if delivery.Simulator {
		platform = "iphonesimulator"
	}
	roots := []string{}
	if folder := rnArgValue(delivery.Args, "--buildFolder"); folder != "" {
		if !filepath.IsAbs(folder) {
			folder = filepath.Join(a.Config.Project, folder)
		}
		roots = append(roots, folder)
	}
	roots = append(roots, filepath.Join(a.Config.Project, "ios", "build"))
	for _, root := range roots {
		for _, derived := range []string{root, filepath.Join(root, "DerivedData")} {
			exact := filepath.Join(derived, "Build", "Products", configuration+"-"+platform)
			if isDirectory(exact) {
				return exact, nil
			}
			matches, _ := filepath.Glob(filepath.Join(derived, "Build", "Products", "*-"+platform))
			if len(matches) > 0 {
				return matches[0], nil
			}
		}
	}
	return "", fmt.Errorf(
		"no RN %s build products under %s; run idev rn build-ios first",
		platform, filepath.Join(a.Config.Project, "ios", "build"))
}

func rnArchiveApp(products, scheme string) (string, error) {
	if scheme != "" {
		preferred := filepath.Join(products, scheme+".app")
		if isDirectory(preferred) {
			return preferred, nil
		}
	}
	entries, err := os.ReadDir(products)
	if err != nil {
		return "", fmt.Errorf("cannot read RN build products at %s: %w", products, err)
	}
	for _, entry := range entries {
		if entry.IsDir() && strings.HasSuffix(entry.Name(), ".app") {
			return filepath.Join(products, entry.Name()), nil
		}
	}
	return "", fmt.Errorf("no .app in RN build products at %s", products)
}

func rnDSYMs(products string) []string {
	matches, _ := filepath.Glob(filepath.Join(products, "*.dSYM"))
	return matches
}

func rnArgValue(args []string, name string) string {
	for index, arg := range args {
		if arg == name && index+1 < len(args) {
			return args[index+1]
		}
		if strings.HasPrefix(arg, name+"=") {
			return strings.TrimPrefix(arg, name+"=")
		}
	}
	return ""
}

func isDirectory(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}
