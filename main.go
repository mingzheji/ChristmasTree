package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// AppMode 表示当前窗口模式。
type AppMode string

const (
	ModeMain   AppMode = "main"   // 完整主窗口
	ModeWidget AppMode = "widget" // 常驻桌面透明挂件
	ModeHidden AppMode = "hidden" // 仅驻留系统托盘（已取消桌面常驻）
)

// AppState 窗口与挂件共享状态。
type AppState struct {
	Mode           AppMode `json:"mode"`
	ClickThrough   bool    `json:"clickThrough"`
	AlwaysOnTop    bool    `json:"alwaysOnTop"`
	LightBgBoost   bool    `json:"lightBgBoost"`
	CrystalNeedles bool    `json:"crystalNeedles"`
	ThemeIdx       int     `json:"themeIdx"`
	MusicTrack     int     `json:"musicTrack"`
	WidgetScale    float64 `json:"widgetScale"`
	TreeZoom       float64 `json:"treeZoom"`
	DisplayScale   float64 `json:"displayScale"`
}

const (
	widgetBaseWidth  = 360
	widgetBaseHeight = 460
	widgetMargin     = 24
	unghostBtnSize   = 22
	unghostBtnMargin = 10
	minWidgetScale   = 0.75
	maxWidgetScale   = 1.50
	minTreeZoom      = 0.56
	maxTreeZoom      = 1.48
)

// widgetPrefs 持久化挂件在多屏/高分屏环境下的位置与缩放偏好。
type widgetPrefs struct {
	HasCustomPos       bool    `json:"hasCustomPos"`
	X                  int     `json:"x"`
	Y                  int     `json:"y"`
	WidgetScale        float64 `json:"widgetScale"`
	TreeZoom           float64 `json:"treeZoom"`
	LightBgBoost       bool    `json:"lightBgBoost"`
	PlainNeedles       bool    `json:"plainNeedles"`
	ThemeIdx           int     `json:"themeIdx"`
	MusicTrack         int     `json:"musicTrack"`
	DisplayID          int64   `json:"displayId"`
	DisplayScaleFactor float64 `json:"displayScaleFactor"`
	RelX               float64 `json:"relX"`
	RelY               float64 `json:"relY"`
}

// AppController 管理原生 GPU 主窗口、桌面透明挂件、音频引擎与系统托盘。
type AppController struct {
	mu               sync.Mutex
	state            AppState
	prefs            widgetPrefs
	prefsPath        string
	saveTimer        *time.Timer
	suppressMoveSave bool
	quitting         bool

	sound        *soundEngine
	photos       *photoLibrary
	camGesture   *cameraGestureController
	topmostGuard *widgetTopmostGuard
	mainWin      *mygo.Window
	widgetWin    *mygo.Window
	mainView     *mainViewState
	widgetView   *widgetViewState
	iconPNG      []byte
	tray         *mygo.Tray
	trayMenu     *mygo.Menu
}

func newAppController() *AppController {
	c := &AppController{
		state: AppState{
			Mode:           ModeMain,
			ClickThrough:   false,
			AlwaysOnTop:    true,
			CrystalNeedles: true,
			WidgetScale:    1.0,
			TreeZoom:       0,
			DisplayScale:   1.0,
		},
		prefs: widgetPrefs{
			WidgetScale: 1.0,
		},
		sound:        newSoundEngine(),
		photos:       newPhotoLibrary(),
		camGesture:   newCameraGestureController(),
		topmostGuard: newWidgetTopmostGuard(),
	}
	c.photos.onChange = c.refreshPhotoViews
	return c
}

func (c *AppController) refreshPhotoViews() {
	c.mu.Lock()
	mainWin, widgetWin := c.mainWin, c.widgetWin
	c.mu.Unlock()
	if mainWin != nil {
		mainWin.Invalidate()
	}
	if widgetWin != nil {
		widgetWin.Invalidate()
	}
}

func clampFloat(v, minV, maxV float64) float64 {
	if v < minV {
		return minV
	}
	if v > maxV {
		return maxV
	}
	return v
}

func widgetSizeForScale(scale float64) (int, int) {
	s := clampFloat(scale, minWidgetScale, maxWidgetScale)
	return int(math.Round(float64(widgetBaseWidth) * s)), int(math.Round(float64(widgetBaseHeight) * s))
}

func clampToWorkArea(x, y, w, h int, wa mygo.Rectangle) (int, int) {
	maxX := wa.X + wa.Width - w
	maxY := wa.Y + wa.Height - h
	if maxX < wa.X {
		x = wa.X
	} else {
		if x < wa.X {
			x = wa.X
		}
		if x > maxX {
			x = maxX
		}
	}
	if maxY < wa.Y {
		y = wa.Y
	} else {
		if y < wa.Y {
			y = wa.Y
		}
		if y > maxY {
			y = maxY
		}
	}
	return x, y
}

func defaultWidgetPositionOnDisplay(d mygo.Display, w, h int) (int, int) {
	wa := d.WorkArea
	x := wa.X + wa.Width - w - widgetMargin
	y := wa.Y + wa.Height - h - widgetMargin
	return clampToWorkArea(x, y, w, h, wa)
}

func relativeInWorkArea(x, y, w, h int, wa mygo.Rectangle) (float64, float64) {
	spanX := wa.Width - w
	spanY := wa.Height - h
	relX := 1.0
	relY := 1.0
	if spanX > 0 {
		relX = clampFloat(float64(x-wa.X)/float64(spanX), 0, 1)
	}
	if spanY > 0 {
		relY = clampFloat(float64(y-wa.Y)/float64(spanY), 0, 1)
	}
	return relX, relY
}

func positionFromRelative(relX, relY float64, w, h int, wa mygo.Rectangle) (int, int) {
	spanX := wa.Width - w
	spanY := wa.Height - h
	x := wa.X
	y := wa.Y
	if spanX > 0 {
		x = wa.X + int(math.Round(clampFloat(relX, 0, 1)*float64(spanX)))
	}
	if spanY > 0 {
		y = wa.Y + int(math.Round(clampFloat(relY, 0, 1)*float64(spanY)))
	}
	return clampToWorkArea(x, y, w, h, wa)
}

func rectOverlapArea(a, b mygo.Rectangle) int {
	x1 := max(a.X, b.X)
	y1 := max(a.Y, b.Y)
	x2 := min(a.X+a.Width, b.X+b.Width)
	y2 := min(a.Y+a.Height, b.Y+b.Height)
	if x2 <= x1 || y2 <= y1 {
		return 0
	}
	return (x2 - x1) * (y2 - y1)
}

func findDisplayByID(id int64) (mygo.Display, bool) {
	if id == 0 {
		return mygo.Display{}, false
	}
	for _, d := range mygo.Screen.Displays() {
		if d.ID == id {
			return d, true
		}
	}
	return mygo.Display{}, false
}

func isRectVisibleOnAnyDisplay(r mygo.Rectangle) bool {
	minArea := (r.Width * r.Height) / 4
	if minArea < 1 {
		minArea = 1
	}
	for _, d := range mygo.Screen.Displays() {
		if rectOverlapArea(r, d.WorkArea) >= minArea {
			return true
		}
	}
	return false
}

func (c *AppController) initPrefsPath() {
	dir, err := mygo.App.Path(mygo.PathUserData)
	if err != nil || dir == "" {
		return
	}
	c.prefsPath = filepath.Join(dir, "widget-prefs.json")
}

func (c *AppController) loadPrefs() {
	c.initPrefsPath()
	if c.prefsPath == "" {
		return
	}
	data, err := os.ReadFile(c.prefsPath)
	if err != nil {
		return
	}
	var p widgetPrefs
	if err := json.Unmarshal(data, &p); err != nil {
		log.Printf("解析挂件配置失败: %v", err)
		return
	}
	if p.WidgetScale <= 0 {
		p.WidgetScale = 1.0
	} else {
		p.WidgetScale = clampFloat(p.WidgetScale, minWidgetScale, maxWidgetScale)
	}
	if p.TreeZoom > 0 {
		p.TreeZoom = clampFloat(p.TreeZoom, minTreeZoom, maxTreeZoom)
	}
	if p.ThemeIdx < 0 || p.ThemeIdx >= len(themes) {
		p.ThemeIdx = 0
	}
	if p.MusicTrack < 0 || p.MusicTrack >= len(melodyTracks) {
		p.MusicTrack = 0
	}
	c.mu.Lock()
	c.prefs = p
	c.state.WidgetScale = p.WidgetScale
	c.state.TreeZoom = p.TreeZoom
	c.state.LightBgBoost = p.LightBgBoost
	c.state.CrystalNeedles = !p.PlainNeedles
	c.state.ThemeIdx = p.ThemeIdx
	c.state.MusicTrack = p.MusicTrack
	c.mu.Unlock()
	c.sound.SetTrack(p.MusicTrack)
}

func (c *AppController) savePrefsNow() {
	c.mu.Lock()
	path := c.prefsPath
	p := c.prefs
	if c.saveTimer != nil {
		c.saveTimer.Stop()
		c.saveTimer = nil
	}
	c.mu.Unlock()

	if path == "" {
		return
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return
	}
	data, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return
	}
	_ = os.WriteFile(path, data, 0o644)
}

func (c *AppController) scheduleSavePrefs() {
	c.mu.Lock()
	if c.saveTimer != nil {
		c.saveTimer.Stop()
	}
	c.saveTimer = time.AfterFunc(320*time.Millisecond, func() {
		c.savePrefsNow()
	})
	c.mu.Unlock()
}

func (c *AppController) resolveWidgetPlacement(fallbackDisplay mygo.Display) (int, int, int, int, mygo.Display) {
	c.mu.Lock()
	p := c.prefs
	c.mu.Unlock()

	scale := p.WidgetScale
	if scale <= 0 {
		scale = 1.0
	}
	w, h := widgetSizeForScale(scale)

	if !p.HasCustomPos {
		x, y := defaultWidgetPositionOnDisplay(fallbackDisplay, w, h)
		return x, y, w, h, fallbackDisplay
	}

	if d, ok := findDisplayByID(p.DisplayID); ok {
		savedRect := mygo.Rectangle{X: p.X, Y: p.Y, Width: w, Height: h}
		scaleChanged := p.DisplayScaleFactor > 0 && d.ScaleFactor > 0 && math.Abs(p.DisplayScaleFactor-d.ScaleFactor) > 0.05
		if !scaleChanged && rectOverlapArea(savedRect, d.WorkArea) >= (w*h)/2 {
			x, y := clampToWorkArea(p.X, p.Y, w, h, d.WorkArea)
			return x, y, w, h, d
		}
		x, y := positionFromRelative(p.RelX, p.RelY, w, h, d.WorkArea)
		return x, y, w, h, d
	}

	savedRect := mygo.Rectangle{X: p.X, Y: p.Y, Width: w, Height: h}
	if isRectVisibleOnAnyDisplay(savedRect) {
		d := mygo.Screen.DisplayMatching(savedRect)
		x, y := clampToWorkArea(p.X, p.Y, w, h, d.WorkArea)
		return x, y, w, h, d
	}

	x, y := positionFromRelative(p.RelX, p.RelY, w, h, fallbackDisplay.WorkArea)
	return x, y, w, h, fallbackDisplay
}

func (c *AppController) updateWidgetInputRegion(widgetWin *mygo.Window, enabled bool, scale float64) {
	if widgetWin == nil {
		return
	}
	widgetWin.SetIgnoreMouseEvents(false)
	if enabled {
		w, _ := widgetSizeForScale(scale)
		widgetWin.SetInputRegion([]mygo.Rectangle{
			{
				X:      max(4, w-unghostBtnSize-unghostBtnMargin),
				Y:      unghostBtnMargin,
				Width:  unghostBtnSize,
				Height: unghostBtnSize,
			},
		})
	} else {
		widgetWin.SetInputRegion(nil)
	}
}

func (c *AppController) moveWidgetProgrammatically(widgetWin *mygo.Window, x, y, w, h int, resize bool) {
	if widgetWin == nil {
		return
	}
	c.mu.Lock()
	c.suppressMoveSave = true
	c.mu.Unlock()

	if resize {
		widgetWin.SetBounds(mygo.Rectangle{X: x, Y: y, Width: w, Height: h})
	} else {
		widgetWin.SetPosition(x, y)
	}

	time.AfterFunc(120*time.Millisecond, func() {
		c.mu.Lock()
		c.suppressMoveSave = false
		c.mu.Unlock()
	})
}

func (c *AppController) GetState() AppState {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.state
}

func (c *AppController) createMainWindow() (*mygo.Window, *mainViewState) {
	c.mu.Lock()
	icon := c.iconPNG
	c.mu.Unlock()

	mv := newMainViewState(c)
	win := mygo.NewWindow(mygo.WindowOptions{
		Title:           "Christmas Tree",
		Width:           1200,
		Height:          780,
		MinWidth:        800,
		MinHeight:       560,
		FullScreen:      true,
		BackgroundColor: "#030612",
		StateKey:        "main",
		Content:         ui.View(mv.view),
	})
	mv.win = win
	c.camGesture.SetCallbacks(
		func() {
			c.mu.Lock()
			mw := c.mainWin
			c.mu.Unlock()
			if mw != nil {
				mw.Invalidate()
			}
		},
		func(text string, cyan bool) {
			c.mu.Lock()
			mw := c.mainWin
			mView := c.mainView
			c.mu.Unlock()
			if mw != nil && mView != nil {
				mw.Update(func() {
					mView.showToast(text, cyan)
				})
			}
		},
	)
	if len(icon) > 0 {
		_ = win.SetIcon(icon)
	}
	// 无论历史 window-state.json 记录为何，打开主窗口始终直接进入沉浸全屏（按 F / Esc 可随时退出）
	win.SetFullScreen(true)

	win.OnMinimize(func() {
		c.mu.Lock()
		active := c.mainWin == win && !c.quitting
		c.mu.Unlock()
		if active {
			go c.PinToDesktop()
		}
	})

	win.OnClose(func(e *mygo.CloseEvent) {
		c.mu.Lock()
		quitting := c.quitting
		active := c.mainWin == win
		c.mu.Unlock()
		if quitting || !active {
			return
		}
		e.PreventDefault()
		go c.PinToDesktop()
	})

	return win, mv
}

func (c *AppController) createWidgetWindow(targetDisplay mygo.Display) (*mygo.Window, *widgetViewState, mygo.Display) {
	wx, wy, ww, wh, wd := c.resolveWidgetPlacement(targetDisplay)

	c.mu.Lock()
	alwaysOnTop := c.state.AlwaysOnTop
	c.mu.Unlock()

	wv := newWidgetViewState(c)
	win := mygo.NewWindow(mygo.WindowOptions{
		Title:             "Christmas Tree Widget",
		Width:             ww,
		Height:            wh,
		X:                 wx,
		Y:                 wy,
		Hidden:            true,
		Frameless:         true,
		Transparent:       true,
		AlwaysOnTop:       alwaysOnTop,
		SkipTaskbar:       true,
		DisableResize:     true,
		DisableMinimize:   true,
		DisableMaximize:   true,
		DisableFullScreen: true,
		DisableShadow:     true,
		Content:           ui.View(wv.view),
	})
	wv.win = win

	win.OnMove(func() {
		c.mu.Lock()
		active := c.widgetWin == win
		c.mu.Unlock()
		if active {
			go c.recordWidgetMove()
		}
	})

	win.OnClose(func(e *mygo.CloseEvent) {
		c.mu.Lock()
		quitting := c.quitting
		active := c.widgetWin == win
		c.mu.Unlock()
		if quitting || !active {
			return
		}
		e.PreventDefault()
		go c.UnpinFromDesktop()
	})

	return win, wv, wd
}

func (c *AppController) ToggleMainFullscreen() {
	c.mu.Lock()
	w := c.mainWin
	c.mu.Unlock()
	if w != nil {
		w.SetFullScreen(!w.IsFullScreen())
		w.Invalidate()
	}
}

func (c *AppController) ExitMainFullscreen() {
	c.mu.Lock()
	w := c.mainWin
	c.mu.Unlock()
	if w != nil && w.IsFullScreen() {
		w.SetFullScreen(false)
		w.Invalidate()
	}
}

func (c *AppController) IsMainFullscreen() bool {
	c.mu.Lock()
	w := c.mainWin
	c.mu.Unlock()
	return w != nil && w.IsFullScreen()
}

func (c *AppController) PinToDesktop() {
	c.camGesture.Stop()
	c.mu.Lock()
	c.state.Mode = ModeWidget
	oldMain := c.mainWin
	c.mainWin = nil
	c.mainView = nil
	widgetWin := c.widgetWin
	clickThrough := c.state.ClickThrough
	alwaysOnTop := c.state.AlwaysOnTop
	scale := c.state.WidgetScale
	c.mu.Unlock()

	targetDisplay := mygo.Screen.PrimaryDisplay()
	if oldMain != nil {
		mb := oldMain.Bounds()
		if mb.Width > 0 && mb.Height > 0 {
			targetDisplay = mygo.Screen.DisplayMatching(mb)
		}
	}

	if widgetWin == nil {
		w, wv, wd := c.createWidgetWindow(targetDisplay)
		widgetWin = w
		c.mu.Lock()
		c.widgetWin = w
		c.widgetView = wv
		if wd.ScaleFactor > 0 {
			c.state.DisplayScale = wd.ScaleFactor
		}
		c.mu.Unlock()
	} else {
		x, y, w, h, d := c.resolveWidgetPlacement(targetDisplay)
		c.moveWidgetProgrammatically(widgetWin, x, y, w, h, true)
		c.mu.Lock()
		if d.ScaleFactor > 0 {
			c.state.DisplayScale = d.ScaleFactor
		}
		c.mu.Unlock()
	}

	c.updateWidgetInputRegion(widgetWin, clickThrough, scale)
	if !widgetWin.IsVisible() {
		widgetWin.ShowInactive()
	}

	if oldMain != nil {
		oldMain.Hide()
		oldMain.Destroy()
	}

	// 旧全屏主窗口关闭后系统会激活下层窗口（可能是其他全屏应用），此时必须重申置顶并启动置顶守护
	if alwaysOnTop {
		widgetWin.SetAlwaysOnTop(true)
		c.topmostGuard.Start(widgetWin)
	} else {
		c.topmostGuard.Stop()
		widgetWin.SetAlwaysOnTop(false)
	}
	c.syncPinMenuChecked(true)
}

func (c *AppController) UnpinFromDesktop() {
	c.topmostGuard.Stop()

	c.mu.Lock()
	if c.state.Mode == ModeWidget {
		c.state.Mode = ModeHidden
	}
	oldWidget := c.widgetWin
	c.widgetWin = nil
	c.widgetView = nil
	c.mu.Unlock()

	if oldWidget != nil {
		oldWidget.Hide()
		oldWidget.Destroy()
	}
	c.syncPinMenuChecked(false)
}

func (c *AppController) syncPinMenuChecked(checked bool) {
	c.mu.Lock()
	menu := c.trayMenu
	c.mu.Unlock()
	if menu != nil {
		if item := menu.ItemByID("pin-to-desktop"); item != nil {
			item.SetChecked(checked)
		}
	}
}

func (c *AppController) ShowMain() {
	c.topmostGuard.Stop()

	c.mu.Lock()
	c.state.Mode = ModeMain
	oldWidget := c.widgetWin
	c.widgetWin = nil
	c.widgetView = nil
	mainWin := c.mainWin
	c.mu.Unlock()

	if mainWin == nil {
		w, mv := c.createMainWindow()
		mainWin = w
		c.mu.Lock()
		c.mainWin = w
		c.mainView = mv
		c.mu.Unlock()
	}

	if mainWin != nil {
		if mainWin.IsMinimized() {
			mainWin.Restore()
		}
		mainWin.Show()
		mainWin.Focus()
	}

	if oldWidget != nil {
		oldWidget.Hide()
		oldWidget.Destroy()
	}
	c.syncPinMenuChecked(false)
}

func (c *AppController) ToggleMode() {
	if c.GetState().Mode == ModeMain {
		c.PinToDesktop()
	} else {
		c.ShowMain()
	}
}

func (c *AppController) SetClickThrough(enabled bool) {
	c.mu.Lock()
	c.state.ClickThrough = enabled
	widgetWin := c.widgetWin
	wv := c.widgetView
	menu := c.trayMenu
	alwaysOnTop := c.state.AlwaysOnTop
	scale := c.state.WidgetScale
	c.mu.Unlock()

	c.updateWidgetInputRegion(widgetWin, enabled, scale)
	if widgetWin != nil && alwaysOnTop {
		c.topmostGuard.Reinforce(widgetWin)
	}
	if widgetWin != nil {
		widgetWin.Update(func() {
			if wv != nil {
				if enabled {
					wv.showToast("穿透已开启 · 节能中 (Alt+Shift+T 取消)", true)
					wv.triggerPulse(true)
				} else {
					wv.showToast("已恢复挂件交互", false)
					wv.triggerPulse(false)
				}
			}
		})
	}
	if menu != nil {
		if item := menu.ItemByID("click-through"); item != nil {
			item.SetChecked(enabled)
		}
	}
}

func (c *AppController) ToggleClickThrough() {
	c.SetClickThrough(!c.GetState().ClickThrough)
}

func (c *AppController) SetWidgetAlwaysOnTop(enabled bool) {
	c.mu.Lock()
	c.state.AlwaysOnTop = enabled
	widgetWin := c.widgetWin
	menu := c.trayMenu
	c.mu.Unlock()

	if widgetWin != nil {
		if enabled {
			widgetWin.SetAlwaysOnTop(true)
			c.topmostGuard.Start(widgetWin)
		} else {
			c.topmostGuard.Stop()
			widgetWin.SetAlwaysOnTop(false)
		}
	} else if !enabled {
		c.topmostGuard.Stop()
	}
	if menu != nil {
		if item := menu.ItemByID("always-on-top"); item != nil {
			item.SetChecked(enabled)
		}
	}
}

func (c *AppController) SetWidgetScale(scale float64) {
	clamped := math.Round(clampFloat(scale, minWidgetScale, maxWidgetScale)*100) / 100

	c.mu.Lock()
	widgetWin := c.widgetWin
	wv := c.widgetView
	c.state.WidgetScale = clamped
	c.prefs.WidgetScale = clamped
	clickThrough := c.state.ClickThrough
	alwaysOnTop := c.state.AlwaysOnTop
	menu := c.trayMenu
	c.mu.Unlock()

	if widgetWin != nil {
		oldBounds := widgetWin.Bounds()
		newW, newH := widgetSizeForScale(clamped)
		d := mygo.Screen.DisplayMatching(oldBounds)
		cx := oldBounds.X + oldBounds.Width/2
		cy := oldBounds.Y + oldBounds.Height/2
		nx, ny := clampToWorkArea(cx-newW/2, cy-newH/2, newW, newH, d.WorkArea)
		c.moveWidgetProgrammatically(widgetWin, nx, ny, newW, newH, true)
		c.updateWidgetInputRegion(widgetWin, clickThrough, clamped)
		if alwaysOnTop {
			c.topmostGuard.Reinforce(widgetWin)
		}

		relX, relY := relativeInWorkArea(nx, ny, newW, newH, d.WorkArea)
		c.mu.Lock()
		c.prefs.X = nx
		c.prefs.Y = ny
		c.prefs.DisplayID = d.ID
		c.prefs.DisplayScaleFactor = d.ScaleFactor
		c.prefs.RelX = relX
		c.prefs.RelY = relY
		if d.ScaleFactor > 0 {
			c.state.DisplayScale = d.ScaleFactor
		}
		c.mu.Unlock()

		widgetWin.Update(func() {
			if wv != nil {
				wv.showToast(fmt.Sprintf("挂件尺寸：%d%%", int(math.Round(clamped*100))), false)
				wv.triggerPulse(false)
			}
		})
	}

	if menu != nil {
		c.syncScaleMenuChecked(menu, clamped)
	}
	c.scheduleSavePrefs()
}

func (c *AppController) SetTreeZoom(zoom float64) {
	clamped := math.Round(clampFloat(zoom, minTreeZoom, maxTreeZoom)*1000) / 1000
	c.mu.Lock()
	c.state.TreeZoom = clamped
	c.prefs.TreeZoom = clamped
	c.mu.Unlock()
	c.scheduleSavePrefs()
}

func (c *AppController) SetThemeIdx(idx int) {
	if idx < 0 || idx >= len(themes) {
		return
	}
	c.mu.Lock()
	c.state.ThemeIdx = idx
	c.prefs.ThemeIdx = idx
	c.mu.Unlock()
	c.scheduleSavePrefs()
}

func (c *AppController) SetCrystalNeedles(enabled bool) {
	c.mu.Lock()
	c.state.CrystalNeedles = enabled
	c.prefs.PlainNeedles = !enabled
	c.mu.Unlock()
	c.scheduleSavePrefs()
}

func (c *AppController) NextMusicTrack() string {
	label, _ := c.sound.NextTrack()
	idx := c.sound.TrackIdx()
	c.mu.Lock()
	c.state.MusicTrack = idx
	c.prefs.MusicTrack = idx
	c.mu.Unlock()
	c.scheduleSavePrefs()
	return label
}

func (c *AppController) SetLightBgBoostFromUI(enabled bool) {
	c.mu.Lock()
	c.state.LightBgBoost = enabled
	c.prefs.LightBgBoost = enabled
	menu := c.trayMenu
	c.mu.Unlock()

	if menu != nil {
		go func() {
			if item := menu.ItemByID("light-bg-boost"); item != nil {
				item.SetChecked(enabled)
			}
		}()
	}
	c.scheduleSavePrefs()
}

func (c *AppController) SetLightBgBoost(enabled bool) {
	c.mu.Lock()
	c.state.LightBgBoost = enabled
	c.prefs.LightBgBoost = enabled
	widgetWin := c.widgetWin
	wv := c.widgetView
	menu := c.trayMenu
	c.mu.Unlock()

	if widgetWin != nil {
		widgetWin.Update(func() {
			if wv != nil {
				wv.scene.setLightBgBoost(enabled)
				if enabled {
					wv.showToast("浅色背景增强：已开启（宝石高对比）", false)
					wv.triggerPulse(false)
				} else {
					wv.showToast("浅色背景增强：已关闭", false)
					wv.triggerPulse(false)
				}
			}
		})
	}
	if menu != nil {
		if item := menu.ItemByID("light-bg-boost"); item != nil {
			item.SetChecked(enabled)
		}
	}
	c.scheduleSavePrefs()
}

func (c *AppController) syncScaleMenuChecked(menu *mygo.Menu, scale float64) {
	if item := menu.ItemByID("widget-scale-sm"); item != nil {
		item.SetChecked(math.Abs(scale-0.85) < 0.04)
	}
	if item := menu.ItemByID("widget-scale-md"); item != nil {
		item.SetChecked(math.Abs(scale-1.0) < 0.04)
	}
	if item := menu.ItemByID("widget-scale-lg"); item != nil {
		item.SetChecked(math.Abs(scale-1.25) < 0.04)
	}
}

func (c *AppController) ResetWidgetPosition() {
	c.mu.Lock()
	widgetWin := c.widgetWin
	mainWin := c.mainWin
	clickThrough := c.state.ClickThrough
	alwaysOnTop := c.state.AlwaysOnTop
	menu := c.trayMenu
	c.state.WidgetScale = 1.0
	c.prefs.HasCustomPos = false
	c.prefs.WidgetScale = 1.0
	c.mu.Unlock()

	targetDisplay := mygo.Screen.PrimaryDisplay()
	if mainWin != nil && mainWin.IsVisible() {
		mb := mainWin.Bounds()
		if mb.Width > 0 && mb.Height > 0 {
			targetDisplay = mygo.Screen.DisplayMatching(mb)
		}
	}

	w, h := widgetSizeForScale(1.0)
	x, y := defaultWidgetPositionOnDisplay(targetDisplay, w, h)
	if widgetWin != nil {
		c.moveWidgetProgrammatically(widgetWin, x, y, w, h, true)
		c.updateWidgetInputRegion(widgetWin, clickThrough, 1.0)
		if alwaysOnTop {
			c.topmostGuard.Reinforce(widgetWin)
		}
		widgetWin.Invalidate()
	}

	relX, relY := relativeInWorkArea(x, y, w, h, targetDisplay.WorkArea)
	c.mu.Lock()
	c.prefs.X = x
	c.prefs.Y = y
	c.prefs.DisplayID = targetDisplay.ID
	c.prefs.DisplayScaleFactor = targetDisplay.ScaleFactor
	c.prefs.RelX = relX
	c.prefs.RelY = relY
	if targetDisplay.ScaleFactor > 0 {
		c.state.DisplayScale = targetDisplay.ScaleFactor
	}
	c.mu.Unlock()

	if menu != nil {
		c.syncScaleMenuChecked(menu, 1.0)
	}
	c.savePrefsNow()
}

func (c *AppController) Quit() {
	c.camGesture.Stop()
	c.topmostGuard.Stop()
	c.sound.StopAll()
	c.savePrefsNow()
	c.mu.Lock()
	c.quitting = true
	c.mu.Unlock()
	mygo.App.Quit()
}

func (c *AppController) recordWidgetMove() {
	c.mu.Lock()
	if c.suppressMoveSave || c.widgetWin == nil {
		c.mu.Unlock()
		return
	}
	widgetWin := c.widgetWin
	c.mu.Unlock()

	b := widgetWin.Bounds()
	if b.Width <= 0 || b.Height <= 0 {
		return
	}
	d := mygo.Screen.DisplayMatching(b)
	relX, relY := relativeInWorkArea(b.X, b.Y, b.Width, b.Height, d.WorkArea)

	c.mu.Lock()
	c.prefs.HasCustomPos = true
	c.prefs.X = b.X
	c.prefs.Y = b.Y
	c.prefs.DisplayID = d.ID
	c.prefs.DisplayScaleFactor = d.ScaleFactor
	c.prefs.RelX = relX
	c.prefs.RelY = relY
	if d.ScaleFactor > 0 {
		c.state.DisplayScale = d.ScaleFactor
	}
	c.mu.Unlock()

	c.scheduleSavePrefs()
}

func (c *AppController) handleDisplaysChanged() {
	c.mu.Lock()
	widgetWin := c.widgetWin
	clickThrough := c.state.ClickThrough
	alwaysOnTop := c.state.AlwaysOnTop
	scale := c.state.WidgetScale
	c.mu.Unlock()

	if widgetWin == nil {
		return
	}
	x, y, w, h, d := c.resolveWidgetPlacement(mygo.Screen.PrimaryDisplay())
	c.moveWidgetProgrammatically(widgetWin, x, y, w, h, true)
	c.updateWidgetInputRegion(widgetWin, clickThrough, scale)
	if alwaysOnTop {
		c.topmostGuard.Reinforce(widgetWin)
	}

	c.mu.Lock()
	if d.ScaleFactor > 0 {
		c.state.DisplayScale = d.ScaleFactor
	}
	c.mu.Unlock()
}

func (c *AppController) setupWindowsAndTray() {
	c.loadPrefs()
	if c.prefsPath != "" {
		go c.photos.load(filepath.Join(filepath.Dir(c.prefsPath), "photos"))
	}
	iconPNG := makeTrayIconPNG()

	c.mu.Lock()
	c.iconPNG = iconPNG
	initScale := c.state.WidgetScale
	initLightBg := c.state.LightBgBoost
	c.mu.Unlock()

	// 启动时仅创建主窗口（纯原生 GPU 渲染，零 WebView2 进程）
	mainWin, mv := c.createMainWindow()
	c.mu.Lock()
	c.mainWin = mainWin
	c.mainView = mv
	c.mu.Unlock()

	mygo.Screen.OnDisplaysChanged(func() {
		go c.handleDisplaysChanged()
	})

	menu := mygo.NewMenu([]*mygo.MenuItem{
		{
			Label: "打开主窗口 (Alt+Shift+P)",
			Click: func(*mygo.MenuItem, *mygo.Window) { go c.ShowMain() },
		},
		{
			ID:      "pin-to-desktop",
			Label:   "常驻桌面挂件 (Alt+Shift+P)",
			Type:    mygo.MenuItemCheckbox,
			Checked: false,
			Click: func(item *mygo.MenuItem, _ *mygo.Window) {
				if item.Checked {
					go c.PinToDesktop()
				} else {
					go c.UnpinFromDesktop()
				}
			},
		},
		mygo.Separator(),
		{
			ID:      "widget-scale-sm",
			Label:   "挂件尺寸：紧凑 (85%)",
			Type:    mygo.MenuItemRadio,
			Checked: math.Abs(initScale-0.85) < 0.04,
			Click:   func(*mygo.MenuItem, *mygo.Window) { go c.SetWidgetScale(0.85) },
		},
		{
			ID:      "widget-scale-md",
			Label:   "挂件尺寸：标准 (100%)",
			Type:    mygo.MenuItemRadio,
			Checked: math.Abs(initScale-1.0) < 0.04,
			Click:   func(*mygo.MenuItem, *mygo.Window) { go c.SetWidgetScale(1.0) },
		},
		{
			ID:      "widget-scale-lg",
			Label:   "挂件尺寸：放大 (125%)",
			Type:    mygo.MenuItemRadio,
			Checked: math.Abs(initScale-1.25) < 0.04,
			Click:   func(*mygo.MenuItem, *mygo.Window) { go c.SetWidgetScale(1.25) },
		},
		mygo.Separator(),
		{
			ID:      "always-on-top",
			Label:   "挂件窗口置顶",
			Type:    mygo.MenuItemCheckbox,
			Checked: true,
			Click: func(item *mygo.MenuItem, _ *mygo.Window) {
				go c.SetWidgetAlwaysOnTop(item.Checked)
			},
		},
		{
			ID:      "click-through",
			Label:   "挂件鼠标穿透 (Alt+Shift+T)",
			Type:    mygo.MenuItemCheckbox,
			Checked: false,
			Click: func(item *mygo.MenuItem, _ *mygo.Window) {
				go c.SetClickThrough(item.Checked)
			},
		},
		{
			ID:      "light-bg-boost",
			Label:   "挂件浅色背景增强（白底更清晰）",
			Type:    mygo.MenuItemCheckbox,
			Checked: initLightBg,
			Click: func(item *mygo.MenuItem, _ *mygo.Window) {
				go c.SetLightBgBoost(item.Checked)
			},
		},
		{
			Label: "重置挂件位置与缩放",
			Click: func(*mygo.MenuItem, *mygo.Window) { go c.ResetWidgetPosition() },
		},
		mygo.Separator(),
		{
			Label: "退出 Christmas Tree",
			Click: func(*mygo.MenuItem, *mygo.Window) { go c.Quit() },
		},
	})

	c.mu.Lock()
	c.trayMenu = menu
	c.mu.Unlock()

	tray, err := mygo.NewTray(mygo.TrayOptions{
		ID:      "christmas-tree-tray",
		Icon:    iconPNG,
		ToolTip: "Christmas Tree（左键切换模式，右键菜单 · Alt+Shift+P）",
	})
	if err != nil {
		log.Printf("创建系统托盘失败: %v", err)
	} else {
		c.mu.Lock()
		c.tray = tray
		c.mu.Unlock()

		tray.OnClick(func() {
			go c.ToggleMode()
		})
		tray.OnRightClick(func() {
			tray.SetMenu(menu)
			tray.PopUpMenu()
			tray.SetMenu(nil)
		})
	}

	if err := mygo.GlobalShortcut.Register("Alt+Shift+P", func() {
		go c.ToggleMode()
	}); err != nil {
		log.Printf("注册全局快捷键 Alt+Shift+P 失败: %v", err)
	}

	if err := mygo.GlobalShortcut.Register("Alt+Shift+T", func() {
		go c.ToggleClickThrough()
	}); err != nil {
		log.Printf("注册全局快捷键 Alt+Shift+T 失败: %v", err)
	}
}

func main() {
	ctrl := newAppController()

	mygo.App.WhenReady(func() {
		ctrl.setupWindowsAndTray()
	})

	mygo.App.OnWindowAllClosed(func() {})
	mygo.App.OnActivate(func(bool) {
		go ctrl.ShowMain()
	})
	mygo.App.OnBeforeQuit(func(*mygo.QuitEvent) {
		ctrl.camGesture.Stop()
		ctrl.topmostGuard.Stop()
		ctrl.sound.StopAll()
		ctrl.savePrefsNow()
		ctrl.mu.Lock()
		ctrl.quitting = true
		ctrl.mu.Unlock()
	})

	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
