// Package nativescript wraps the NativeScript payload scripts.
package nativescript

import (
	"errors"
	"path/filepath"
	"strings"

	"github.com/tekibo/idev/internal/platform/config"
	"github.com/tekibo/idev/internal/platform/execx"
)

// ErrMissing reports that the NativeScript payload is absent.
var ErrMissing = errors.New("NativeScript payload not found; run idev nativescript setup")

// ErrInvalidCommand rejects path separators and traversal in a script name.
var ErrInvalidCommand = errors.New("invalid NativeScript command")

// ValidName reports whether one script name stays inside the payload.
func ValidName(name string) bool {
	return name != "" && name != "." && name != ".." && filepath.Base(name) == name && !strings.ContainsAny(name, `/\`)
}

// Client runs the NativeScript payload scripts.
type Client struct {
	Config config.Config
	Runner execx.Runner
}

// New builds a NativeScript script client.
func New(cfg config.Config, runner execx.Runner) *Client {
	return &Client{Config: cfg, Runner: runner}
}

// Command returns the command for one payload script.
func (c *Client) Command(name string, args []string) (execx.Command, error) {
	if !ValidName(name) {
		return execx.Command{}, ErrInvalidCommand
	}
	path := c.Config.NativescriptScript(name)
	if !config.IsExec(path) {
		return execx.Command{}, ErrMissing
	}
	return execx.Command{Name: path, Args: args, Env: c.Config.NativescriptEnv()}, nil
}

// Preview returns the command preview for one payload script.
func (c *Client) Preview(name string, args []string) string {
	if !ValidName(name) {
		return ""
	}
	return execx.Command{Name: c.Config.NativescriptScript(name), Args: args}.Preview()
}
