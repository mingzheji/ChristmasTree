# ChristmasTree

**English** | [简体中文](./README.zh-CN.md)

A lightweight, cross-platform **pure Go native GPU** 3D particle Christmas tree desktop application & transparent desktop widget, built with [`mygo`](https://github.com/egoist/mygo) (`mygo/ui`, Kage GPU shaders, and `mygo/audio`).

- **Zero WebView / Zero Browser Runtime**: Renders directly on **Direct3D 11 (Windows)** and **Metal (macOS)** using a single GPU instanced draw call.
- **3D Visuals & Layered Depth**:
  - 8-tier stardust pine canopy, 3-strand traveling fiber-optic ribbon light flow, gem ornaments, outer 6-fold crystalline snowflake clusters, 3D particle gift boxes with ribbon bows, triple holographic base rings, and Bethlehem star topper.
  - Near / mid / far depth-of-field sizing, brightness, and twinkle frequency separation.
  - 5 dream themes (`流金梦境`, `午夜蓝星`, `极光幻境`, `玫瑰星海`, `月光森境`), aurora curtains, snowy peaks and moonlight reflected on a frozen lake.
  - Hold the right mouse button and swipe up to scatter the tree into a field of drifting particles. Swipe down to bring it back.
  - Cinematic assembly (about 5.5 s): on a black stage drifting stardust fills the screen, a vortex draws it into three braided streams that climb ever faster, the finished tree charges up and bursts into crystal shards that hang for a moment and rush back, then the Bethlehem star ignites, the scene lights up outwards from the star and a wave of light sweeps down the tree. Particles flash as they land and cool from white gold to their theme color, under a full-screen bloom in the main window.
  - Staged entrances and a scene that answers: a comet head leads the three ribbons up from the ground, the ornaments ride into the star and burst out of it as meteors when it ignites; the stream and the flash mirror on the frozen lake, and the shockwave pushes the snow aside.
  - Camera work: it opens low and close to the base, circles and pulls back as the tree grows, pushes into the shards as they hang, falls back as they return and settles after the ignition.
- **Photo Ornaments & Snapshots**:
  - Click "＋ 添加照片" (add photos) or drop image files on the window to hang them on the tree, frameless (up to 24; JPG / PNG / WebP / BMP / GIF). They turn with the tree, appear one by one as the wave of light sweeps down, and drift along when the tree becomes a nebula.
  - Click a photo on the tree to open it, `←` / `→` to browse, `Delete` to take it off. A shrunk copy is kept in the app's data directory so the photos are back next launch; taking one off only deletes that copy, never the original. The desktop widget shows the same photos.
  - "拍照留念" (snapshot) saves the current picture without the controls as a PNG in `ChristmasTree` under the system Pictures folder.
- **Pure Go Synthesized Audio**:
  - Five-part particle-to-tree assembly sound effect (low drone and rising stardust vortex + Lydian harp arpeggio accelerating with the vortex + the thud and crackle of the burst + a quickening inrush as the shards return + crystalline star chime chord with a descending arpeggio).
  - Stereo panning follows the spiral. The star lights up on the bass and bell chord. Music box notes light up the canopy by pitch.
- **Desktop Widget & Multi-Display Support**:
  - Frameless, per-pixel transparent desktop widget with click-through mode, eco FPS/density throttling, and remembered multi-monitor position & scale.

## Shortcuts

| Shortcut | Action |
|---|---|
| `Alt+Shift+P` | Toggle Fullscreen Main Window / Transparent Desktop Widget (global) |
| `Alt+Shift+T` | Toggle Widget Click-Through (global) |
| `C` | Cycle Theme Palette |
| `R` | Replay Spiral Assembly Animation & Sound |
| `B` | Scatter the tree into a drifting nebula (`R` gathers it back) |
| `S` | Toggle Assembly Sound Effect |
| `M` | Toggle Christmas Music Box |
| `N` | Play the next music box track |
| `X` | Toggle crystal needles (crystals or round stardust at the branch tips of the resting tree; the choice is remembered) |
| `P` | Snapshot: save the current picture as a PNG, without the controls |
| `←` / `→` / `Delete` | With a photo open: previous / next / take it off the tree |
| `Space` | Pause / Resume |
| `H` | Show / hide the controls and title (hidden when the main window opens; hovering in the upper right and clicking shows them too) |
| `F` / `Esc` | Toggle / Exit Fullscreen (`Esc` first closes an open photo) |
| `0` / Double-Click | Reset Camera Angle & Zoom |

## Build & Run

Requires Go 1.24+ (no Node.js / Vite required):

```bash
# Run in development
go run .

# Run tests (shader compilation, UI hit-testing, widget transparency)
go test ./...

# Render key frames of the assembly to PNG through the real shaders on the CPU, to check the picture without a window
# Optional: TREE_SNAP_TIMES=1.7,5.6  TREE_SNAP_SIZE=1280x780  TREE_SNAP_THEME=1  TREE_SNAP_MODE=intro|replay|nebula|widget
TREE_SNAP_DIR=build/snap go test -run TestGatherSnapshots .

# Build desktop executable & installer (Windows / macOS)
go tool mygo build

# Windows one-click test + build (and optionally launch with -Run)
./scripts/build.ps1
./scripts/build.ps1 -Run
```
