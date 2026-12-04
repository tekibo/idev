package darwin

const patchSpecsScript = `
specs = (
    ("usr/share/pm/SwiftBuild_SWBUniversalPlatform.bundle/CopyStringsFile.xcspec", "STRINGS_FILE_INPUT_ENCODING", "utf-8"),
    ("usr/share/pm/SwiftBuild_SWBCore.bundle/CoreBuildSystem.xcspec", "STRINGS_FILE_OUTPUT_ENCODING", "binary"),
    ("usr/share/pm/SwiftBuild_SWBCore.bundle/NativeBuildSystem.xcspec", "STRINGS_FILE_OUTPUT_ENCODING", "binary"),
)
for relative, setting, value in specs:
    path = os.path.join(swift_root, relative)
    if not os.path.isfile(path):
        continue
    with open(path) as handle:
        lines = handle.read().split("\n")
    for index, line in enumerate(lines):
        if f'Name = "{setting}";' in line or f'Name = {setting};' in line:
            for offset in range(index + 1, min(index + 12, len(lines))):
                if "DefaultValue =" in lines[offset]:
                    lines[offset] = re.sub(r'"[^"]*"\s*;', f'"{value}";', lines[offset])
                    break
    with open(path, "w") as handle:
        handle.write("\n".join(lines))
`
