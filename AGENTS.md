# ChristmasTree

- Verify changes with `go vet ./...` and `go test -count=1 ./...`.
- Package with `go tool mygo build -skip-installer` (output in `build/windows-amd64/`). The running app locks that exe; add `-o build/next` to build beside it.
- Check visuals without a window: `TREE_SNAP_DIR=build/snap go test -run TestGatherSnapshots .` renders key frames through the real shaders on the CPU (README lists the `TREE_SNAP_*` options).
- Source files are checked out with CRLF line endings (git autocrlf). Keep them when editing.
- `gofmt` is not on PATH; use `"$(go env GOROOT)/bin/gofmt"`. `widget_topmost_windows.go` is not gofmt-clean; leave its formatting alone unless asked.
- UI tests use `ui.NewTester`, which rasterizes every frame on the CPU. Keep the window small (800x560), pause the scene for deterministic frames, and step scene state directly instead of advancing many frames.
