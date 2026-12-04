package cli

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/tekibo/idev/internal/manager"
)

func nativescriptDoctor(args []string) int {
	asJSON := false
	for _, arg := range args {
		switch arg {
		case "--json":
			asJSON = true
		case "-h", "--help":
			fmt.Println("Usage: idev nativescript doctor [--json]")
			return 0
		default:
			fmt.Fprintf(os.Stderr, "idev nativescript doctor: unknown option %q\n", arg)
			return 2
		}
	}
	check := manager.New().NativescriptDoctor()
	if asJSON {
		data, err := json.MarshalIndent(check, "", "  ")
		if err != nil {
			fmt.Fprintf(os.Stderr, "idev nativescript doctor: %v\n", err)
			return 2
		}
		fmt.Println(string(data))
	} else {
		fmt.Printf("NativeScript: %s\n", check.Status)
		if check.Version != "" {
			fmt.Printf("version: %s\n", check.Version)
		}
		if check.Detail != "" {
			fmt.Println(check.Detail)
		}
		if check.Hint != "" && !check.OK() {
			fmt.Println("next: " + check.Hint)
		}
	}
	if check.OK() {
		return 0
	}
	return 1
}
