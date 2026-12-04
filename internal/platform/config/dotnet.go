package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// DotnetRoot returns the .NET arm root.
func (c Config) DotnetRoot() string {
	return c.Path("dotnet")
}

// DotnetPayload returns the installed .NET arm payload.
func (c Config) DotnetPayload() string {
	return c.Path("dotnet", "payload")
}

// DotnetSDKRoot returns the private .NET SDK root.
func (c Config) DotnetSDKRoot() string {
	return filepath.Join(c.DotnetRoot(), "sdk")
}

// DotnetBin returns the private dotnet executable.
func (c Config) DotnetBin() string {
	return filepath.Join(c.DotnetSDKRoot(), "dotnet")
}

// DotnetLink returns the manager dotnet link.
func (c Config) DotnetLink() string {
	return c.Path("bin", "dotnet")
}

// DotnetCache returns the .NET download cache directory.
func (c Config) DotnetCache() string {
	return c.Path("cache", "downloads")
}

// DotnetNuGet returns the private NuGet package cache.
func (c Config) DotnetNuGet() string {
	return c.Path("cache", "nuget")
}

// DotnetTmp returns the private temporary directory.
func (c Config) DotnetTmp() string {
	return c.Path("cache", "tmp")
}

// DotnetVersion returns the pinned SDK version.
func (c Config) DotnetVersion() string {
	return c.Lock.Idev.Dotnet.Version
}

// DotnetWorkloadFile returns the installed iOS workload version record.
func (c Config) DotnetWorkloadFile() string {
	return filepath.Join(c.DotnetRoot(), "ios-workload-version")
}

// DotnetArchive returns the pinned SDK archive for the host architecture.
func (c Config) DotnetArchive(arch string) (ArchivePin, bool) {
	switch arch {
	case "amd64":
		return c.Lock.Idev.Dotnet.AMD64, true
	case "arm64":
		return c.Lock.Idev.Dotnet.ARM64, true
	}
	return ArchivePin{}, false
}

// RequireDotnet returns the private dotnet executable or the expected path.
func (c Config) RequireDotnet() (string, error) {
	if !IsExec(c.DotnetBin()) {
		return "", fmt.Errorf("private .NET SDK missing at %s; run idev setup --flow dotnet", c.DotnetBin())
	}
	return c.DotnetBin(), nil
}

// PythonBinDir returns the private Python bin directory.
func (c Config) PythonBinDir() string {
	return filepath.Join(c.PythonRoot(), "bin")
}

// DotnetEnv returns the private .NET for iOS environment.
func (c Config) DotnetEnv() []string {
	overrides := c.baseOverrides()
	pathParts := []string{
		filepath.Join(c.DotnetPayload(), "bin"),
		c.DotnetSDKRoot(),
		c.PythonBinDir(),
		c.SwiftBin(),
	}
	pathParts = append(pathParts, os.Getenv("PATH"))
	overrides["PATH"] = strings.Join(pathParts, string(os.PathListSeparator))
	overrides["DOTNET_ROOT"] = c.DotnetSDKRoot()
	overrides["DOTNET_CLI_HOME"] = filepath.Join(c.DotnetRoot(), "home")
	overrides["NUGET_PACKAGES"] = c.DotnetNuGet()
	overrides["TMPDIR"] = c.DotnetTmp()
	overrides["DOTNET_CLI_TELEMETRY_OPTOUT"] = "1"
	overrides["DOTNET_NOLOGO"] = "1"
	overrides["DOTNET_SKIP_FIRST_TIME_EXPERIENCE"] = "1"
	overrides["DOTNET_MULTILEVEL_LOOKUP"] = "0"
	overrides["MSBUILDDISABLENODEREUSE"] = "1"
	overrides["IDEV_HOME"] = c.Home
	overrides["IDEV_BIN"] = c.Self
	overrides["IDEV_DOTNET"] = c.DotnetRoot()
	overrides["IDEV_PYTHON"] = c.PythonBin()
	overrides["IDEV_CLANG"] = filepath.Join(c.SwiftBin(), "clang")
	overrides["IDEV_APPLE_TOOLS"] = c.Path("apple-tools")
	if sdk := c.SDKPath(); sdk != "" {
		overrides["DEVELOPER_DIR"] = sdk
		overrides["DARWIN_SDK_BUNDLE"] = c.SDKRoot()
	}
	return EnvWith(overrides)
}
