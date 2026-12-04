package authstate

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
)

// HashTree returns the digest of every entry under root.
func HashTree(root string) (Tree, error) {
	info, err := os.Lstat(root)
	if err != nil {
		return Tree{}, err
	}
	if !info.IsDir() {
		return hashOne(root, "")
	}
	digest := sha256.New()
	tree := Tree{}
	err = filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if path == root {
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		line, size, err := entryDigest(path, entry)
		if err != nil {
			return err
		}
		_, _ = io.WriteString(digest, rel+"\x00"+line+"\n")
		tree.Files++
		tree.Bytes += size
		return nil
	})
	if err != nil {
		return Tree{}, err
	}
	tree.SHA256 = hex.EncodeToString(digest.Sum(nil))
	return tree, nil
}

// HashFile returns the digest of one file without following symlinks.
func HashFile(path string) (Tree, error) {
	return hashOne(path, "")
}

func hashOne(path, rel string) (Tree, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return Tree{}, err
	}
	entry := fs.FileInfoToDirEntry(info)
	line, size, err := entryDigest(path, entry)
	if err != nil {
		return Tree{}, err
	}
	digest := sha256.New()
	_, _ = io.WriteString(digest, rel+"\x00"+line+"\n")
	return Tree{SHA256: hex.EncodeToString(digest.Sum(nil)), Files: 1, Bytes: size}, nil
}

func entryDigest(path string, entry fs.DirEntry) (string, int64, error) {
	info, err := entry.Info()
	if err != nil {
		return "", 0, err
	}
	mode := fmt.Sprintf("%o", uint32(info.Mode().Perm()))
	switch {
	case info.Mode()&os.ModeSymlink != 0:
		target, err := os.Readlink(path)
		if err != nil {
			return "", 0, err
		}
		sum := sha256.Sum256([]byte(target))
		return "l " + mode + " " + hex.EncodeToString(sum[:]), int64(len(target)), nil
	case info.IsDir():
		return "d " + mode, 0, nil
	case info.Mode().IsRegular():
		sum, err := fileDigest(path)
		if err != nil {
			return "", 0, err
		}
		return "f " + mode + " " + sum, info.Size(), nil
	default:
		return "", 0, fmt.Errorf("auth state: unsupported file type at %s", path)
	}
}

func fileDigest(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer func() { _ = file.Close() }()
	digest := sha256.New()
	if _, err := io.Copy(digest, file); err != nil {
		return "", err
	}
	return hex.EncodeToString(digest.Sum(nil)), nil
}
