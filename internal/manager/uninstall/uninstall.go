package uninstall

import "context"

// UninstallReport returns the component-aware kill-switch report.
func (s *Service) UninstallReport(keep []string, purgeAuth bool) (Report, error) {
	return Build(s.Config, keep, purgeAuth)
}

// UninstallApply removes the allowlist paths and writes the receipt.
func (s *Service) UninstallApply(ctx context.Context, report Report) (Receipt, error) {
	return Apply(ctx, report)
}
