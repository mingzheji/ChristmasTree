# ChristmasTree

- Verify changes with `go vet ./...` and `go test -count=1 ./...`.
- Package with `go tool mygo build -skip-installer` (output in `build/windows-amd64/`). The running app locks that exe; add `-o build/next` to build beside it.
- Check visuals without a window: `TREE_SNAP_DIR=build/snap go test -run TestGatherSnapshots .` renders key frames through the real shaders on the CPU (README lists the `TREE_SNAP_*` options).
- Source files are checked out with CRLF line endings (git autocrlf). Keep them when editing.
- `gofmt` is not on PATH; use `"$(go env GOROOT)/bin/gofmt"`. `widget_topmost_windows.go` is not gofmt-clean; leave its formatting alone unless asked.
- UI tests use `ui.NewTester`, which rasterizes every frame on the CPU. Keep the window small (800x560), pause the scene for deterministic frames, and step scene state directly instead of advancing many frames.
- Measure frame rate on the real GPU with `TREE_BENCH_OUT=build/bench.txt MYGO_UNCAPPED=1 go test -count=1 .` (add `TREE_BENCH_PHOTOS=12` for photos, drop `MYGO_UNCAPPED` to follow the display's refresh). It runs about 12 s and shows only a two pixel strip at the left edge of the primary display. See `gpu_bench_test.go`.
- Frames are bound by the CPU: `treeScene.draw` runs per particle on the main thread and each quad costs again in mygo's instance builder. Cull or skip quads rather than shrinking them.
- Never put a rounded `p.Clip` inside a rotating `p.Transform`: mygo rasterizes that clip mask on the CPU every frame (12 photos drawn that way took the nebula from 150 to 14 fps). Bake rounded corners into the bitmap instead, as `photoCardImage` does.
