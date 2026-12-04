package dotnet

import (
	"archive/tar"
	"compress/gzip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// extractSDK unpacks the .NET SDK tarball, which has no top-level directory.
func extractSDK(archive, destination string) error {
	file, err := os.Open(archive)
	if err != nil {
		return err
	}
	defer func() { _ = file.Close() }()
	gzipReader, err := gzip.NewReader(file)
	if err != nil {
		return err
	}
	defer func() { _ = gzipReader.Close() }()
	reader := tar.NewReader(gzipReader)
	for {
		header, err := reader.Next()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		name := strings.TrimPrefix(filepath.ToSlash(filepath.Clean(header.Name)), "./")
		if name == "." || name == "" {
			continue
		}
		target := filepath.Join(destination, filepath.FromSlash(name))
		if !inside(destination, target) {
			return fmt.Errorf("archive path escapes destination: %s", header.Name)
		}
		if err := entry(reader, header, target, destination); err != nil {
			return err
		}
	}
}

func entry(reader io.Reader, header *tar.Header, target, destination string) error {
	mode := os.FileMode(header.Mode) & 0777
	if mode == 0 {
		mode = 0600
	}
	switch header.Typeflag {
	case tar.TypeDir:
		return os.MkdirAll(target, mode|0700)
	case tar.TypeReg:
		if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
			return err
		}
		file, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, mode)
		if err != nil {
			return err
		}
		_, copyErr := io.Copy(file, reader)
		closeErr := file.Close()
		if copyErr != nil {
			return copyErr
		}
		return closeErr
	case tar.TypeSymlink:
		resolved := header.Linkname
		if !filepath.IsAbs(resolved) {
			resolved = filepath.Join(filepath.Dir(target), resolved)
		}
		if !inside(destination, resolved) {
			return fmt.Errorf("archive: symlink escapes destination: %s", header.Linkname)
		}
		if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
			return err
		}
		_ = os.Remove(target)
		return os.Symlink(header.Linkname, target)
	case tar.TypeLink:
		source := filepath.Join(destination, filepath.FromSlash(header.Linkname))
		if !inside(destination, source) {
			return fmt.Errorf("archive: hardlink escapes destination: %s", header.Linkname)
		}
		return os.Link(source, target)
	default:
		return nil
	}
}

func inside(root, target string) bool {
	root = filepath.Clean(root)
	target = filepath.Clean(target)
	return target == root || strings.HasPrefix(target, root+string(os.PathSeparator))
}
