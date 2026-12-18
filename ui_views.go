package main

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

var (
	colPanelBg     = ui.RGBA(8, 12, 26, 0.80)
	colPanelBgDark = ui.RGBA(8, 12, 26, 0.90)
	colPanelBorder = ui.RGBA(255, 245, 225, 0.16)
	colGoldBorder  = ui.RGBA(253, 224, 148, 0.62)
	colCyanBorder  = ui.RGBA(125, 211, 252, 0.58)
	colGoldText    = ui.Hex("#fde68a")
	colCreamText   = ui.RGBA(246, 242, 234, 0.92)
	colMutedText   = ui.RGBA(212, 222, 236, 0.64)
	colBtnBg       = ui.RGBA(255, 255, 255, 0.06)
	colBtnHover    = ui.RGBA(255, 255, 255, 0.15)
	colBtnActive1  = ui.RGBA(255, 196, 109, 0.24)
	colBtnActive2  = ui.RGBA(255, 175, 68, 0.09)
)

var widgetScalePresets = []float64{0.85, 1.0, 1.25}

// mainViewState 管理主窗口 UI 与 3D 圣诞树状态（单线程在 UI 视图内访问）。
type mainViewState struct {
	ctrl       *AppController
	win        *mygo.Window
	scene      *treeScene
	hudOpen    bool
	snapBusy   bool
	snapHide   bool
	toastText  string
	toastUntil time.Time
	toastCyan  bool
}

func newMainViewState(ctrl *AppController) *mainViewState {
	st := ctrl.GetState()
	mv := &mainViewState{
		ctrl:    ctrl,
		hudOpen: true,
	}
	mv.scene = newTreeScene(false, st.ThemeIdx, st.TreeZoom, false, ctrl.sound)
	mv.scene.crystalNeedles = st.CrystalNeedles
	mv.scene.photoLib = ctrl.photos
	mv.scene.onPhotoFocus = func() {
		if mv.win != nil {
			mv.win.Invalidate()
		}
	}
	mv.scene.camGesture = ctrl.camGesture
	mv.scene.onToast = mv.showToast
	mv.scene.onZoomChange = func(z float64) {
		go ctrl.SetTreeZoom(z)
	}
	mv.scene.onThemeChange = func(idx int) {
		go ctrl.SetThemeIdx(idx)
	}
	mv.scene.onFpsChange = func() {
		if mv.win != nil {
			mv.win.Invalidate()
		}
	}
	return mv
}

func (m *mainViewState) showToast(text string, cyan bool) {
	m.toastText = text
	m.toastCyan = cyan
	m.toastUntil = time.Now().Add(1800 * time.Millisecond)
	if m.win != nil {
		m.win.Invalidate()
		w := m.win
		time.AfterFunc(1850*time.Millisecond, func() {
			w.Invalidate()
		})
	}
}

func (m *mainViewState) registerShortcuts(c *ui.Context) {
	c.OnWindowShortcut(0, ui.KeySpace, func() {
		m.scene.paused = !m.scene.paused
		if m.scene.paused {
			m.showToast("动画已暂停", false)
		} else {
			m.showToast("动画已继续", false)
		}
	})
	c.OnWindowShortcut(0, ui.KeyH, func() {
		m.hudOpen = !m.hudOpen
	})
	c.OnWindowShortcut(0, ui.KeyF, func() {
		go m.ctrl.ToggleMainFullscreen()
	})
	c.OnWindowShortcut(0, ui.KeyEscape, func() {
		if m.scene.focusPhoto != nil {
			m.scene.setFocusPhoto(nil)
			return
		}
		go m.ctrl.ExitMainFullscreen()
	})
	c.OnWindowShortcut(0, ui.KeyC, func() {
		m.scene.cycleTheme(true)
	})
	c.OnWindowShortcut(0, ui.KeyR, func() {
		m.scene.replay()
		m.showToast("重播螺旋星尘汇聚", false)
	})
	c.OnWindowShortcut(0, ui.KeyS, func() {
		on := m.ctrl.sound.ToggleSfx()
		if on {
			m.showToast("粒子汇聚音效：已开启", false)
		} else {
			m.showToast("粒子汇聚音效：已静音", false)
		}
	})
	c.OnWindowShortcut(0, ui.KeyM, func() {
		on := m.ctrl.sound.ToggleMusic()
		if on {
			m.showToast("圣诞八音盒："+m.ctrl.sound.TrackLabel(), false)
		} else {
			m.showToast("圣诞八音盒：已关闭", false)
		}
	})
	c.OnWindowShortcut(0, ui.KeyN, func() {
		label := m.ctrl.NextMusicTrack()
		m.showToast("♪ 切换曲目："+label, false)
	})
	c.OnWindowShortcut(0, ui.Key0, func() {
		m.scene.resetView(false)
	})
	c.OnWindowShortcut(0, ui.KeyG, func() {
		m.toggleCameraGesture()
	})
	c.OnWindowShortcut(0, ui.KeyX, func() {
		m.toggleCrystalNeedles()
	})
	c.OnWindowShortcut(0, ui.KeyP, func() {
		m.takeSnapshot()
	})
	c.OnWindowShortcut(0, ui.KeyLeft, func() {
		m.scene.stepFocusPhoto(-1)
	})
	c.OnWindowShortcut(0, ui.KeyRight, func() {
		m.scene.stepFocusPhoto(1)
	})
	c.OnWindowShortcut(0, ui.KeyDelete, func() {
		m.removeFocusedPhoto()
	})
}

func (m *mainViewState) toggleCrystalNeedles() {
	on := !m.scene.crystalNeedles
	m.scene.crystalNeedles = on
	m.scene.markInteraction()
	m.ctrl.SetCrystalNeedles(on)
	if on {
		m.showToast("晶体松针：已开启", false)
	} else {
		m.showToast("晶体松针：已关闭", false)
	}
}

func (m *mainViewState) toggleCameraGesture() {
	if m.ctrl.camGesture.Enabled() {
		m.ctrl.camGesture.Stop()
		m.showToast("✋ 摄像头隔空手势：已关闭", false)
		return
	}
	go m.ctrl.camGesture.Start()
}

func (m *mainViewState) choosePhotos() {
	if m.ctrl.photos.count() >= maxTreePhotos {
		m.showToast(fmt.Sprintf("树上已经挂满 %d 张照片，先取下几张再添加", maxTreePhotos), false)
		return
	}
	win := m.win
	if win == nil {
		return
	}
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Parent:      win,
			Title:       "选择要挂上圣诞树的照片",
			ButtonLabel: "挂上圣诞树",
			Multiple:    true,
			Filters:     []mygo.FileFilter{{Name: "照片", Extensions: []string{"jpg", "jpeg", "png", "webp", "bmp", "gif"}}},
		})
		if err != nil || len(paths) == 0 {
			return
		}
		win.Update(func() {
			hangPhotos(m.ctrl, win, paths, m.showToast)
		})
	}()
}

func (m *mainViewState) removeFocusedPhoto() {
	ph := m.scene.focusPhoto
	if ph == nil {
		return
	}
	m.scene.stepFocusPhoto(1)
	if m.scene.focusPhoto == ph {
		m.scene.setFocusPhoto(nil)
	}
	if m.ctrl.photos.remove(ph) {
		m.showToast("已从树上取下这张照片", false)
	}
}

func (m *mainViewState) takeSnapshot() {
	win := m.win
	if m.snapBusy || win == nil {
		return
	}
	m.snapBusy, m.snapHide = true, true
	m.scene.markInteraction()
	win.Invalidate()
	time.AfterFunc(220*time.Millisecond, func() {
		path := ""
		shot, err := captureWindowPNG(win)
		if err == nil {
			path, err = saveSnapshot(snapshotDir(), shot, time.Now())
		}
		win.Update(func() {
			m.snapBusy, m.snapHide = false, false
			if err != nil {
				m.showToast("拍照没有成功："+err.Error(), false)
				return
			}
			m.scene.shutterFlash = 1
			dir := filepath.Dir(path)
			m.showToast("已保存到 "+filepath.Join(filepath.Base(filepath.Dir(dir)), filepath.Base(dir), filepath.Base(path)), true)
		})
	})
}

func (m *mainViewState) openSnapshotFolder() {
	if m.win == nil {
		return
	}
	go func() {
		dir := snapshotDir()
		if err := os.MkdirAll(dir, 0o755); err == nil {
			_ = mygo.Shell.OpenPath(dir)
		}
	}()
}

func (m *mainViewState) view(c *ui.Context) {
	theme := *c.Theme()
	theme.Accent = ui.Hex("#62ded1")
	theme.InactiveAccent = theme.Accent
	theme.Border = ui.RGBA(173, 219, 239, 0.15)
	c.SetTheme(&theme)
	c.Root().Background(ui.Hex("#030612"))
	m.registerShortcuts(c)

	root := ui.Box(c).Fill()
	hangPhotos(m.ctrl, m.win, root.DroppedFiles(), m.showToast)
	root.Children(func() {
		// 底层全屏 3D 圣诞树画布（作为独立底层兄弟节点，绝不拦截上层按钮与滑块点击）
		canvasBox := ui.Box(c.Key("main-canvas")).Absolute().Fill().
			HandleInput(m.scene.handlePointer).
			Draw(func(p *ui.Painter, r ui.Rect) {
				m.scene.draw(p, r)
			})
		if !canvasBox.Hovered() {
			m.scene.setHoverPhoto(nil)
		}
		switch {
		case m.scene.dragging:
			canvasBox.Cursor(ui.CursorGrabbing)
		case m.scene.hoverPhoto != nil || m.scene.focusPhoto != nil:
			canvasBox.Cursor(ui.CursorPointer)
		default:
			canvasBox.Cursor(ui.CursorGrab)
		}

		// H hides the entire overlay. Hover the upper right corner to bring back the control.
		ui.Row(c).Absolute().Top(18).Right(20).Gap(8).Children(func() {
			if m.snapHide {
				return
			}
			if m.hudOpen {
				if pillButton(c, "btn-pin", "✦ 常驻桌面", false, "常驻桌面 (Alt+Shift+P) · 穿透 (Alt+Shift+T)") {
					go m.ctrl.PinToDesktop()
				}
				if pillButton(c, "btn-hud", "隐藏面板 (H)", false, "进入纯净画面，按 H 恢复") {
					m.hudOpen = false
				}
			} else {
				show := ui.ButtonBase(c.Key("btn-show")).Padding(7, 14).Radius(999).Cursor(ui.CursorPointer)
				if show.Hovered() || show.FocusVisible() {
					show.Background(colPanelBg).Border(1, colPanelBorder)
				} else {
					show.Opacity(0)
				}
				show.Children(func() {
					ui.Text(c, "显示面板 (H)").FontSize(12).TextColor(colCreamText)
				})
				if show.Clicked() {
					m.hudOpen = true
				}
			}
		})

		// 3. 左侧控制面板 HUD（按 H 可收起）
		if m.hudOpen && !m.snapHide && m.scene.focusPhoto == nil {
			ui.Column(c).Absolute().Top(18).Left(20).Width(248).
				Padding(18, 16).Radius(18).Gap(9).
				Gradient(ui.RGBA(11, 28, 51, 0.93), ui.RGBA(5, 10, 26, 0.90), 160).
				Border(1, colPanelBorder).
				Shadow(0, 14, 34, 0, ui.RGBA(0, 0, 0, 0.45)).
				Children(func() {
					// 标题 + FPS
					ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
						ui.Text(c, "✦ 星尘梦境").FontSize(17).LetterSpacing(2).FontWeight(600).TextColor(colGoldText)
						ui.Box(c).Padding(2, 8).Radius(999).
							Background(ui.RGBA(253, 230, 138, 0.10)).
							Border(1, ui.RGBA(253, 230, 138, 0.28)).
							Children(func() {
								ui.Text(c, m.scene.fpsLabel).FontSize(10).TextColor(colGoldText)
							})
					})

					// 星尘动画
					ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
						ui.Text(c, "星尘动画").FontSize(11).TextColor(colMutedText)
						crystalLabel := "晶体松针：关"
						if m.scene.crystalNeedles {
							crystalLabel = "晶体松针：开"
						}
						if chipButton(c, "btn-crystal", crystalLabel, m.scene.crystalNeedles, "树静止时枝梢的松针是否显示为晶体 (X)；汇聚动画里的晶体碎片不受影响") {
							m.toggleCrystalNeedles()
						}
					})
					ui.Row(c).FillWidth().Gap(7).Children(func() {
						if hudButton(c, "btn-gather", "螺旋盘旋复原", !m.scene.scattered, "重播螺旋盘旋汇聚动画与音效 (R)") {
							m.scene.replay()
							m.showToast("重播螺旋星尘汇聚", false)
						}
						if hudButton(c, "btn-scatter", "化作银河星云", m.scene.scattered, "将圣诞树粒子散开为银河星云") {
							m.scene.markInteraction()
							m.scene.scattered = true
							m.scene.spawnShockWave(m.scene.width*0.5, m.scene.height*0.48, 30, max(m.scene.width, m.scene.height)*0.5, 650, 0.78, 0.85, m.scene.curVis.star[1])
							m.ctrl.sound.PlayScatter(false)
						}
					})

					// 梦境氛围色块
					ui.Row(c).FillWidth().Justify(ui.SpaceBetween).Children(func() {
						ui.Text(c, "梦境氛围").FontSize(11).TextColor(colMutedText)
						ui.Text(c, m.scene.theme().label+"  ·  C").FontSize(11).TextColor(colCreamText)
					})
					ui.Row(c).FillWidth().Gap(7).Children(func() {
						for idx, th := range themes {
							active := idx == m.scene.themeIdx
							sw := ui.ButtonBase(c.Key("sw-" + th.key)).
								Grow(1).Height(24).Radius(8).
								LinearGradient(ui.LinearGradient{
									Angle: 135,
									Stops: []ui.GradientStop{
										{Color: th.swatchColors[0], At: 0},
										{Color: th.swatchColors[1], At: 0.55},
										{Color: th.swatchColors[2], At: 1},
									},
								}).
								Cursor(ui.CursorPointer).
								Tooltip(th.label + " (C 轮换)")
							if active {
								sw.Border(2, ui.RGB(255, 255, 255))
							} else {
								sw.Border(1, ui.RGBA(255, 255, 255, 0.25))
							}
							if sw.Clicked() {
								m.scene.setTheme(idx, false)
							}
						}
					})

					// 旋转韵律
					ui.Row(c).FillWidth().Justify(ui.SpaceBetween).Children(func() {
						ui.Text(c, "旋转韵律").FontSize(11).TextColor(colMutedText)
						ui.Text(c, fmt.Sprintf("%.1fx", m.scene.rotSpeed)).FontSize(11).TextColor(colCreamText)
					})
					if ui.Slider(c.Key("sl-speed"), &m.scene.rotSpeed, 0, 2.2).FillWidth().Changed() {
						m.scene.markInteraction()
					}

					// 漫天雪舞
					ui.Row(c).FillWidth().Justify(ui.SpaceBetween).Children(func() {
						ui.Text(c, "漫天雪舞").FontSize(11).TextColor(colMutedText)
						ui.Text(c, fmt.Sprintf("%d", int(math.Round(m.scene.snowCount)))).FontSize(11).TextColor(colCreamText)
					})
					if ui.Slider(c.Key("sl-snow"), &m.scene.snowCount, 0, 340).FillWidth().Changed() {
						m.scene.markInteraction()
						m.scene.initSnow()
					}

					ui.Divider(c).Opacity(0.45)
					ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
						ui.Text(c, fmt.Sprintf("照片挂饰  ·  %d 张", m.ctrl.photos.count())).FontSize(11).TextColor(colMutedText)
						if chipButton(c, "btn-snap-dir", "拍照文件夹", false, "打开“拍照留念”保存图片的文件夹") {
							m.openSnapshotFolder()
						}
					})
					ui.Row(c).FillWidth().Gap(7).Children(func() {
						if hudButton(c, "btn-photo-add", "＋ 添加照片", false, fmt.Sprintf("选照片挂到圣诞树上，也可以把图片直接拖进窗口；点树上的照片可以放大（最多 %d 张）", maxTreePhotos)) {
							m.choosePhotos()
						}
						if hudButton(c, "btn-snap", "拍照留念 (P)", m.snapBusy, "把当前画面存成一张图片，不带控制面板 (P)") {
							m.takeSnapshot()
						}
					})
					ui.Row(c).FillWidth().Gap(7).Children(func() {
						camOn, camReady, camStatus, _ := m.ctrl.camGesture.Snapshot()
						camLabel := "隔空手势：关"
						if camOn {
							if camReady {
								camLabel = "隔空手势：开"
							} else {
								camLabel = "手势启动中..."
							}
						}
						camTip := "开关摄像头隔空手势 (G)：张掌星云 / 握拳成树 / 单指竖琴 / 捏合缩放 / 比耶换色 / 合十许愿"
						if camOn && camStatus != "" {
							camTip = "当前状态：" + camStatus + " (按 G 关闭)"
						}
						if hudButton(c, "btn-gesture", camLabel, camOn, camTip) {
							m.toggleCameraGesture()
						}
						sfxOn := m.ctrl.sound.SfxEnabled()
						sfxLabel := "✦ 汇聚音效：关"
						if sfxOn {
							sfxLabel = "✦ 汇聚音效：开"
						}
						if hudButton(c, "btn-sfx", sfxLabel, sfxOn, "开关粒子汇聚成圣诞树时的星尘音效 (S)") {
							on := m.ctrl.sound.ToggleSfx()
							if on {
								m.showToast("粒子汇聚音效：已开启", false)
							} else {
								m.showToast("粒子汇聚音效：已静音", false)
							}
						}
					})
					ui.Row(c).FillWidth().Gap(7).Children(func() {
						musicOn := m.ctrl.sound.MusicEnabled()
						musicLabel := "♪ 八音盒：关"
						if musicOn {
							musicLabel = "♪ 八音盒：开"
						}
						if hudButton(c, "btn-music", musicLabel, musicOn, "开关圣诞八音盒旋律 (M)") {
							on := m.ctrl.sound.ToggleMusic()
							if on {
								m.showToast("圣诞八音盒："+m.ctrl.sound.TrackLabel(), false)
							} else {
								m.showToast("圣诞八音盒：已关闭", false)
							}
						}

						trackLabel := "♫ " + m.ctrl.sound.TrackLabel()
						if hudButton(c, "btn-track", trackLabel, musicOn, "切换八音盒曲目：平安夜 / 铃儿响叮当 (N)") {
							label := m.ctrl.NextMusicTrack()
							m.showToast("♪ 切换曲目："+label, false)
						}
					})

					// 暂停 / 全屏
					ui.Row(c).FillWidth().Gap(7).Children(func() {
						pLabel := "暂停 (Space)"
						if m.scene.paused {
							pLabel = "继续 (Space)"
						}
						if hudButton(c, "btn-pause", pLabel, m.scene.paused, "暂停或继续动画 (Space)") {
							m.scene.paused = !m.scene.paused
						}
						fullOn := m.ctrl.IsMainFullscreen()
						fullLabel := "全屏 (F)"
						if fullOn {
							fullLabel = "退出全屏 (F)"
						}
						if hudButton(c, "btn-full", fullLabel, fullOn, "切换全屏沉浸模式 (F / Esc 退出)") {
							go m.ctrl.ToggleMainFullscreen()
						}
					})

					ui.Text(c, "拖动旋转  ·  滚轮缩放  ·  右键绘制星轨").FontSize(11).TextColor(colMutedText)
				})
		}
		if m.hudOpen {
			ui.Column(c).Absolute().Bottom(18).Left(0).Right(0).AlignItems(ui.Center).PassThrough().Children(func() {
				ui.Text(c, "MERRY CHRISTMAS").FontSize(18).FontWeight(300).LetterSpacing(7).TextColor(ui.RGBA(255, 232, 178, 0.90))
			})
		}

		if idx, total := m.scene.focusIndex(); idx >= 0 && !m.snapHide {
			ui.Row(c).Absolute().Bottom(54).Left(0).Right(0).Justify(ui.Center).PassThrough().Children(func() {
				ui.Row(c).AlignItems(ui.Center).Gap(8).Children(func() {
					if total > 1 && pillButton(c, "btn-photo-prev", "‹ 上一张", false, "上一张 (←)") {
						m.scene.stepFocusPhoto(-1)
					}
					ui.Text(c, fmt.Sprintf("%d / %d", idx+1, total)).FontSize(12).TextColor(colCreamText)
					if total > 1 && pillButton(c, "btn-photo-next", "下一张 ›", false, "下一张 (→)") {
						m.scene.stepFocusPhoto(1)
					}
					if pillButton(c, "btn-photo-remove", "取下这张", false, "把这张照片从树上取下 (Delete)，不会动你电脑里的原始照片") {
						m.removeFocusedPhoto()
					}
					if pillButton(c, "btn-photo-close", "关闭 (Esc)", false, "回到圣诞树 (Esc)") {
						m.scene.setFocusPhoto(nil)
					}
				})
			})
		}

		// 5. 轻量状态提示 Toast（PassThrough 不阻挡鼠标交互）
		if !m.snapHide && m.toastText != "" && time.Now().Before(m.toastUntil) {
			ui.Row(c).Absolute().Top(64).Left(0).Right(0).Justify(ui.Center).PassThrough().Children(func() {
				toastPill(c, m.toastText, m.toastCyan)
			})
		}

		// 6. 右下角全息星尘手状态标签（仅开启摄像头手势时浮现，不挡交互）
		if camOn, _, camStatus, _ := m.ctrl.camGesture.Snapshot(); camOn && !m.snapHide {
			label := camStatus
			if label == "" {
				label = "隔空手势运行中"
			}
			ui.Row(c).Absolute().Bottom(168).Right(22).Width(184).Justify(ui.Center).PassThrough().Children(func() {
				ui.Row(c).AlignItems(ui.Center).Gap(6).Padding(4, 10).Radius(999).
					Background(colPanelBg).
					Border(1, colCyanBorder).
					Children(func() {
						ui.Box(c).Size(6, 6).Radius(999).Background(ui.Hex("#7dd3fc"))
						ui.Text(c, label).FontSize(10.5).TextColor(colCreamText)
					})
			})
		}
	})
}

// widgetViewState 管理透明桌面挂件窗口状态与悬浮工具栏。
type widgetViewState struct {
	ctrl       *AppController
	win        *mygo.Window
	scene      *treeScene
	toastText  string
	toastUntil time.Time
	toastCyan  bool
	pulseUntil time.Time
	pulseCyan  bool
}

func newWidgetViewState(ctrl *AppController) *widgetViewState {
	st := ctrl.GetState()
	wv := &widgetViewState{
		ctrl: ctrl,
	}
	wv.scene = newTreeScene(true, st.ThemeIdx, st.TreeZoom, st.LightBgBoost, ctrl.sound)
	wv.scene.clickThrough = st.ClickThrough
	wv.scene.photoLib = ctrl.photos
	wv.scene.onPhotoFocus = func() {
		if wv.win != nil {
			wv.win.Invalidate()
		}
	}
	wv.scene.onToast = wv.showToast
	wv.scene.onZoomChange = func(z float64) {
		go ctrl.SetTreeZoom(z)
	}
	wv.scene.onThemeChange = func(idx int) {
		go ctrl.SetThemeIdx(idx)
	}
	return wv
}

func (w *widgetViewState) showToast(text string, cyan bool) {
	w.toastText = text
	w.toastCyan = cyan
	w.toastUntil = time.Now().Add(1800 * time.Millisecond)
	if w.win != nil {
		w.win.Invalidate()
		win := w.win
		time.AfterFunc(1850*time.Millisecond, func() {
			win.Invalidate()
		})
	}
}

func (w *widgetViewState) triggerPulse(cyan bool) {
	w.pulseCyan = cyan
	w.pulseUntil = time.Now().Add(560 * time.Millisecond)
	if w.win != nil {
		w.win.Invalidate()
		win := w.win
		time.AfterFunc(600*time.Millisecond, func() {
			win.Invalidate()
		})
	}
}

func (w *widgetViewState) registerShortcuts(c *ui.Context) {
	c.OnWindowShortcut(0, ui.KeyEscape, func() {
		w.scene.setFocusPhoto(nil)
	})
	c.OnWindowShortcut(0, ui.KeyC, func() {
		w.scene.cycleTheme(true)
	})
	c.OnWindowShortcut(0, ui.KeyR, func() {
		w.scene.replay()
		w.showToast("重播螺旋星尘汇聚", false)
	})
	c.OnWindowShortcut(0, ui.KeyS, func() {
		on := w.ctrl.sound.ToggleSfx()
		if on {
			w.showToast("汇聚音效：已开启", false)
		} else {
			w.showToast("汇聚音效：已静音", false)
		}
	})
	c.OnWindowShortcut(0, ui.KeyM, func() {
		on := w.ctrl.sound.ToggleMusic()
		if on {
			w.showToast("圣诞八音盒："+w.ctrl.sound.TrackLabel()+" · 节拍联动", false)
		} else {
			w.showToast("圣诞八音盒：已关闭", false)
		}
	})
	c.OnWindowShortcut(0, ui.KeyN, func() {
		label := w.ctrl.NextMusicTrack()
		w.showToast("♪ 切换曲目："+label, false)
	})
	c.OnWindowShortcut(0, ui.Key0, func() {
		w.scene.resetView(false)
	})
}

func (w *widgetViewState) view(c *ui.Context) {
	// 关键：清除根容器默认主题底色，使 Transparent 挂件窗口呈现真正的全透明无黑边效果
	c.Root().Background(ui.Transparent)
	w.registerShortcuts(c)

	st := w.ctrl.GetState()
	w.scene.clickThrough = st.ClickThrough
	w.scene.setLightBgBoost(st.LightBgBoost)

	root := ui.Box(c).Fill().Radius(20).Background(ui.Transparent)

	// 状态变化时的轻量边缘流光反馈
	if time.Now().Before(w.pulseUntil) {
		bc := colGoldBorder
		if w.pulseCyan {
			bc = colCyanBorder
		}
		root.Border(1.5, bc)
	}

	hovered := root.Hovered()
	w.scene.widgetHovered = hovered
	hangPhotos(w.ctrl, w.win, root.DroppedFiles(), w.showToast)

	root.Children(func() {
		// 底层全透明 3D 圣诞树画布（独立兄弟层，绝不拦截顶部悬浮工具栏与取消穿透按钮）
		canvasBox := ui.Box(c.Key("widget-canvas")).Absolute().Fill().
			HandleInput(w.scene.handlePointer).
			Draw(func(p *ui.Painter, r ui.Rect) {
				w.scene.draw(p, r)
			})
		if !canvasBox.Hovered() {
			w.scene.setHoverPhoto(nil)
		}
		switch {
		case w.scene.dragging:
			canvasBox.Cursor(ui.CursorGrabbing)
		case w.scene.hoverPhoto != nil || w.scene.focusPhoto != nil:
			canvasBox.Cursor(ui.CursorPointer)
		default:
			canvasBox.Cursor(ui.CursorGrab)
		}

		if st.ClickThrough {
			// 鼠标穿透模式下仅右上角极简小圆点响应点击（22x22，与 SetInputRegion 精确对齐，默认低存在感半透明，悬停再高亮）
			btn := ui.ButtonBase(c.Key("btn-unghost")).
				Absolute().Top(unghostBtnMargin).Right(unghostBtnMargin).
				Width(unghostBtnSize).Height(unghostBtnSize).
				Radius(999).Center().
				Cursor(ui.CursorPointer).
				Tooltip("取消鼠标穿透，恢复完整交互 (Alt+Shift+T)")

			txtCol := ui.RGBA(253, 230, 138, 0.72)
			if st.LightBgBoost {
				btn.Background(ui.RGBA(255, 255, 255, 0.52)).Border(1, ui.RGBA(180, 118, 38, 0.42))
				txtCol = ui.RGBA(168, 98, 22, 0.85)
			} else {
				btn.Background(ui.RGBA(8, 12, 26, 0.30)).Border(1, ui.RGBA(253, 224, 148, 0.32))
			}
			if btn.Hovered() {
				btn.Background(colPanelBgDark).Border(1, colGoldBorder)
				txtCol = colGoldText
			}
			btn.Children(func() {
				ui.Text(c, "解").FontSize(9.5).TextColor(txtCol)
			})
			if btn.Clicked() {
				w.showToast("已恢复挂件交互", false)
				w.triggerPulse(false)
				go w.ctrl.SetClickThrough(false)
			}
		} else if hovered {
			// 悬停挂件时浮现的紧凑控制条，外层 PassThrough 确保不挡住两侧区域
			ui.Row(c).Absolute().Top(10).Left(0).Right(0).Justify(ui.Center).PassThrough().Children(func() {
				ui.Row(c).AlignItems(ui.Center).Gap(1).Padding(4, 6).Radius(999).
					Background(colPanelBgDark).
					Border(1, ui.RGBA(255, 245, 225, 0.24)).
					Shadow(0, 8, 20, 0, ui.RGBA(0, 0, 0, 0.45)).
					Children(func() {
						ui.Box(c.Key("drag-handle")).Padding(3, 5).DragWindow().
							Cursor(ui.CursorMove).
							Tooltip("按住拖动挂件位置（自动记忆跨屏坐标与缩放）").
							Children(func() {
								ui.Text(c, "⠿").FontSize(12).TextColor(colGoldText)
							})

						ui.Box(c).Width(1).Height(12).Background(ui.RGBA(255, 255, 255, 0.2))

						if widgetToolBtn(c, "wt-theme", "换色", false, "循环切换配色氛围 (C)") {
							w.scene.cycleTheme(true)
						}
						if widgetToolBtn(c, "wt-replay", "重播", false, "重播螺旋星尘汇聚动画与音效 (R)") {
							w.scene.replay()
							w.showToast("重播螺旋星尘汇聚", false)
						}
						musicOn := w.ctrl.sound.MusicEnabled()
						if widgetToolBtn(c, "wt-music", "♪", musicOn, "开关圣诞八音盒与光效联动 (M)") {
							on := w.ctrl.sound.ToggleMusic()
							if on {
								w.showToast("圣诞八音盒：已开启 · 节拍联动", false)
							} else {
								w.showToast("圣诞八音盒：已关闭", false)
							}
						}
						if widgetToolBtn(c, "wt-lightbg", "亮底", st.LightBgBoost, "开关浅色背景增强（在白色网页/文档上更清晰）") {
							next := !st.LightBgBoost
							w.scene.setLightBgBoost(next)
							w.ctrl.SetLightBgBoostFromUI(next)
							if next {
								w.showToast("浅色背景增强：已开启（宝石高对比）", false)
							} else {
								w.showToast("浅色背景增强：已关闭", false)
							}
							w.triggerPulse(false)
						}
						scaleLabel := fmt.Sprintf("%d%%", int(math.Round(st.WidgetScale*100)))
						if widgetToolBtn(c, "wt-scale", scaleLabel, false, "切换挂件尺寸比例（85% / 100% / 125%，并自动记忆）") {
							nextIdx := 0
							for i, preset := range widgetScalePresets {
								if preset > st.WidgetScale+0.03 {
									nextIdx = i
									break
								}
							}
							nextScale := widgetScalePresets[nextIdx]
							w.showToast(fmt.Sprintf("挂件尺寸：%d%%", int(math.Round(nextScale*100))), false)
							w.triggerPulse(false)
							go w.ctrl.SetWidgetScale(nextScale)
						}
						if widgetToolBtn(c, "wt-ghost", "穿透", false, "开启鼠标穿透并自动进入低功耗节能 (Alt+Shift+T)") {
							w.showToast("穿透已开启 · 节能中 (Alt+Shift+T 取消)", true)
							w.triggerPulse(true)
							go w.ctrl.SetClickThrough(true)
						}
						if widgetToolBtn(c, "wt-main", "主窗", false, "展开完整主窗口 (Alt+Shift+P)") {
							go w.ctrl.ShowMain()
						}
					})
			})
		}

		// 底部轻量状态胶囊 Toast（PassThrough 不阻挡交互）
		if w.toastText != "" && time.Now().Before(w.toastUntil) {
			ui.Row(c).Absolute().Bottom(14).Left(0).Right(0).Justify(ui.Center).PassThrough().Children(func() {
				toastPill(c, w.toastText, w.toastCyan)
			})
		}
	})
}

func pillButton(c *ui.Context, key, label string, active bool, tip string) bool {
	btn := ui.ButtonBase(c.Key(key)).
		Padding(7, 14).Radius(999).
		Cursor(ui.CursorPointer).
		Tooltip(tip)
	if active {
		btn.Gradient(colBtnActive1, colBtnActive2, 135).Border(1, colGoldBorder)
	} else {
		btn.Background(colPanelBg).Border(1, colPanelBorder)
	}
	if btn.Hovered() {
		btn.Border(1, colGoldBorder)
		if !active {
			btn.Background(colPanelBgDark)
		}
	}
	txtCol := colCreamText
	if active {
		txtCol = ui.Hex("#fff8e7")
	}
	btn.Children(func() {
		ui.Text(c, label).FontSize(12).TextColor(txtCol)
	})
	return btn.Clicked()
}

func chipButton(c *ui.Context, key, label string, active bool, tip string) bool {
	btn := ui.ButtonBase(c.Key(key)).
		Padding(2, 9).Radius(999).
		Cursor(ui.CursorPointer).
		Tooltip(tip)
	if active {
		btn.Gradient(colBtnActive1, colBtnActive2, 135).Border(1, colGoldBorder)
	} else {
		btn.Background(colBtnBg).Border(1, ui.RGBA(255, 255, 255, 0.12))
	}
	if btn.Hovered() {
		btn.Border(1, ui.RGBA(255, 240, 200, 0.45))
		if !active {
			btn.Background(colBtnHover)
		}
	}
	btn.Children(func() {
		ui.Text(c, label).FontSize(10.5).TextColor(colCreamText)
	})
	return btn.Clicked()
}

func hudButton(c *ui.Context, key, label string, active bool, tip string) bool {
	btn := ui.ButtonBase(c.Key(key)).
		Grow(1).Padding(7, 8).Radius(10).Center().
		Cursor(ui.CursorPointer).
		Tooltip(tip)
	if active {
		btn.Gradient(colBtnActive1, colBtnActive2, 135).Border(1, colGoldBorder)
	} else {
		btn.Background(colBtnBg).Border(1, ui.RGBA(255, 255, 255, 0.12))
	}
	if btn.Hovered() {
		btn.Border(1, ui.RGBA(255, 240, 200, 0.45))
		if !active {
			btn.Background(colBtnHover)
		}
	}
	btn.Children(func() {
		ui.Text(c, label).FontSize(11.5).TextColor(colCreamText)
	})
	return btn.Clicked()
}

func widgetToolBtn(c *ui.Context, key, label string, active bool, tip string) bool {
	btn := ui.ButtonBase(c.Key(key)).
		Padding(3, 6).Radius(999).
		Cursor(ui.CursorPointer).
		Tooltip(tip)
	if active {
		btn.Background(ui.RGBA(253, 224, 148, 0.24)).Border(1, colGoldBorder)
	}
	if btn.Hovered() {
		btn.Background(ui.RGBA(255, 255, 255, 0.20))
	}
	txtCol := colCreamText
	if active {
		txtCol = colGoldText
	}
	btn.Children(func() {
		ui.Text(c, label).FontSize(10.5).TextColor(txtCol)
	})
	return btn.Clicked()
}

func toastPill(c *ui.Context, text string, cyan bool) {
	border := colGoldBorder
	dot := colGoldText
	if cyan {
		border = colCyanBorder
		dot = ui.Hex("#7dd3fc")
	}
	ui.Row(c).AlignItems(ui.Center).Gap(6).Padding(5, 13).Radius(999).
		Background(colPanelBgDark).
		Border(1, border).
		Shadow(0, 8, 22, 0, ui.RGBA(0, 0, 0, 0.45)).
		Children(func() {
			ui.Box(c).Size(6, 6).Radius(999).Background(dot)
			ui.Text(c, text).FontSize(11.5).TextColor(ui.Hex("#fff8e7"))
		})
}
