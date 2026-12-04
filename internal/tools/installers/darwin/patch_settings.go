package darwin

const patchSettingsScript = `
for platform_name in platforms:
    sdks = os.path.join(platforms_dir, platform_name, "Developer/SDKs")
    if not os.path.isdir(sdks):
        continue
    for name in sorted(os.listdir(sdks)):
        sdk = os.path.join(sdks, name)
        if os.path.islink(sdk) or not os.path.isdir(sdk):
            continue
        json_path = os.path.join(sdk, "SDKSettings.json")
        if os.path.isfile(json_path):
            with open(json_path) as handle:
                settings = json.load(handle)
            props = settings.setdefault("DefaultProperties", {})
            props["STRINGS_FILE_INPUT_ENCODING"] = "utf-8"
            props["STRINGS_FILE_OUTPUT_ENCODING"] = "binary"
            props.setdefault("GENERATE_INTERMEDIATE_TEXT_BASED_STUBS", "NO")
            props.setdefault("GENERATE_TEXT_BASED_STUBS", "NO")
            with open(json_path, "w") as handle:
                json.dump(settings, handle)
        plist_path = os.path.join(sdk, "SDKSettings.plist")
        raw = open(plist_path, "rb").read() if os.path.isfile(plist_path) else b""
        settings = plistlib.loads(raw) if raw else {"DefaultProperties": {}}
        props = settings.setdefault("DefaultProperties", {})
        # Binary, as Xcode ships it: sweetpad's settings catalog reads only that.
        if raw.startswith(b"bplist00") \
                and props.get("GENERATE_INTERMEDIATE_TEXT_BASED_STUBS") == "NO" \
                and props.get("GENERATE_TEXT_BASED_STUBS") == "NO":
            continue
        props["GENERATE_INTERMEDIATE_TEXT_BASED_STUBS"] = "NO"
        props["GENERATE_TEXT_BASED_STUBS"] = "NO"
        with open(plist_path + ".tmp", "wb") as handle:
            plistlib.dump(settings, handle, fmt=plistlib.FMT_BINARY)
        os.replace(plist_path + ".tmp", plist_path)
`
