package main

import (
	"math"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"
)

func TestShadersAndAudioCompile(t *testing.T) {
	if _, err := shader.Compile(skyShaderSrc); err != nil {
		t.Fatalf("sky.kage compile failed: %v", err)
	}
	if _, err := shader.Compile(particleShaderSrc); err != nil {
		t.Fatalf("particle.kage compile failed: %v", err)
	}
	if snd := synthAssembleSound(); snd == nil {
		t.Fatal("synthAssembleSound returned nil")
	}
	if snd := synthMusicBoxNote(392.0, 196.0); snd == nil {
		t.Fatal("synthMusicBoxNote returned nil")
	}
}

func TestMainButtonsClickable(t *testing.T) {
	ctrl := newAppController()
	defer ctrl.sound.StopAll()
	mv := newMainViewState(ctrl)
	mv.scene.paused = true // keep frames deterministic in tester

	tr := ui.NewTester(mv.view, 1200, 780)

	if err := tr.Click("化作银河星云"); err != nil {
		t.Fatalf("click 化作银河星云 failed: %v", err)
	}
	if !mv.scene.scattered {
		t.Fatal("expected scattered=true after clicking 化作银河星云")
	}

	if err := tr.Click("螺旋盘旋复原"); err != nil {
		t.Fatalf("click 螺旋盘旋复原 failed: %v", err)
	}
	if mv.scene.scattered {
		t.Fatal("expected scattered=false after clicking 螺旋盘旋复原")
	}

	if err := tr.Click("✦ 汇聚音效：开"); err != nil {
		t.Fatalf("click ✦ 汇聚音效：开 failed: %v", err)
	}
	if ctrl.sound.SfxEnabled() {
		t.Fatal("expected sfx disabled after clicking toggle")
	}

	if err := tr.Click("隐藏面板 (H)"); err != nil {
		t.Fatalf("click 隐藏面板 (H) failed: %v", err)
	}
	if mv.hudOpen {
		t.Fatal("expected hudOpen=false after clicking 隐藏面板 (H)")
	}
}

func TestWidgetCornersTransparentAndButtonsClickable(t *testing.T) {
	ctrl := newAppController()
	defer ctrl.sound.StopAll()
	wv := newWidgetViewState(ctrl)
	wv.scene.paused = true

	tr := ui.NewTester(wv.view, 360, 460)
	img := tr.Image()
	// 四个角必须完全透明 (A == 0)，杜绝大黑边
	corners := [][2]int{{2, 2}, {357, 2}, {2, 457}, {357, 457}}
	for _, pt := range corners {
		c := img.RGBAAt(pt[0], pt[1])
		if c.A != 0 {
			t.Fatalf("widget corner (%d,%d) is not transparent: rgba=(%d,%d,%d,%d)", pt[0], pt[1], c.R, c.G, c.B, c.A)
		}
	}

	// 悬停后工具栏按钮应可点击（换色、亮底）
	tr.Move(180, 200)
	prevTheme := wv.scene.themeIdx
	if err := tr.Click("换色"); err != nil {
		t.Fatalf("click widget 换色 failed: %v", err)
	}
	if wv.scene.themeIdx == prevTheme {
		t.Fatal("expected theme to change after clicking widget 换色")
	}
	if wv.scene.themeBlend >= 1.0 {
		t.Fatalf("expected smooth theme transition to start (themeBlend < 1), got %v", wv.scene.themeBlend)
	}

	// 验证平滑换色插值在中途处于起止色之间，结束后精确收敛到目标色
	midBefore := wv.scene.curVis.ring
	wv.scene.advanceThemeTransition(themeTransitionDur * 0.5)
	midAfter := wv.scene.curVis.ring
	if midAfter == midBefore {
		t.Fatal("expected curVis.ring to interpolate during theme cross-fade")
	}
	wv.scene.advanceThemeTransition(themeTransitionDur)
	if wv.scene.themeBlend != 1.0 || wv.scene.curVis.ring != themes[wv.scene.themeIdx].ring {
		t.Fatal("expected theme transition to converge cleanly to target theme")
	}

	// 开启浅色背景增强后，挂件四角仍必须严格保持全透明 (A == 0)
	if err := tr.Click("亮底"); err != nil {
		t.Fatalf("click widget 亮底 failed: %v", err)
	}
	if !wv.scene.lightBgBoost {
		t.Fatal("expected lightBgBoost=true after clicking 亮底")
	}
	imgBoost := tr.Image()
	for _, pt := range corners {
		c := imgBoost.RGBAAt(pt[0], pt[1])
		if c.A != 0 {
			t.Fatalf("widget corner (%d,%d) not transparent in lightBgBoost mode: rgba=(%d,%d,%d,%d)", pt[0], pt[1], c.R, c.G, c.B, c.A)
		}
	}
}

func TestMusicTrackSwitching(t *testing.T) {
	if len(melodyTracks) < 2 {
		t.Fatalf("expected at least 2 melody tracks, got %d", len(melodyTracks))
	}
	ctrl := newAppController()
	defer ctrl.sound.StopAll()

	if ctrl.sound.TrackLabel() != "平安夜" {
		t.Fatalf("expected initial track 平安夜, got %s", ctrl.sound.TrackLabel())
	}
	next := ctrl.NextMusicTrack()
	if next != "铃儿响叮当" {
		t.Fatalf("expected next track 铃儿响叮当, got %s", next)
	}
	if !ctrl.sound.MusicEnabled() {
		t.Fatal("expected music to auto-start on NextMusicTrack")
	}
	if ctrl.GetState().MusicTrack != 1 {
		t.Fatalf("expected state.MusicTrack=1, got %d", ctrl.GetState().MusicTrack)
	}
	back := ctrl.NextMusicTrack()
	if back != "平安夜" {
		t.Fatalf("expected cycling back to 平安夜, got %s", back)
	}
}

func TestMainWindowGestures(t *testing.T) {
	ctrl := newAppController()
	defer ctrl.sound.StopAll()
	scene := newTreeScene(false, 0, 0, false, ctrl.sound)

	// 1. 右划切换下一套主题
	scene.handlePointer(ui.InputEvent{Kind: ui.InputPointerDown, Button: 1, X: 300, Y: 300})
	scene.handlePointer(ui.InputEvent{Kind: ui.InputPointerMove, Button: 1, X: 420, Y: 305})
	scene.handlePointer(ui.InputEvent{Kind: ui.InputPointerUp, Button: 1, X: 460, Y: 308})
	if scene.themeIdx != 1 {
		t.Fatalf("expected right swipe to advance theme to 1, got %d", scene.themeIdx)
	}

	// 2. 左划回到上一套主题
	scene.handlePointer(ui.InputEvent{Kind: ui.InputPointerDown, Button: 1, X: 460, Y: 300})
	scene.handlePointer(ui.InputEvent{Kind: ui.InputPointerMove, Button: 1, X: 350, Y: 302})
	scene.handlePointer(ui.InputEvent{Kind: ui.InputPointerUp, Button: 1, X: 300, Y: 304})
	if scene.themeIdx != 0 {
		t.Fatalf("expected left swipe to return theme to 0, got %d", scene.themeIdx)
	}

	// 3. 上划化作银河星云
	scene.handlePointer(ui.InputEvent{Kind: ui.InputPointerDown, Button: 1, X: 400, Y: 420})
	scene.handlePointer(ui.InputEvent{Kind: ui.InputPointerMove, Button: 1, X: 404, Y: 320})
	scene.handlePointer(ui.InputEvent{Kind: ui.InputPointerUp, Button: 1, X: 406, Y: 260})
	if !scene.scattered {
		t.Fatal("expected up swipe to scatter tree into nebula")
	}

	// 4. 下划螺旋复原
	scene.handlePointer(ui.InputEvent{Kind: ui.InputPointerDown, Button: 1, X: 400, Y: 260})
	scene.handlePointer(ui.InputEvent{Kind: ui.InputPointerMove, Button: 1, X: 402, Y: 340})
	scene.handlePointer(ui.InputEvent{Kind: ui.InputPointerUp, Button: 1, X: 405, Y: 420})
	if scene.scattered {
		t.Fatal("expected down swipe to gather tree back")
	}

	// 5. 画圈识别
	var circle []gesturePt
	for i := 0; i <= 24; i++ {
		ang := float64(i) / 24.0 * math.Pi * 2.0
		circle = append(circle, gesturePt{
			x: 500 + math.Cos(ang)*75,
			y: 360 + math.Sin(ang)*75,
		})
	}
	if got := recognizeGesture(circle); got != "circle" {
		t.Fatalf("expected circle gesture, got %q", got)
	}

	// 6. 触控板双指横向滑动旋转
	rotBefore := scene.rotY
	if !scene.handlePointer(ui.InputEvent{Kind: ui.InputScroll, Precise: true, DX: 40, DY: 2}) {
		t.Fatal("expected horizontal touchpad scroll to be handled")
	}
	if scene.rotY <= rotBefore {
		t.Fatalf("expected rotY to increase on horizontal scroll, before=%v after=%v", rotBefore, scene.rotY)
	}
}
