package darwin

const patchToolsetScript = `
toolset = os.path.join(bundle, "toolset-swb.json")
if os.path.isfile(toolset):
    with open(toolset) as handle:
        data = json.load(handle)
    data.setdefault("swiftCompiler", {})["extraCLIOptions"] = ["-Xfrontend", "-enable-cross-import-overlays"]
    swift_sdk_lib = "/".join(("", "usr", "lib", "swift"))
    data.setdefault("linker", {})["extraCLIOptions"] = ["-lswiftCore", "-L" + swift_sdk_lib, "-all_load"]
    with open(toolset + ".tmp", "w") as handle:
        json.dump(data, handle, indent=4)
    os.replace(toolset + ".tmp", toolset)
`
