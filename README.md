# ChristmasTree

**English** | [简体中文](./README.zh-CN.md)

A lightweight, cross-platform **pure Go native GPU** 3D particle Christmas tree desktop application & transparent desktop widget, built with [`mygo`](https://github.com/egoist/mygo) (`mygo/ui`, Kage GPU shaders, and `mygo/audio`).

- **Zero WebView / Zero Browser Runtime**: Renders directly on **Direct3D 11 (Windows)** and **Metal (macOS)** using a single GPU instanced draw call.
- **3D Visuals & Layered Depth**:
  - 8-tier stardust pine canopy, 3-strand traveling fiber-optic ribbon light flow, gem ornaments, outer 6-fold crystalline snowflake clusters, 3D particle gift boxes with ribbon bows, triple holographic base rings, and Bethlehem star topper.
  - Near / mid / far depth-of-field sizing, brightness, and twinkle frequency separation.
  - 5 dream themes (`流金梦境`, `午夜蓝星`, `极光幻境`, `玫瑰星海`, `月光森境`), aurora curtains, snowy peaks and moonlight reflected on a frozen lake.
  - Hold the right mouse button and swipe up to scatter the tree into a field of drifting particles. Swipe down to bring it back.
- **Pure Go Synthesized Audio**:
  - Three-stage particle-to-tree spiral assembly sound effect (rising stardust vortex + accelerating Lydian harp arpeggio + crystalline star chime chord).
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

# Build desktop executable & installer (Windows / macOS)
go tool mygo build

# Windows one-click test + build (and optionally launch with -Run)
./scripts/build.ps1
./scripts/build.ps1 -Run
```
