package manager

import "strings"

// ReactNativeDelivery is one `idev rn build-ios` invocation with the delivery
// flags removed from the arguments the protected RN CLI receives.
type ReactNativeDelivery struct {
	Args        []string
	Simulator   bool
	Archive     bool
	ArchivePath string
}

// Env returns the engine overrides for the selected delivery mode. Device
// builds return nil so their environment is unchanged.
func (d ReactNativeDelivery) Env() map[string]string {
	if !d.Simulator {
		return nil
	}
	return map[string]string{"IDEV_RN_PLATFORM": "iphonesimulator"}
}

// ParseReactNativeDelivery splits the RN arm delivery flags from the RN CLI
// arguments. Other React Native commands pass through untouched, including
// run-ios's own --simulator option.
func ParseReactNativeDelivery(args []string) (ReactNativeDelivery, error) {
	delivery := ReactNativeDelivery{Args: append([]string{}, args...)}
	if len(args) == 0 || args[0] != "build-ios" {
		return delivery, nil
	}
	parsed := []string{args[0]}
	for index := 1; index < len(args); index++ {
		arg := args[index]
		switch {
		case arg == "--simulator":
			delivery.Simulator = true
		case arg == "--xcarchive":
			delivery.Archive = true
			if index+1 < len(args) && !strings.HasPrefix(args[index+1], "-") {
				delivery.ArchivePath = args[index+1]
				index++
			}
		case strings.HasPrefix(arg, "--xcarchive="):
			delivery.Archive = true
			delivery.ArchivePath = strings.TrimPrefix(arg, "--xcarchive=")
		default:
			parsed = append(parsed, arg)
		}
	}
	delivery.Args = parsed
	return delivery, nil
}
