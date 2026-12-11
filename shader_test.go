package main

import (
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
