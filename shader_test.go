package main

import (
	"cmp"
	"fmt"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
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
	if _, err := shader.Compile(postShaderSrc); err != nil {
		t.Fatalf("post.kage compile failed: %v", err)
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
	if mv.hudOpen || tr.HasText("✦ 星尘梦境") || tr.HasText("隐藏面板 (H)") || tr.HasText("MERRY CHRISTMAS") {
		t.Fatal("the main window should open on the clean picture, with the panel hidden")
	}
	if tr.Key(0, ui.KeyH); !mv.hudOpen || !tr.HasText("✦ 星尘梦境") || !tr.HasText("MERRY CHRISTMAS") {
		t.Fatal("H should bring up the panel and the title")
	}

	if tr.Key(0, ui.KeyB); !mv.scene.scattered || mv.toastText != "化作银河星云" {
		t.Fatalf("B should scatter the tree into the nebula and say so, got scattered=%v toast=%q", mv.scene.scattered, mv.toastText)
	}
	if tr.Key(0, ui.KeyR); mv.scene.scattered {
		t.Fatal("R should gather the nebula back into the tree")
	}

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
	wv.scene.snowCount = 0
	wv.scene.initSnow()
	wv.scene.groundRipples = wv.scene.groundRipples[:0]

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
		{"assembly", assemblePCM(), assembleSoundDur},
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

func TestCanopySwellsBeyondACone(t *testing.T) {
	if canopyR(0) != 0 || math.Abs(canopyR(1)-baseR) > 1e-9 {
		t.Fatalf("the canopy should run from a point at the tip to baseR at the lowest branches, got %v..%v", canopyR(0), canopyR(1))
	}
	prev := 0.0
	for step := 1; step <= 100; step++ {
		h := float64(step) / 100
		r := canopyR(h)
		if r <= prev || (step < 100 && r <= baseR*h) {
			t.Fatalf("the canopy narrows or is no fuller than a straight cone at %.2f: %v after %v", h, r, prev)
		}
		prev = r
	}

	scene := newTreeScene(false, 0, 0, false, nil)
	leaves, lower := 0, 0
	for i := range scene.treeParticles {
		p := &scene.treeParticles[i]
		switch p.kind {
		case kindLeaf:
			leaves++
			if p.hNorm > 0.5 {
				lower++
			}
			if reach := math.Hypot(p.tx, p.tz); reach > canopyR(p.hNorm)*1.09 {
				t.Fatalf("leaf %d sticks %v out of a canopy that is %v wide there", i, reach, canopyR(p.hNorm))
			}
		case kindRibbon:
			if p.ty > botY {
				t.Fatalf("ribbon particle %d hangs below the lowest branches", i)
			}
		}
	}
	if lower < leaves*6/10 {
		t.Fatalf("the wide lower half of the tree holds only %d of %d leaves", lower, leaves)
	}
}

func TestCrystalNeedlesToggle(t *testing.T) {
	ctrl := newAppController()
	defer ctrl.sound.StopAll()
	mv := newMainViewState(ctrl)
	mv.hudOpen = true
	mv.scene.paused = true
	mv.scene.assembleTime = gatherDoneAt + 2
	tr := ui.NewTester(mv.view, 1200, 780)
	shards := func() int {
		tr.Frame()
		n := 0
		for i := 0; i < len(mv.scene.instData); i += instanceStride {
			if mv.scene.instData[i+4] == spriteShard {
				n++
			}
		}
		return n
	}

	// 1. 默认开启：静止的树上枝梢松针是晶体
	if !mv.scene.crystalNeedles || !ctrl.GetState().CrystalNeedles {
		t.Fatal("crystal needles should be on by default")
	}
	if shards() == 0 {
		t.Fatal("expected crystal needles on the resting tree while the switch is on")
	}

	// 2. 面板按钮关闭后，静止的树不再有晶体，并记入偏好
	if err := tr.Click("晶体松针：开"); err != nil {
		t.Fatalf("click 晶体松针：开 failed: %v", err)
	}
	if mv.scene.crystalNeedles || ctrl.GetState().CrystalNeedles || !ctrl.prefs.PlainNeedles {
		t.Fatal("expected the switch to turn crystal needles off and remember it")
	}
	if n := shards(); n != 0 {
		t.Fatalf("expected no crystals on the resting tree while the switch is off, got %d", n)
	}
	if !tr.HasText("晶体松针：关") {
		t.Fatal("expected the switch to show its off state")
	}

	// 3. 汇聚动画里炸开的晶体碎片不受开关影响
	mv.scene.assembleTime = implodeAt - 0.05
	if shards() == 0 {
		t.Fatal("the shatter should keep its crystal shards while the switch is off")
	}

	// 4. 快捷键 X 重新开启
	mv.scene.assembleTime = gatherDoneAt + 2
	tr.Key(0, ui.KeyX)
	if !mv.scene.crystalNeedles || !ctrl.GetState().CrystalNeedles || ctrl.prefs.PlainNeedles || shards() == 0 {
		t.Fatal("expected X to turn crystal needles back on")
	}

	// 5. 关闭的选择在下次打开主窗口时保持
	ctrl.SetCrystalNeedles(false)
	if again := newMainViewState(ctrl); again.scene.crystalNeedles {
		t.Fatal("a new main window should start with the remembered choice")
	}
	if widget := newTreeScene(true, 0, 0, false, nil); !widget.crystalNeedles {
		t.Fatal("scenes default to crystal needles on")
	}
}

func TestTreeShattersAndSnapsBack(t *testing.T) {
	if !(waveEndAt < shatterAt && shatterAt < implodeAt && implodeAt < starIgnition) {
		t.Fatal("the tree must form, shatter, hang and implode before the star ignites")
	}
	prev := 0.0
	for step := 0; step <= 2000; step++ {
		tm := shatterAt - 0.2 + float64(step)*0.001
		amount := shatterAmount(tm)
		if amount < 0 || amount > 1 || math.Abs(amount-prev) > 0.02 {
			t.Fatalf("shatter jumps or leaves [0,1] at %.3fs: %v -> %v", tm, prev, amount)
		}
		if tm > implodeAt && tm < starIgnition && amount > prev {
			t.Fatalf("the implosion moves outwards at %.3fs", tm)
		}
		prev = amount
	}
	if shatterAmount(shatterAt) != 0 || shatterAmount(starIgnition) != 0 || shatterAmount(implodeAt) < 0.95 {
		t.Fatal("the tree should be whole at the blast and at ignition, and fully apart as the implosion starts")
	}

	scene := newTreeScene(false, 0, 0, false, nil)
	hang := scene.gatherFrameAt(implodeAt - 0.05)
	lit := scene.gatherFrameAt(starIgnition + 0.01)
	apart, flashed := 0, 0
	for i := range scene.treeParticles {
		p := &scene.treeParticles[i]
		p.gatherTo(&hang)
		if p.landed {
			t.Fatalf("particle %d counts as seated while the tree is in pieces", i)
		}
		if math.Hypot(math.Hypot(p.x-p.tx, p.y-p.ty), p.z-p.tz) > 60 {
			apart++
		}
		p.gatherTo(&lit)
		if p.kind == kindOrnament {
			continue
		}
		if p.x != p.tx || p.y != p.ty || p.z != p.tz || !p.landed {
			t.Fatalf("particle %d is not back in place when the star ignites", i)
		}
		if p.landFlash > 0.9 {
			flashed++
		}
	}
	if n := len(scene.treeParticles); apart < n*7/10 || flashed < n*8/10 {
		t.Fatalf("of %d particles only %d flew apart and %d flashed on the snap", n, apart, flashed)
	}
}

func TestStageGoesDarkThenLightsUpFromTheStar(t *testing.T) {
	scene := newTreeScene(false, 0, 0, false, nil)
	if radius, level, ambient := scene.stageLight(); radius != 0 || level != stageFloor || ambient != stageFloor {
		t.Fatalf("the intro should open on a dark stage, got radius %v level %v ambient %v", radius, level, ambient)
	}
	prevRadius, prevAmbient := 0.0, stageFloor
	for step := 0; step <= 400; step++ {
		scene.assembleTime = starIgnition + float64(step)*0.005
		radius, _, ambient := scene.stageLight()
		if radius < prevRadius || ambient < prevAmbient-1e-9 {
			t.Fatalf("the light should only spread after ignition, at %.3fs radius %v ambient %v", scene.assembleTime, radius, ambient)
		}
		prevRadius, prevAmbient = radius, ambient
	}
	if prevRadius != 9 || prevAmbient != 1 {
		t.Fatalf("the stage should end fully lit, got radius %v ambient %v", prevRadius, prevAmbient)
	}

	scene.replay()
	if _, level, _ := scene.stageLight(); level != 1 {
		t.Fatalf("a replay should fade out of the lit scene, not cut to black: level %v", level)
	}
	scene.assembleTime = 1
	if _, level, _ := scene.stageLight(); level != stageFloor {
		t.Fatalf("a replay should be dark once it is under way: level %v", level)
	}
	scene.scattered = true
	if radius, level, ambient := scene.stageLight(); radius != 9 || level != 1 || ambient != 1 {
		t.Fatal("a scattered nebula keeps the scene lit")
	}
	widget := newTreeScene(true, 0, 0, false, nil)
	if radius, level, ambient := widget.stageLight(); radius != 9 || level != 1 || ambient != 1 {
		t.Fatal("the transparent widget has no stage to darken")
	}
}

func TestGatherCameraIsContinuousAndSettles(t *testing.T) {
	scene := newTreeScene(false, 0, 0, false, nil)
	if open := scene.gatherCamera(); open.zoom < 1.8 || open.lookY < 100 || open.tilt > -0.1 {
		t.Fatalf("the intro should open low and close to the base, got %+v", open)
	}
	prev := scene.gatherCamera()
	for step := 0; step <= int(12/0.005); step++ {
		scene.assembleTime = float64(step) * 0.005
		cam := scene.gatherCamera()
		if cam.zoom < 0.8 || cam.zoom > 2.3 || cam.lookY < -60 || cam.lookY > 200 || cam.tilt < -0.25 || cam.tilt > 0.02 || cam.spin < 0.1 || cam.spin > 2.7 {
			t.Fatalf("camera leaves its envelope at %.3fs: %+v", scene.assembleTime, cam)
		}
		if math.Abs(cam.zoom-prev.zoom) > 0.03 || math.Abs(cam.lookY-prev.lookY) > 3 || math.Abs(cam.tilt-prev.tilt) > 0.01 || math.Abs(cam.spin-prev.spin) > 0.12 {
			t.Fatalf("camera jumps at %.3fs: %+v -> %+v", scene.assembleTime, prev, cam)
		}
		if scene.assembleTime > starIgnition && (cam.lookY != 0 || cam.tilt != 0) {
			t.Fatalf("the camera must be back on the painted horizon once the scene lights up, got %+v", cam)
		}
		prev = cam
	}
	rest := gatherCam{zoom: 1, spin: 1}
	if prev != rest {
		t.Fatalf("camera does not come to rest: %+v", prev)
	}
	scene.replay()
	if scene.gatherCamera() != rest {
		t.Fatal("a replay must ease out of the resting view, not cut to the close-up")
	}
	scene.assembleTime, scene.scattered = 1.5, true
	if scene.gatherCamera() != rest {
		t.Fatal("a scattered nebula must not move the camera")
	}
	widget := newTreeScene(true, 0, 0, false, nil)
	widget.assembleTime = 1.5
	if widget.gatherCamera() != rest {
		t.Fatal("the desktop widget must not move the camera")
	}
}

func TestNebulaStaysWithinTheTreesBudget(t *testing.T) {
	scene := newTreeScene(false, 0, 0, false, nil)
	scene.assemblePending = false
	scene.assembleTime = gatherDoneAt + 2
	type load struct {
		quads, trails int
		fill          float64
	}
	var tree, burst, settled load
	hidden, ran := 0, false
	view := func(c *ui.Context) {
		ui.Box(c).Fill().Draw(func(p *ui.Painter, r ui.Rect) {
			if ran {
				return
			}
			ran = true
			measure := func() (l load) {
				l.quads = len(scene.instRects)
				for i, rc := range scene.instRects {
					x0, y0 := max(rc.X, r.X), max(rc.Y, r.Y)
					x1, y1 := min(rc.X+rc.W, r.X+r.W), min(rc.Y+rc.H, r.Y+r.H)
					if x1 <= x0 || y1 <= y0 {
						hidden++
						continue
					}
					l.fill += float64(x1-x0) * float64(y1-y0) / float64(r.W*r.H)
					if scene.instData[i*instanceStride+4] == spriteStreak {
						l.trails++
					}
				}
				return l
			}
			step := func(frames int) {
				for i := 0; i < frames; i++ {
					scene.lastFrameAt = p.Now().Add(-time.Second / 60)
					scene.draw(p, r)
				}
			}
			withoutPainting := func(fn func()) { p.Clip(ui.Rect{}, 0, fn) }
			withoutPainting(func() {
				step(60)
				tree = measure()
				scene.scatter()
				for i := 0; i < 40; i++ {
					step(1)
					if l := measure(); l.fill > burst.fill {
						burst = l
					}
				}
				step(260)
				settled = measure()
			})
		})
	}
	ui.NewTester(view, 1280, 780).Frame()

	if !scene.scattered || tree.quads < 8000 || settled.quads < 8000 {
		t.Fatalf("the scene did not run: %d quads as a tree, %d as a nebula", tree.quads, settled.quads)
	}
	if hidden != 0 {
		t.Fatalf("%d quads were sent to the GPU though nothing of them is inside the window", hidden)
	}
	if burst.fill > 32 {
		t.Fatalf("the burst into a nebula paints the window %.1f times over, which stalls the frame", burst.fill)
	}
	if burst.trails < 2000 {
		t.Fatalf("the burst should still fly on trails, only %d particles have one", burst.trails)
	}
	if settled.fill > tree.fill*1.15 || settled.quads > tree.quads {
		t.Fatalf("the drifting nebula should cost no more than the tree: %d quads painting %.1f windows against %d painting %.1f",
			settled.quads, settled.fill, tree.quads, tree.fill)
	}
}

func TestDepthSortFarToNear(t *testing.T) {
	scene := newTreeScene(false, 0, 0, false, nil)
	for i := range scene.treeParticles {
		scene.treeParticles[i].pdepth = float64((i*7919)%2003) * 0.9
		if i%3 == 0 {
			scene.renderIdx = append(scene.renderIdx, i)
		}
	}
	n, seen := len(scene.renderIdx), map[int]bool{}
	scene.sortRenderByDepth()
	if len(scene.renderIdx) != n {
		t.Fatalf("depth sort kept %d of %d particles", len(scene.renderIdx), n)
	}
	bin := 2002 * 0.9 / float64(depthBinCount-1)
	for k, idx := range scene.renderIdx {
		if seen[idx] || idx%3 != 0 {
			t.Fatalf("depth sort returned particle %d twice or unasked", idx)
		}
		seen[idx] = true
		if k > 0 && scene.treeParticles[idx].pdepth > scene.treeParticles[scene.renderIdx[k-1]].pdepth+bin+1e-9 {
			t.Fatalf("particle %d is drawn after a nearer one", idx)
		}
	}
}

func TestGatherTimeline(t *testing.T) {
	for _, s := range []float64{0, 0.02, 0.37, 0.99, 1} {
		if got := gatherWaveAt(gatherTimeAt(s)); math.Abs(got-s) > 1e-9 {
			t.Fatalf("wave(time(%v)) = %v", s, got)
		}
	}
	if assembleSoundDur < starIgnition+igniteSweepDur+1 {
		t.Fatal("assembly sound ends before the ignition cascade")
	}

	at := func(scene *treeScene, p *treeParticle, tm float64) [3]float64 {
		gf := scene.gatherFrameAt(tm)
		p.gatherTo(&gf)
		return [3]float64{p.x, p.y, p.z}
	}
	dist := func(a, b [3]float64) float64 {
		return math.Hypot(math.Hypot(a[0]-b[0], a[1]-b[1]), a[2]-b[2])
	}
	check := func(name string, scene *treeScene, start [][3]float64) {
		const eps = 1e-5
		for i := range scene.treeParticles {
			p := &scene.treeParticles[i]
			if !(p.pullT0 > 0 && p.pullT0 < p.pullT1 && p.pullT1 <= p.landT && p.landT <= waveEndAt+1e-9) {
				t.Fatalf("%s: particle %d flows in %v..%v but lands at %v", name, i, p.pullT0, p.pullT1, p.landT)
			}
			if d := dist(at(scene, p, 0), start[i]); d > 1e-6 {
				t.Fatalf("%s: particle %d starts %v away from where the gather found it", name, i, d)
			}
			edges := []float64{p.pullT0, p.pullT1, p.landT, p.landT + p.settleDur, shatterAt, implodeAt, starIgnition}
			if p.kind == kindOrnament {
				if !(p.burstT0 >= starIgnition && p.burstT0 < p.burstT1 && p.burstT1 < gatherDoneAt) {
					t.Fatalf("%s: ornament %d bursts %v..%v outside the ignition cascade", name, i, p.burstT0, p.burstT1)
				}
				edges = append(edges, p.burstT0, p.burstT1)
			}
			for _, edge := range edges {
				if d := dist(at(scene, p, edge-eps), at(scene, p, edge+eps)); d > 1 {
					t.Fatalf("%s: particle %d jumps %v at %v", name, i, d, edge)
				}
			}
			if at(scene, p, gatherDoneAt) != [3]float64{p.tx, p.ty, p.tz} || !p.landed || p.flightSpeed != 0 {
				t.Fatalf("%s: particle %d is not seated once the gather is done", name, i)
			}
		}
	}
	positions := func(scene *treeScene) [][3]float64 {
		out := make([][3]float64, len(scene.treeParticles))
		for i := range scene.treeParticles {
			p := &scene.treeParticles[i]
			out[i] = [3]float64{p.x, p.y, p.z}
		}
		return out
	}

	// 1. 开场：全屏漂浮星尘淡入，而不是直接出现在螺旋线上
	scene := newTreeScene(false, 0, 0, false, nil)
	dust, far := positions(scene), 0
	for i := range scene.treeParticles {
		p := &scene.treeParticles[i]
		if dist(dust[i], [3]float64{p.tx, p.ty, p.tz}) > 150 {
			far++
		}
		if at(scene, p, 0); p.visAlpha != 0 || p.landed {
			t.Fatalf("intro particle %d is visible or seated before the dust fades in", i)
		}
	}
	if far < len(scene.treeParticles)*8/10 {
		t.Fatalf("intro should open as scattered dust, only %d of %d particles are away from the tree", far, len(scene.treeParticles))
	}
	check("intro", scene, dust)

	// 2. 成树后重播：从树上原位散开再汇聚
	scene.assembleTime = gatherDoneAt
	scene.replay()
	if !scene.gatherFromTree || scene.assembleTime != 0 || scene.starFlashed {
		t.Fatal("replay of a finished tree should restart the timeline from the tree")
	}
	check("replay", scene, positions(scene))

	// 3. 星云态复原：从当前星云位置汇聚
	scene.scattered = true
	for i := range scene.treeParticles {
		p := &scene.treeParticles[i]
		p.x, p.y, p.z = p.sx*0.9, p.sy*0.9+12, p.sz*0.9
	}
	nebula := positions(scene)
	scene.replay()
	if scene.scattered || scene.gatherFromTree || scene.gatherFresh {
		t.Fatal("gathering a nebula should keep its particles where they drift")
	}
	check("nebula", scene, nebula)

	// 4. 桌面挂件同样走完整时间线
	widget := newTreeScene(true, 0, 0, false, nil)
	check("widget", widget, positions(widget))
}

// TREE_SNAP_DIR=out go test -run TestGatherSnapshots renders key frames of the
// gather through the real shaders on the CPU. TREE_SNAP_TIMES, TREE_SNAP_SIZE,
// TREE_SNAP_THEME (index) and TREE_SNAP_MODE (intro, replay, nebula, widget)
// choose what is drawn.
func TestGatherSnapshots(t *testing.T) {
	dir := os.Getenv("TREE_SNAP_DIR")
	if dir == "" {
		t.Skip("TREE_SNAP_DIR is not set")
	}
	times := []float64{0.5, 1.3, 2.6, 3.6, 4.36, 5.05, 5.4, 5.6, 6.0, 8.5}
	if v := os.Getenv("TREE_SNAP_TIMES"); v != "" {
		times = times[:0]
		for _, f := range strings.Split(v, ",") {
			at, err := strconv.ParseFloat(strings.TrimSpace(f), 64)
			if err != nil {
				t.Fatalf("TREE_SNAP_TIMES: %v", err)
			}
			times = append(times, at)
		}
	}
	mode := os.Getenv("TREE_SNAP_MODE")
	w, h := 960, 600
	if mode == "widget" {
		w, h = widgetBaseWidth, widgetBaseHeight
	}
	if v := os.Getenv("TREE_SNAP_SIZE"); v != "" {
		if _, err := fmt.Sscanf(v, "%dx%d", &w, &h); err != nil {
			t.Fatalf("TREE_SNAP_SIZE: %v", err)
		}
	}

	ctrl := newAppController()
	defer ctrl.sound.StopAll()
	view, scene := func(*ui.Context) {}, (*treeScene)(nil)
	if mode == "widget" {
		wv := newWidgetViewState(ctrl)
		view, scene = wv.view, wv.scene
	} else {
		mv := newMainViewState(ctrl)
		mv.hudOpen = false
		view, scene = mv.view, mv.scene
	}
	if v := os.Getenv("TREE_SNAP_THEME"); v != "" {
		idx, err := strconv.Atoi(v)
		if err != nil || idx < 0 || idx >= len(themes) {
			t.Fatalf("TREE_SNAP_THEME: %q is not a theme index", v)
		}
		scene.themeIdx = idx
		scene.createTree(false)
	}
	scene.paused = true
	tr := ui.NewTester(view, w, h)
	scene.paused, scene.assemblePending = false, false
	tr.Frame()
	step := time.Second / 60
	switch mode {
	case "replay":
		scene.assembleTime = gatherDoneAt + 2
		tr.Advance(step)
		scene.replay()
		scene.assemblePending = false
	case "nebula":
		scene.assembleTime = gatherDoneAt + 2
		scene.scattered = true
		tr.Advance(2 * time.Second)
		scene.replay()
		scene.assemblePending = false
	}

	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, at := range times {
		for scene.assembleTime < at-1.5/60 {
			tr.Advance(step)
		}
		scene.forceShaders = true
		start := time.Now()
		tr.Advance(step)
		scene.forceShaders = false
		name := filepath.Join(dir, fmt.Sprintf("%s_%05.2f.png", cmp.Or(mode, "intro"), scene.assembleTime))
		f, err := os.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if err := png.Encode(f, tr.Image()); err != nil {
			t.Fatal(err)
		}
		f.Close()
		t.Logf("%s: %d quads, %v", name, len(scene.instRects), time.Since(start).Round(time.Millisecond))
	}
}
