package cli

import (
	"fmt"
	"os"
)

func setupB8Step(b8 []string, swiftOnly, xtoolOnly, appleToolsOnly, pymobileOnly, cocoapodsOnly bool,
	force, dryRun bool) (int, bool) {
	if len(b8) == 0 {
		return 0, false
	}
	if swiftOnly || xtoolOnly || appleToolsOnly || pymobileOnly || cocoapodsOnly {
		fmt.Fprintln(os.Stderr, "idev setup: --rcodesign/--ipsw/--swift-build/--node/--xcode/--xcode-tools/--dotnet/--rust/--games/--shells run as their own setup step")
		return 2, true
	}
	return setupB8(b8, force, dryRun), true
}

func setupB8(flags []string, force, dryRun bool) int {
	for _, flag := range flags {
		switch flag {
		case "--rcodesign":
			if code := setupRcodesign(force, dryRun); code != 0 {
				return code
			}
		case "--ipsw":
			if code := setupIpsw(force, dryRun); code != 0 {
				return code
			}
		case "--swift-build":
			if code := setupSwiftBuild(force, dryRun); code != 0 {
				return code
			}
		case "--node":
			if code := setupNode(force, dryRun); code != 0 {
				return code
			}
		case "--xcode":
			if code := setupXcode(force, dryRun); code != 0 {
				return code
			}
		case "--xcode-tools":
			if code := setupXcodeTools(force, dryRun); code != 0 {
				return code
			}
		case "--dotnet":
			if code := setupDotnet(force, dryRun); code != 0 {
				return code
			}
		case "--rust":
			if code := setupRust(force, dryRun); code != 0 {
				return code
			}
		case "--games":
			if code := setupGames(force, dryRun); code != 0 {
				return code
			}
		case "--shells":
			if code := setupShells(force, dryRun); code != 0 {
				return code
			}
		}
	}
	return 0
}
