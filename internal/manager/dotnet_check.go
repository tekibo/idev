package manager

import (
	"github.com/tekibo/idev/internal/manager/doctor"
	"github.com/tekibo/idev/internal/platform/execx"
)

// DotnetCheck is the .NET arm diagnostic.
type DotnetCheck = doctor.Check

// DotnetDoctor returns the .NET arm check.
func (a *App) DotnetDoctor() DotnetCheck {
	return doctor.Dotnet(a.Config, execx.Exec{})
}
