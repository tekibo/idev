package darwin

import (
	"bytes"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// appleDoubleMagic starts every AppleDouble resource-fork file macOS writes.
var appleDoubleMagic = []byte{0x00, 0x05, 0x16, 0x07}

// RemoveAppleDouble deletes the AppleDouble ._NAME files a macOS copy leaves in
// an extracted Xcode tree. Only regular files carrying the AppleDouble magic
// are removed; directories, symlinks and real files named ._* stay. It returns
// how many files it removed.
func RemoveAppleDouble(root string) (int, error) {
	removed := 0
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return fmt.Errorf("%s: %w", path, walkErr)
		}
		if entry.IsDir() || !strings.HasPrefix(entry.Name(), "._") {
			return nil
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() {
			return nil
		}
		ok, err := hasAppleDoubleMagic(path)
		if err != nil || !ok {
			return err
		}
		if err := os.Remove(path); err != nil {
			return err
		}
		removed++
		return nil
	})
	return removed, err
}

func hasAppleDoubleMagic(path string) (bool, error) {
	file, err := os.Open(path)
	if err != nil {
		return false, err
	}
	defer file.Close()
	header := make([]byte, len(appleDoubleMagic))
	n, err := io.ReadFull(file, header)
	if err != nil && err != io.ErrUnexpectedEOF && err != io.EOF {
		return false, err
	}
	return n == len(header) && bytes.Equal(header, appleDoubleMagic), nil
}
