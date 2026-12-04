package cli

import (
	helptree "github.com/tekibo/idev/internal/cli/help"
	"github.com/tekibo/idev/internal/manager"
)

// Xcframework wraps prebuilt frameworks or libraries as an .xcframework
// through the generic Xcode arm's packager.
func Xcframework(args []string) int {
	if len(args) == 0 || wantsHelp(args) {
		return helptree.Show([]string{"xcframework"}, JSON)
	}
	app := manager.New()
	command, err := app.XcframeworkCommand(args)
	return runUpstream("xcframework", app, command, err)
}
