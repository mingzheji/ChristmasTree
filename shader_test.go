package main

import (
	"math"
	"testing"
	"time"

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
	if snd := synthScatterSound(); snd == nil {
		t.Fatal("synthScatterSound returned nil")
	}
	if snd := synthThemeChimeSound(); snd == nil {
		t.Fatal("synthThemeChimeSound returned nil")
	}
	if snd := synthWishChordSound(); snd == nil {
		t.Fatal("synthWishChordSound returned nil")
	}
	if snd := synthWandChimeNote(880.0); snd == nil {
		t.Fatal("synthWandChimeNote returned nil")
	}
	if snd := synthSleighBellsSound(); snd == nil {
		t.Fatal("synthSleighBellsSound returned nil")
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
	tr.Move(1130, 32)
	if err := tr.Click("显示面板 (H)"); err != nil || !mv.hudOpen {
		t.Fatalf("could not restore hidden panel by mouse: %v", err)
	}
	small := ui.NewTester(mv.view, 800, 560)
	if err := small.Click("继续 (Space)"); err != nil || mv.scene.paused {
		t.Fatalf("bottom controls unreachable at minimum window size: %v", err)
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

func TestCameraGestureStage2Effects(t *testing.T) {
	ctrl := newAppController()
	defer ctrl.sound.StopAll()
	scene := newTreeScene(false, 0, 0, false, ctrl.sound)
	scene.camGesture = ctrl.camGesture

	makeLM := func(cx, cy float64) [][2]float64 {
		lm := make([][2]float64, 21)
		for i := range lm {
			lm[i] = [2]float64{cx + float64(i%5-2)*0.02, cy + float64(i/5-2)*0.02}
		}
		return lm
	}

	setFrame := func(fr handFrame) {
		fr.OK = true
		fr.At = time.Now()
		ctrl.camGesture.mu.Lock()
		ctrl.camGesture.enabled = true
		ctrl.camGesture.ready = true
		ctrl.camGesture.lastFrame = fr
		ctrl.camGesture.mu.Unlock()
	}

	// 1. 张开手掌保持 >220ms -> 爆散为银河星云 + 冲击波
	setFrame(handFrame{
		Hand: true, Hands: 1, Gesture: "open", Openness: 0.92,
		X: 0.5, Y: 0.5, VX: 1.2, VY: 0.1, IndexX: 0.48, IndexY: 0.36,
		LM: makeLM(0.5, 0.5),
	})
	for i := 0; i < 6; i++ {
		scene.updateCameraGesture(0.05, 0, 0, 1200, 780)
	}
	if !scene.scattered {
		t.Fatal("expected open palm hold to scatter tree into nebula")
	}
	if len(scene.shockWaves) == 0 {
		t.Fatal("expected shockWaves to spawn on open palm scatter")
	}
	if math.Abs(scene.hand.windX) < 0.1 {
		t.Fatalf("expected hand sweep VX to drive snow windX, got %v", scene.hand.windX)
	}

	// 2. 合上手掌/握拳保持 >200ms -> 螺旋汇聚复原
	setFrame(handFrame{
		Hand: true, Hands: 1, Gesture: "fist", Openness: 0.12,
		X: 0.5, Y: 0.5, IndexX: 0.5, IndexY: 0.5,
		LM: makeLM(0.5, 0.5),
	})
	for i := 0; i < 6; i++ {
		scene.updateCameraGesture(0.05, 0, 0, 1200, 780)
	}
	if scene.scattered {
		t.Fatal("expected fist hold to gather nebula back into Christmas tree")
	}

	// 3. 比耶保持 >280ms -> 波浪染色切换主题
	prevTheme := scene.themeIdx
	setFrame(handFrame{
		Hand: true, Hands: 1, Gesture: "peace", Openness: 0.55,
		X: 0.5, Y: 0.35, IndexX: 0.48, IndexY: 0.25,
		LM: makeLM(0.5, 0.35),
	})
	for i := 0; i < 8; i++ {
		scene.updateCameraGesture(0.05, 0, 0, 1200, 780)
	}
	if scene.themeIdx == prevTheme {
		t.Fatal("expected peace gesture to switch theme")
	}
	if math.Abs(scene.themeWaveOriginY-0.35) > 0.05 {
		t.Fatalf("expected theme wave origin Y near hand height 0.35, got %v", scene.themeWaveOriginY)
	}

	// 4. 验证波浪换色中途产生 waveFlash，并在结束时完全收敛
	scene.advanceThemeTransition(themeTransitionDur * 0.45)
	flashed := false
	for i := range scene.treeParticles {
		if scene.treeParticles[i].waveFlash > 0.1 {
			flashed = true
			break
		}
	}
	if !flashed {
		t.Fatal("expected wave-front transition to trigger waveFlash along the color wave")
	}
	scene.advanceThemeTransition(themeTransitionDur)
	if scene.themeBlend != 1.0 {
		t.Fatalf("expected themeBlend=1.0 after transition completes, got %v", scene.themeBlend)
	}

	// 5. 全息星尘手 HUD 与魔法光标正常生成 GPU 实例化数据（含双层旋转金色星芒法阵）
	scene.instRects = scene.instRects[:0]
	scene.instData = scene.instData[:0]
	scene.pushHandVisuals(0.016, 0, 0, 1200, 780, blendAdditive)
	if len(scene.instRects) < 30 {
		t.Fatalf("expected holographic hand HUD to emit >=30 particle quads, got %d", len(scene.instRects))
	}
	foundMandala := false
	for i := 0; i < len(scene.instData); i += instanceStride {
		if scene.instData[i+4] == spriteMandala {
			foundMandala = true
			break
		}
	}
	if !foundMandala {
		t.Fatal("expected magic mandala instances to be emitted for hand aura / shockwave")
	}
}

func TestReindeerSleighAlwaysOnAndStreaks(t *testing.T) {
	ctrl := newAppController()
	defer ctrl.sound.StopAll()
	scene := newTreeScene(false, 0, 0, false, ctrl.sound)

	// 1. 极光月夜星尘驯鹿雪橇默认常驻飞翔，持续渲染与撒落尾迹
	if !scene.sleigh.active {
		t.Fatal("expected reindeer sleigh to be active by default")
	}
	scene.sleigh.progress = 0.35
	scene.instRects = scene.instRects[:0]
	scene.instData = scene.instData[:0]
	scene.updateAndPushReindeerSleigh(0.016, 0, 0, 1200, 780, 0, blendAdditive)
	if len(scene.instRects) < 35 {
		t.Fatalf("expected reindeer sleigh to emit >=35 stardust quads, got %d", len(scene.instRects))
	}
	if len(scene.sleigh.trail) == 0 {
		t.Fatal("expected reindeer sleigh to shed trailing stardust sparks")
	}

	// 2. 飞出画面后短暂间隔自动衔接下一趟（持续循环）
	scene.sleigh.progress = 1.07
	scene.updateAndPushReindeerSleigh(0.05, 0, 0, 1200, 780, 0, blendAdditive)
	if scene.sleigh.active {
		t.Fatal("expected sleigh to pause briefly off-screen after finishing a pass")
	}
	for i := 0; i < 60; i++ {
		scene.updateAndPushReindeerSleigh(0.05, 0, 0, 1200, 780, 0, blendAdditive)
	}
	if !scene.sleigh.active {
		t.Fatal("expected always-on sleigh to automatically start next pass")
	}
}

func TestStereoSoundstage(t *testing.T) {
	for _, tc := range []struct {
		name     string
		pcm      []float32
		duration float64
	}{
		{"assembly", assemblePCM(), 5},
		{"bell with bass", musicBoxPCM(392, 196), 2.85},
		{"high bell", musicBoxPCM(880, 0), 2.85},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if len(tc.pcm) != 2*int(tc.duration*audioSampleRate) {
				t.Fatalf("incorrect stereo sample count %d", len(tc.pcm))
			}
			var peak, width float64
			for i := 0; i < len(tc.pcm); i += 2 {
				l, r := float64(tc.pcm[i]), float64(tc.pcm[i+1])
				peak = max(peak, math.Abs(l), math.Abs(r))
				width += (l - r) * (l - r)
			}
			if math.IsNaN(peak) || peak < 0.05 || peak >= 0.95 || width < 0.01 {
				t.Fatalf("invalid stereo mix: peak %v, side energy %v", peak, width)
			}
			if tc.pcm[len(tc.pcm)-1] != 0 || tc.pcm[len(tc.pcm)-2] != 0 {
				t.Fatal("release should end at zero in both channels")
			}
		})
	}
}

func TestAssemblyResizeAndClimb(t *testing.T) {
	scene := newTreeScene(false, 0, 0, false, nil)
	scene.ensureSize(800, 560)
	if !scene.assemblePending || scene.assembleTime != 0 {
		t.Fatal("initial resize skipped the intro")
	}
	scene.assembleTime, scene.assemblePending = 1.2, false
	scene.ensureSize(1600, 900)
	if scene.assemblePending || scene.assembleTime != 1.2 {
		t.Fatal("resizing restarted the intro")
	}
	for i := range scene.treeParticles {
		p := &scene.treeParticles[i]
		start := max(0.0, p.targetS-p.climbSpan)
		last := start
		for step := 0; step <= 20; step++ {
			next := p.climbProgress(start, float64(step)/20)
			if next < last || next > p.targetS+1e-9 {
				t.Fatalf("particle %d overshot or reversed at step %d", i, step)
			}
			last = next
		}
		if math.Abs(last-p.targetS) > 1e-9 {
			t.Fatalf("particle %d did not reach its target", i)
		}
	}
}
