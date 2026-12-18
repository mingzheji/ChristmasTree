package main

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"runtime/pprof"
	"strconv"
	"sync/atomic"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// TREE_BENCH_OUT=build/bench.txt MYGO_UNCAPPED=1 go test -count=1 . measures
// frame times on the GPU instead of running the tests: the tree at rest, the
// burst into a nebula and the nebula once it drifts, in a window the size of
// the primary display. Only a two pixel strip of it shows, at the display's
// left edge, since a window out of sight presents without waiting for the GPU.
// Without MYGO_UNCAPPED frames follow the display's refresh, as the app's do.
// TREE_BENCH_PHOTOS hangs that many photos; TREE_BENCH_PROFILE writes a CPU
// profile of the drifting nebula.
func TestMain(m *testing.M) {
	out := os.Getenv("TREE_BENCH_OUT")
	if out == "" {
		os.Exit(m.Run())
	}
	scene := newTreeScene(false, 0, 0, false, nil)
	scene.assemblePending = false
	scene.assembleTime = gatherDoneAt + 2
	photos, _ := strconv.Atoi(os.Getenv("TREE_BENCH_PHOTOS"))
	if photos > 0 {
		dir, err := os.MkdirTemp("", "tree-bench")
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
		defer os.RemoveAll(dir)
		var paths []string
		for i := range photos {
			img := image.NewRGBA(image.Rect(0, 0, 900, 600+300*(i%2)))
			for y := range img.Rect.Dy() {
				for x := range 900 {
					img.SetRGBA(x, y, color.RGBA{uint8(40 + x/5 + i*8), uint8(60 + y/5), uint8(200 - i*6), 255})
				}
			}
			var buf bytes.Buffer
			png.Encode(&buf, img)
			paths = append(paths, filepath.Join(dir, fmt.Sprintf("%02d.png", i)))
			os.WriteFile(paths[i], buf.Bytes(), 0o644)
		}
		scene.photoLib = newPhotoLibrary()
		scene.photoLib.add(paths)
	}

	var frames, slow, worst, size atomic.Int64
	var last time.Time
	view := func(c *ui.Context) {
		c.Root().Background(ui.Hex("#030612"))
		ui.Box(c).Fill().Draw(func(p *ui.Painter, r ui.Rect) {
			size.Store(int64(r.W)<<16 | int64(r.H))
			scene.draw(p, r)
			now := time.Now()
			if gap := now.Sub(last).Microseconds(); !last.IsZero() {
				worst.Store(max(worst.Load(), gap))
				if gap > 20000 {
					slow.Add(1)
				}
			}
			last = now
			frames.Add(1)
		})
	}

	mygo.App.WhenReady(func() {
		d := mygo.Screen.PrimaryDisplay()
		win := mygo.NewWindow(mygo.WindowOptions{
			Title:           "ChristmasTree benchmark",
			Width:           d.Bounds.Width,
			Height:          d.Bounds.Height,
			X:               d.Bounds.X - d.Bounds.Width + 2,
			Y:               d.Bounds.Y,
			AlwaysOnTop:     true,
			Hidden:          true,
			Frameless:       true,
			SkipTaskbar:     true,
			DisableShadow:   true,
			BackgroundColor: "#030612",
			Content:         ui.View(view),
		})
		win.ShowInactive()
		go func() {
			var report string
			measure := func(name string, span time.Duration) {
				worst.Store(0)
				slow.Store(0)
				from, start := frames.Load(), time.Now()
				time.Sleep(span)
				n, took := frames.Load()-from, time.Since(start).Seconds()
				report += fmt.Sprintf("%-22s %6.1f fps  %5.2f ms/frame  (%4d frames, %3d over 20 ms, worst %5.1f ms)\n",
					name, float64(n)/took, 1000*took/float64(max(n, 1)), n, slow.Load(), float64(worst.Load())/1000)
			}
			time.Sleep(500 * time.Millisecond)
			win.Update(func() {})
			time.Sleep(2 * time.Second)
			measure("tree at rest", 2500*time.Millisecond)
			win.Update(scene.scatter)
			measure("scatter, first 0.5 s", 500*time.Millisecond)
			measure("scatter, 0.5-2 s", 1500*time.Millisecond)
			time.Sleep(2 * time.Second)
			if path := os.Getenv("TREE_BENCH_PROFILE"); path != "" {
				if f, err := os.Create(path); err == nil {
					pprof.StartCPUProfile(f)
					defer f.Close()
				}
			}
			measure("nebula, drifting", 2500*time.Millisecond)
			pprof.StopCPUProfile()
			canvas := size.Load()
			report = fmt.Sprintf("canvas %dx%d at %.2fx, %d photos, uncapped=%q\n", canvas>>16, canvas&0xffff, d.ScaleFactor, photos, os.Getenv("MYGO_UNCAPPED")) + report
			fmt.Print(report)
			os.WriteFile(out, []byte(report), 0o644)
			mygo.App.Quit()
		}()
	})
	if err := mygo.App.Run(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
