package runtime

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func writeWrappers(spec Spec) error {
	if err := os.MkdirAll(spec.Bin, 0755); err != nil {
		return err
	}
	if err := os.MkdirAll(spec.GitCore, 0755); err != nil {
		return err
	}
	for name, real := range spec.ComponentBins() {
		if !isFile(real) {
			return fmt.Errorf("runtime: %s is missing from the package set", real)
		}
		if err := writeWrapper(spec, spec.Bin, name, real, wrapperEnv(spec, name)); err != nil {
			return err
		}
	}
	return writeGitCore(spec)
}

func writeWrapper(spec Spec, dir, name, real, env string) error {
	rel, err := filepath.Rel(spec.RootFS, real)
	if err != nil {
		return err
	}
	script := fmt.Sprintf(`#!/bin/sh
set -eu
self=$(readlink -f -- "$0" 2>/dev/null) || self=$0
here=${self%%/*}
[ "$here" = "$self" ] && here=.
root=$(CDPATH= cd -- "$here/.." && pwd -P) || exit 1
rf="$root/rootfs"
lib="$rf/lib"
%s
exec "$rf/%s" --argv0 %s --library-path "$lib:$rf/usr/lib" "$rf/%s" "$@"
`, env, spec.LoaderRel, shellQuote(name), filepath.ToSlash(rel))
	return writeExec(filepath.Join(dir, name), script)
}

func wrapperEnv(spec Spec, name string) string {
	ca := "$rf/etc/ssl/certs/ca-certificates.crt"
	switch name {
	case "git":
		return strings.Join([]string{
			`export GIT_EXEC_PATH="$root/git-core"`,
			`export GIT_TEMPLATE_DIR="$rf/usr/share/git-core/templates"`,
			`export GIT_SSL_CAINFO="` + ca + `"`,
			`export SSL_CERT_FILE="` + ca + `"`,
			`export CURL_CA_BUNDLE="` + ca + `"`,
		}, "\n")
	case "openssl":
		conf := filepath.Join(spec.RootFS, "etc", "ssl", "openssl.cnf")
		if isFile(conf) {
			return `export OPENSSL_CONF="$rf/etc/ssl/openssl.cnf"`
		}
	case "file":
		return `export MAGIC="$rf/usr/share/misc/magic.mgc"`
	}
	return ":"
}

func writeExec(path, content string) error {
	if err := os.WriteFile(path, []byte(content), 0755); err != nil {
		return err
	}
	return os.Chmod(path, 0755)
}

func isFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

func shellQuote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", `'\''`) + "'"
}
