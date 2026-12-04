# Game shell payload

Ported from apple-dev `shells/godot/export.sh` and `shells/unity/{build.sh,
X86SimBuild.cs,fix-project.py,libtool}` at commit
`32ec8dcbdf4c91f8145fa3cf987e0aed4e2bb1f8`.

The Godot script no longer downloads anything: idev installs the pinned Linux
editor and iOS export template under `$IDEV_HOME/games` and passes their paths
in `IDEV_GODOT_EDITOR` / `IDEV_GODOT_TEMPLATES`. The Unity script keeps its
external-editor contract (`UNITY_EDITOR`, or the Hub layout), uses the private
Python for `fix-project.py`, and `IdevBuild.cs` replaces `X86SimBuild.cs` with
the idev log marker. The libtool stand-in prefers `llvm-ar` from the private
Swift toolchain.

The samples are not copied.
