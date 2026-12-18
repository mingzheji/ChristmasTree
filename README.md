# ChristmasTree

**English** | [简体中文](./README.zh-CN.md)

A lightweight, cross-platform **pure Go native GPU** 3D particle Christmas tree desktop application & transparent desktop widget, built with [`mygo`](https://github.com/egoist/mygo) (`mygo/ui`, Kage GPU shaders, and `mygo/audio`).

- **Zero WebView / Zero Browser Runtime**: Renders directly on **Direct3D 11 (Windows)** and **Metal (macOS)** using a single GPU instanced draw call.
- **3D Visuals & Layered Depth**:
  - 8-tier stardust pine canopy, 3-strand traveling fiber-optic ribbon light flow, gem ornaments, outer 6-fold crystalline snowflake clusters, 3D particle gift boxes with ribbon bows, triple holographic base rings, and Bethlehem star topper.
  - Near / mid / far depth-of-field sizing, brightness, and twinkle frequency separation.
  - 5 dream themes (`流金梦境`, `午夜蓝星`, `极光幻境`, `玫瑰星海`, `月光森境`), aurora curtains, snowy peaks and moonlight reflected on a frozen lake.
  - Hold the right mouse button and swipe up to scatter the tree into a field of drifting particles. Swipe down to bring it back.
  - Cinematic assembly: drifting stardust fills the screen, a vortex draws it into three braided streams that climb ever faster, the topper gathers itself for a beat, then the Bethlehem star ignites and a wave of light sweeps down the tree. Particles flash as they land and cool from white gold to their theme color, under a full-screen bloom in the main window.
  - Staged entrances and a scene that answers: the three ribbons are drawn from the ground up like pens of light, the ornaments ride into the star and burst out of it as meteors when it ignites; the stream and the flash mirror on the frozen lake, the shockwave pushes the snow aside, and the camera pulls back before a slow push-in.
- **Pure Go Synthesized Audio**:
  - Four-part particle-to-tree assembly sound effect (low drone and rising stardust vortex + Lydian harp arpeggio accelerating with the vortex + a beat of near silence before ignition + crystalline star chime chord with a descending arpeggio).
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
| `S` | Toggle Assembly Sound Effect |
| `M` | Toggle Christmas Music Box |
| `N` | Play the next music box track |
| `Space` | Pause / Resume |
| `H` | Hide the controls and title. Press again or hover in the upper right and click to restore them. |
| `F` / `Esc` | Toggle / Exit Fullscreen |
| `0` / Double-Click | Reset Camera Angle & Zoom |

## Build & Run

Requires Go 1.24+ (no Node.js / Vite required):

```bash
# Run in development
go run .

# Run tests (shader compilation, UI hit-testing, widget transparency)
go test ./...

# Render key frames of the assembly to PNG through the real shaders on the CPU, to check the picture without a window
# Optional: TREE_SNAP_TIMES=1.7,4.3  TREE_SNAP_SIZE=1280x780  TREE_SNAP_MODE=intro|replay|nebula|widget
TREE_SNAP_DIR=build/snap go test -run TestGatherSnapshots .

# Build desktop executable & installer (Windows / macOS)
go tool mygo build

# Windows one-click test + build (and optionally launch with -Run)
./scripts/build.ps1
./scripts/build.ps1 -Run
```
