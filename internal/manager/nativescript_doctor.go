package manager

import "github.com/tekibo/idev/internal/manager/doctor"

// NativescriptCheck is the arm diagnostic.
type NativescriptCheck = doctor.Check

// NativescriptDoctor returns the NativeScript arm check.
func (a *App) NativescriptDoctor() NativescriptCheck {
	return doctor.Nativescript(a.Config, a.Runner)
}
