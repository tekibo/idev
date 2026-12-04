package dotnet

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// SDKBand returns the newest sdk-manifests band.
func SDKBand(root string) (string, error) {
	dir := filepath.Join(root, "sdk-manifests")
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", fmt.Errorf("no workload manifests in %s: %w", dir, err)
	}
	bands := []string{}
	for _, entry := range entries {
		if entry.IsDir() && len(entry.Name()) > 0 && entry.Name()[0] >= '0' && entry.Name()[0] <= '9' {
			bands = append(bands, entry.Name())
		}
	}
	if len(bands) == 0 {
		return "", fmt.Errorf("no workload manifests in %s", dir)
	}
	sort.Slice(bands, func(i, j int) bool { return versionLess(bands[i], bands[j]) })
	return bands[len(bands)-1], nil
}

func versionLess(a, b string) bool {
	left, right := strings.Split(a, "."), strings.Split(b, ".")
	for i := 0; i < len(left) && i < len(right); i++ {
		x, _ := strconv.Atoi(left[i])
		y, _ := strconv.Atoi(right[i])
		if x != y {
			return x < y
		}
	}
	return len(left) < len(right)
}

var platformsPattern = regexp.MustCompile(`"platforms"\s*:\s*\[([^\]]*)\]`)

// widenManifests adds the Linux host to every mono toolchain pack that lists macOS.
func widenManifests(root, host string) (int, error) {
	band, err := SDKBand(root)
	if err != nil {
		return 0, err
	}
	pattern := filepath.Join(root, "sdk-manifests", band, "microsoft.net.workload.mono.toolchain.*", "*", "WorkloadManifest.json")
	paths, err := filepath.Glob(pattern)
	if err != nil {
		return 0, err
	}
	changed := 0
	for _, path := range paths {
		data, err := os.ReadFile(path)
		if err != nil {
			return changed, err
		}
		text := widen(string(data), host)
		if text == string(data) {
			continue
		}
		if err := os.WriteFile(path, []byte(text), 0644); err != nil {
			return changed, err
		}
		changed++
	}
	return changed, nil
}

func widen(text, host string) string {
	return platformsPattern.ReplaceAllStringFunc(text, func(match string) string {
		parts := platformsPattern.FindStringSubmatch(match)
		if len(parts) < 2 || strings.Contains(parts[1], host) || !strings.Contains(parts[1], "osx-") {
			return match
		}
		return strings.TrimSuffix(match, "]") + fmt.Sprintf(`, "%s" ]`, host)
	})
}
