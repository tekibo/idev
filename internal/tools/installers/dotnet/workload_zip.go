package dotnet

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// extractWorkload writes the nupkg's data/ tree into the manifest directory.
func extractWorkload(data []byte, destination string) error {
	reader, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return err
	}
	for _, file := range reader.File {
		name := file.Name
		if !strings.HasPrefix(name, "data/") || strings.HasSuffix(name, "/") {
			continue
		}
		relative := strings.TrimPrefix(name, "data/")
		target := filepath.Join(destination, filepath.FromSlash(relative))
		if !inside(destination, target) {
			return fmt.Errorf("workload manifest path escapes destination: %s", name)
		}
		if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
			return err
		}
		if err := writeZipEntry(file, target); err != nil {
			return err
		}
	}
	return nil
}

func writeZipEntry(file *zip.File, target string) error {
	input, err := file.Open()
	if err != nil {
		return err
	}
	defer func() { _ = input.Close() }()
	output, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, file.Mode())
	if err != nil {
		return err
	}
	_, copyErr := io.Copy(output, input)
	closeErr := output.Close()
	if copyErr != nil {
		return copyErr
	}
	return closeErr
}
