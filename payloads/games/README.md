# Game shells

Two drivers export an iOS Xcode project; the generic xcode arm builds it.

```bash
idev setup --flow games
idev godot export|build|doctor
idev unity export|build|doctor
```

Godot's official Linux editor and iOS export template are downloaded by idev at
pinned URLs and checked against `sources.lock` SHA-256 (and the release
SHA-512). Unity is external: idev never installs the editor, its modules, or a
license. See [`SOURCE.md`](SOURCE.md) for the upstream origin and changes.
