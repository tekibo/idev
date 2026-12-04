package dotnet

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/tekibo/idev/internal/platform/config"
	"github.com/tekibo/idev/internal/platform/download"
	"github.com/tekibo/idev/internal/platform/execx"
)

// installWorkload downloads the matching iOS workload manifest and extracts it.
func installWorkload(ctx context.Context, cfg config.Config, spec Spec, iosVersion string,
	runner execx.Runner, stdout, stderr io.Writer) (string, error) {
	band, err := SDKBand(spec.SDKRoot)
	if err != nil {
		return "", err
	}
	id := "microsoft.net.sdk.ios.manifest-" + band
	version := spec.Workload.Version
	url := spec.Workload.URL
	sha256 := spec.Workload.SHA256
	expected := spec.Workload.SHA512
	if !spec.Workload.MatchesSDK(iosVersion) || spec.Workload.ManifestID != id {
		version = os.Getenv("IOS_MANIFEST_VERSION")
		if version == "" {
			version, err = resolveWorkloadVersion(ctx, id, iosVersion)
			if err != nil {
				return "", fmt.Errorf("%w (set IOS_MANIFEST_VERSION)", err)
			}
		}
		url = fmt.Sprintf("https://api.nuget.org/v3-flatcontainer/%s/%s/%s.%s.nupkg", id, version, id, version)
		sha256 = ""
		source := fmt.Sprintf("https://api.nuget.org/v3/registration5-semver1/%s/%s.json", id, version)
		expected, err = nugetHash(ctx, source)
		if err != nil {
			return "", err
		}
	}
	fmt.Fprintf(stdout, "dotnet: iOS workload %s (iOS %s)\n", version, iosVersion)
	data, err := workloadPackage(ctx, url, sha256, expected, spec.Cache)
	if err != nil {
		return "", err
	}
	target := filepath.Join(spec.SDKRoot, "sdk-manifests", band, "microsoft.net.sdk.ios")
	if err := os.RemoveAll(target); err != nil {
		return "", err
	}
	if err := extractWorkload(data, filepath.Join(target, version)); err != nil {
		return "", err
	}
	fmt.Fprintf(stdout, "dotnet: dotnet workload install ios (%s)\n", version)
	install := execx.Command{
		Name:   spec.Bin,
		Args:   []string{"workload", "install", "ios", "--skip-manifest-update"},
		Env:    cfg.DotnetEnv(),
		Stdout: stdout,
		Stderr: stderr,
	}
	if err := runner.Run(install); err != nil {
		return "", fmt.Errorf("dotnet workload install ios: %w", err)
	}
	if err := os.WriteFile(cfg.DotnetWorkloadFile(), []byte(version+"\n"), 0644); err != nil {
		return "", err
	}
	return version, nil
}

// workloadPackage fetches the nupkg and verifies its published SHA-512.
func workloadPackage(ctx context.Context, url, sha256, expected, cache string) ([]byte, error) {
	if sha256 != "" {
		target := filepath.Join(cache, filepath.Base(url))
		if err := download.File(ctx, url, sha256, target, nil); err != nil {
			return nil, err
		}
		data, err := os.ReadFile(target)
		if err != nil {
			return nil, err
		}
		if err := verifySHA512(data, expected); err != nil {
			return nil, err
		}
		return data, nil
	}
	data, err := download.Bytes(ctx, url)
	if err != nil {
		return nil, err
	}
	if err := verifySHA512(data, expected); err != nil {
		return nil, err
	}
	return data, nil
}
