package cli

import (
	"fmt"
	"os"

	"github.com/tekibo/idev/internal/manager"
)

func runSetup(options setupOptions, selection manager.FlowSelection, expoSet bool) int {
	if expoSet && (options.installSelf || options.swiftOnly || options.xtoolOnly ||
		options.appleToolsOnly || options.pythonOnly || options.pymobileOnly ||
		options.cocoapodsOnly || options.payloadsOnly || options.runtimeOnly || len(options.b8) > 0) {
		fmt.Fprintln(os.Stderr, "idev setup: --no-expo applies to the setup flow")
		return 2
	}
	if options.runtimeOnly {
		if options.otherThanRuntime() || len(selection.Flows) > 0 || expoSet {
			fmt.Fprintln(os.Stderr, "idev setup: --runtime runs alone")
			return 2
		}
		return setupRuntime(options.force, options.dryRun)
	}
	if options.baseOnly {
		if options.otherThanBase() || len(selection.Flows) > 0 || expoSet {
			fmt.Fprintln(os.Stderr, "idev setup: --base runs alone")
			return 2
		}
		return setupBase(options.force, options.dryRun, options.asJSON, options.xtoolSource)
	}
	if len(selection.Flows) > 0 {
		if options.otherThanFlow() {
			fmt.Fprintln(os.Stderr, "idev setup: --flow runs as its own setup step")
			return 2
		}
		return setupFlow(selection, options.force, options.dryRun)
	}
	if options.appleToolsOnly {
		if options.swiftOnly || options.xtoolOnly || options.pythonOnly {
			fmt.Fprintln(os.Stderr, "idev setup: --apple-tools runs after --swift and the xtool SDK install")
			return 2
		}
		return setupAppleTools(options.force, options.dryRun)
	}
	if options.multiPlatform {
		return setupMultiPlatform(options.force, options.dryRun)
	}
	if code, handled := setupPythonStep(options.pythonOnly, options.pymobileOnly,
		options.cocoapodsOnly, options.payloadsOnly, options.b8, options.force, options.dryRun); handled {
		return code
	}
	if options.pymobileOnly || options.cocoapodsOnly {
		return setupSharedOnly(options)
	}
	if code, handled := setupB8Step(options.b8, options.swiftOnly, options.xtoolOnly,
		options.appleToolsOnly, options.pymobileOnly, options.cocoapodsOnly, options.force, options.dryRun); handled {
		return code
	}
	if options.payloadsOnly {
		if options.dryRun {
			fmt.Fprintln(os.Stderr, "idev setup: --payloads does not support --dry-run")
			return 2
		}
		return setupPayload(options.force, options.installSelf)
	}
	return setupTail(options.force, options.dryRun, options.installSelf, options.swiftOnly,
		options.xtoolOnly, options.xtoolSource, expoSet, selection)
}

func (o setupOptions) otherThanRuntime() bool {
	return o.installSelf || o.swiftOnly || o.xtoolOnly || o.appleToolsOnly ||
		o.pythonOnly || o.pymobileOnly || o.cocoapodsOnly || o.payloadsOnly || o.baseOnly || len(o.b8) > 0
}

func (o setupOptions) otherThanBase() bool {
	return o.installSelf || o.swiftOnly || o.xtoolOnly || o.appleToolsOnly ||
		o.pythonOnly || o.pymobileOnly || o.cocoapodsOnly || o.payloadsOnly ||
		o.runtimeOnly || len(o.b8) > 0
}

func (o setupOptions) otherThanFlow() bool {
	return o.installSelf || o.swiftOnly || o.xtoolOnly || o.appleToolsOnly ||
		o.pythonOnly || o.pymobileOnly || o.cocoapodsOnly || o.payloadsOnly ||
		o.runtimeOnly || len(o.b8) > 0
}

func setupSharedOnly(options setupOptions) int {
	if options.swiftOnly || options.xtoolOnly || options.appleToolsOnly {
		fmt.Fprintln(os.Stderr, "idev setup: --pymobile/--cocoapods run as their own setup step")
		return 2
	}
	if options.pymobileOnly && options.cocoapodsOnly {
		return setupB7(options.force, options.dryRun)
	}
	if options.pymobileOnly {
		return setupPymobile(options.force, options.dryRun)
	}
	return setupCocoaPods(options.force, options.dryRun)
}
