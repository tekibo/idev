package runtime

import (
	"archive/tar"
	"compress/gzip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

func extractAPK(path, dest string) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer func() { _ = file.Close() }()
	reader, err := gzip.NewReader(file)
	if err != nil {
		return fmt.Errorf("runtime: %s: %w", filepath.Base(path), err)
	}
	defer func() { _ = reader.Close() }()
	archive := tar.NewReader(reader)
	for {
		header, err := archive.Next()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		name, skip := packageEntry(header.Name)
		if skip {
			continue
		}
		target, err := packageTarget(dest, name)
		if err != nil {
			return err
		}
		switch header.Typeflag {
		case tar.TypeDir:
			err = os.MkdirAll(target, 0755)
		case tar.TypeReg:
			err = writePackageFile(archive, target, header.Mode)
		case tar.TypeSymlink:
			err = writePackageLink(dest, target, header.Linkname)
		case tar.TypeLink:
			err = writePackageHardlink(dest, target, header.Linkname)
		}
		if err != nil {
			return fmt.Errorf("runtime: %s: %w", header.Name, err)
		}
	}
}

func packageEntry(name string) (string, bool) {
	name = strings.TrimPrefix(filepath.ToSlash(filepath.Clean(name)), "./")
	name = strings.TrimPrefix(name, "/")
	if name == "" || name == "." {
		return "", true
	}
	base := filepath.Base(name)
	if strings.HasPrefix(base, ".SIGN.") || strings.HasPrefix(base, ".post-") ||
		strings.HasPrefix(base, ".pre-") || base == ".PKGINFO" || base == ".trigger" {
		return "", true
	}
	return name, false
}

func packageTarget(dest, name string) (string, error) {
	target := filepath.Join(dest, filepath.FromSlash(name))
	if !inside(dest, target) {
		return "", fmt.Errorf("runtime: package path escapes root: %s", name)
	}
	return target, nil
}

func writePackageFile(reader io.Reader, target string, mode int64) error {
	if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
		return err
	}
	file, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, os.FileMode(mode)&0777)
	if err != nil {
		return err
	}
	_, copyErr := io.Copy(file, reader)
	closeErr := file.Close()
	if copyErr != nil {
		return copyErr
	}
	return closeErr
}
