# Crash symbolication from Linux

A crashed iOS app leaves an `.ips` report on the phone. Pull it with
`idev device-run --symbolicate` or with pymobiledevice3 directly, then resolve
the frames without a Mac:

```bash
idev ips-symbolicate ./crashes/Report.ips --binary Payload/App.app/App
```

`idev ips-symbolicate` runs `apple-tools/tools/ips-symbolicate.py` with the
private Python. It is the same tool `device-run --symbolicate` calls.

## What the report contains

Line 1 of the report is a JSON header; the rest is one JSON body. The body
holds the exception, the termination reason, the loaded images and the
backtraces. The tool prints:

- the app name, version, bundle id and OS;
- the exception type, signal and subtype;
- the termination namespace, code and indicator;
- the faulting thread number;
- each frame of that thread and of `lastExceptionBacktrace`, as
  `image  symbol+offset`.

## Local resolution

A stripped build leaves frames without symbols. Pass each local Mach-O with
`--binary`; repeat the flag for the app executable and every framework or
dylib. The tool matches by `LC_UUID`, never by file name. A fat file is read
slice by slice, and each slice's own UUID is searchable.

A matched frame resolves against the binary's `LC_SYMTAB`. The nearest
preceding function symbol wins. Only symbols in sections flagged as holding
machine instructions count; STAB and data entries stay out. The frame prints
as `symbol+delta` with `[resolved locally]`. A frame with no matching binary
prints `[no local binary for <image> <uuid>]`.

## Limits

- No dSYM and no DWARF: function symbols only, with no source names or line
  numbers.
- The modern JSON `.ips` form only. An old plain-text report exits non-zero
  with a message.
- A frame resolves at its `imageOffset` as given; there is no return-address
  minus 1 adjustment.
- Swift names stay mangled unless `swift-demangle` is on `PATH`.
- System-library frames rely on the symbols the device already wrote into the
  report; idev ships no system symbol file.
- The tool reads the report and the given binaries only. It writes the report
  text to stdout and errors to stderr, and creates no files.

## Pull and symbolicate in one run

```bash
idev device-run --rsd HOST PORT App.ipa --symbolicate ./crashes
```

The helper installs and launches the app, pulls the reports over the RSD
address it already holds, then prints each report under its file name. It
passes the app executable and every Mach-O under the app's `Frameworks`
directory. An `.ipa` is unpacked to a temporary directory that is removed
afterwards. A report for another app prints too; when no report matches the
app, the run prints a note and exits 0. Only a failed pull exits non-zero.

`--symbolicate` needs `--rsd` or `--over-tailnet`; the USB default has no RSD
address. See [DEVICE-RUN.md](DEVICE-RUN.md) for those modes and their limits.
