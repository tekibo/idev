package darwin

// patchScript patches an extracted Darwin SDK for Linux Swift Build. It runs
// every platform the SDK ships, including the simulator platforms.
const patchScript = patchPlatformScript + patchSettingsScript + patchToolsetScript + patchSpecsScript
