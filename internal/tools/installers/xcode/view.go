package xcode

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/tekibo/idev/internal/platform/config"
	"github.com/tekibo/idev/internal/platform/execx"
)

// ViewResult reports the arm's SDK view.
type ViewResult struct {
	View    string `json:"view"`
	Source  string `json:"source,omitempty"`
	Ready   bool   `json:"ready"`
	Already bool   `json:"already"`
	Reason  string `json:"reason,omitempty"`
}

func ensureView(cfg config.Config, runner execx.Runner, spec Spec, force bool) (ViewResult, error) {
	source := cfg.SDKRoot()
	if source == "" || !config.IsFile(filepath.Join(source, "info.json")) {
		return ViewResult{View: spec.SDKView, Reason: "no shared Darwin SDK; run idev sdk status"}, nil
	}
	if samePath(source, spec.SDKView) {
		return ViewResult{}, fmt.Errorf("%w: the source SDK is the arm view", ErrSDKView)
	}
	stamp := stampFor(cfg, source)
	if !force && viewCurrent(cfg, spec, stamp) {
		if err := overrideView(cfg, source, spec.SDKView); err != nil {
			return ViewResult{}, err
		}
		return ViewResult{View: spec.SDKView, Source: source, Ready: true, Already: true}, nil
	}
	temp := spec.SDKView + ".tmp"
	_ = os.RemoveAll(temp)
	defer func() { _ = os.RemoveAll(temp) }()
	if err := linkView(source, temp); err != nil {
		return ViewResult{}, err
	}
	if err := overrideView(cfg, source, temp); err != nil {
		return ViewResult{}, err
	}
	_ = os.RemoveAll(spec.SDKView)
	if err := os.Rename(temp, spec.SDKView); err != nil {
		return ViewResult{}, err
	}
	if err := writeStamp(spec.SDKStamp, stamp); err != nil {
		return ViewResult{}, err
	}
	if !config.IsFile(filepath.Join(spec.SDKView, "info.json")) {
		return ViewResult{}, ErrSDKView
	}
	return ViewResult{View: spec.SDKView, Source: source, Ready: true}, nil
}
