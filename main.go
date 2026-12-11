package main

import (
	"encoding/json"
	"log"
	"math"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/egoist/mygo"
)

// AppMode 表示当前窗口模式。
type AppMode string

const (
	ModeMain   AppMode = "main"   // 完整主窗口
	ModeWidget AppMode = "widget" // 常驻桌面透明挂件
)

// AppState 同步给主窗口和桌面挂件的状态。
type AppState struct {
	Mode         AppMode `json:"mode"`
	ClickThrough bool    `json:"clickThrough"`
	AlwaysOnTop  bool    `json:"alwaysOnTop"`
	WidgetScale  float64 `json:"widgetScale"`
	TreeZoom     float64 `json:"treeZoom"`
	DisplayScale float64 `json:"displayScale"`
}

// AppStateChanged 在窗口模式、穿透或缩放状态变化时广播给前端页面。
var AppStateChanged = mygo.NewEvent[AppState]("app:state")

const (
	widgetBaseWidth  = 360
	widgetBaseHeight = 460
	widgetMargin     = 24
	minWidgetScale   = 0.75
	maxWidgetScale   = 1.50
	minTreeZoom      = 0.72
	maxTreeZoom      = 1.48
)

// widgetPrefs 持久化挂件在多屏/高分屏环境下的位置与缩放偏好。
type widgetPrefs struct {
	HasCustomPos       bool    `json:"hasCustomPos"`
	X                  int     `json:"x"`
	Y                  int     `json:"y"`
	WidgetScale        float64 `json:"widgetScale"`
	TreeZoom           float64 `json:"treeZoom"`
	DisplayID          int64   `json:"displayId"`
	DisplayScaleFactor float64 `json:"displayScaleFactor"`
	RelX               float64 `json:"relX"`
	RelY               float64 `json:"relY"`
}

// AppController 管理主窗口、桌面常驻挂件与系统托盘，同时通过 mygo.Bind 暴露给前端调用。
type AppController struct {
	mu               sync.Mutex
	state            AppState
	prefs            widgetPrefs
	prefsPath        string
	saveTimer        *time.Timer
	suppressMoveSave bool
	quitting         bool

	mainWin   *mygo.Window
	widgetWin *mygo.Window
	iconPNG   []byte
	tray      *mygo.Tray
	trayMenu  *mygo.Menu
}

func newAppController() *AppController {
	return &AppController{
		state: AppState{
			Mode:         ModeMain,
			ClickThrough: false,
			AlwaysOnTop:  true,
			WidgetScale:  1.0,
			TreeZoom:     0,
			DisplayScale: 1.0,
		},
		prefs: widgetPrefs{
			WidgetScale: 1.0,
		},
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
	c.mu.Lock()
	c.prefs = p
	c.state.WidgetScale = p.WidgetScale
	c.state.TreeZoom = p.TreeZoom
	c.mu.Unlock()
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

	// 优先恢复到上次所在的同一块显示器，若缩放倍率变化则按相对位置自适应映射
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

	// 显示器 ID 不存在时，先看原坐标是否仍在任何已连接屏幕内
	savedRect := mygo.Rectangle{X: p.X, Y: p.Y, Width: w, Height: h}
	if isRectVisibleOnAnyDisplay(savedRect) {
		d := mygo.Screen.DisplayMatching(savedRect)
		x, y := clampToWorkArea(p.X, p.Y, w, h, d.WorkArea)
		return x, y, w, h, d
	}

	// 显示器已拔出，按相对比例回退到目标显示器工作区内
	x, y := positionFromRelative(p.RelX, p.RelY, w, h, fallbackDisplay.WorkArea)
	return x, y, w, h, fallbackDisplay
}

func (c *AppController) updateWidgetInputRegionLocked(widgetWin *mygo.Window, enabled bool, scale float64) {
	if widgetWin == nil {
		return
	}
	widgetWin.SetIgnoreMouseEvents(false)
	if enabled {
		w, _ := widgetSizeForScale(scale)
		widgetWin.SetInputRegion([]mygo.Rectangle{
			{X: max(8, w-94), Y: 10, Width: 84, Height: 28},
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

// GetState 返回当前应用状态（前端调用）。
func (c *AppController) GetState() AppState {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.state
}

func (c *AppController) createMainWindow() *mygo.Window {
	c.mu.Lock()
	icon := c.iconPNG
	c.mu.Unlock()

	win := mygo.NewWindow(mygo.WindowOptions{
		Title:           "Christmas Tree",
		URL:             "/",
		Width:           1200,
		Height:          780,
		MinWidth:        800,
		MinHeight:       560,
		BackgroundColor: "#030612",
		StateKey:        "main",
		Page: mygo.PageOptions{
			Autoplay: mygo.AutoplayAllow,
		},
	})
	if len(icon) > 0 {
		win.SetIcon(icon)
	}

	// 主窗口最小化 → 自动销毁主窗口并常驻到桌面挂件，仅保留单 WebView2 实例省内存
	win.OnMinimize(func() {
		c.mu.Lock()
		active := c.mainWin == win && !c.quitting
		c.mu.Unlock()
		if active {
			go c.PinToDesktop()
		}
	})

	// 主窗口点关闭 → 非退出且非模式切换时拦截，转为常驻桌面挂件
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

	return win
}

func (c *AppController) createWidgetWindow(targetDisplay mygo.Display) (*mygo.Window, mygo.Display) {
	wx, wy, ww, wh, wd := c.resolveWidgetPlacement(targetDisplay)

	c.mu.Lock()
	alwaysOnTop := c.state.AlwaysOnTop
	c.mu.Unlock()

	win := mygo.NewWindow(mygo.WindowOptions{
		Title:         "Christmas Tree Widget",
		URL:           "/widget.html",
		Width:         ww,
		Height:        wh,
		X:             wx,
		Y:             wy,
		Hidden:        true,
		Frameless:     true,
		Transparent:   true,
		AlwaysOnTop:   alwaysOnTop,
		SkipTaskbar:   true,
		DisableResize: true,
		DisableShadow: true,
		Page: mygo.PageOptions{
			BackgroundThrottling: mygo.ThrottlingOff,
			Autoplay:             mygo.AutoplayAllow,
		},
	})

	// 记录用户拖动挂件后的跨屏坐标与相对锚点
	win.OnMove(func() {
		c.mu.Lock()
		active := c.widgetWin == win
		c.mu.Unlock()
		if active {
			go c.recordWidgetMove()
		}
	})

	// 桌面挂件被系统关闭时（如 Alt+F4）→ 非退出时隐藏并销毁，切回主窗口或托盘待命
	win.OnClose(func(e *mygo.CloseEvent) {
		c.mu.Lock()
		quitting := c.quitting
		active := c.widgetWin == win
		c.mu.Unlock()
		if quitting || !active {
			return
		}
		e.PreventDefault()
		win.Hide()
	})

	return win, wd
}

// PinToDesktop 切到常驻桌面的透明粒子挂件，并销毁隐藏的主窗口以大幅降低 WebView2 内存占用。
func (c *AppController) PinToDesktop() AppState {
	c.mu.Lock()
	c.state.Mode = ModeWidget
	oldMain := c.mainWin
	c.mainWin = nil
	widgetWin := c.widgetWin
	clickThrough := c.state.ClickThrough
	scale := c.state.WidgetScale
	c.mu.Unlock()

	// 若尚未自定义挂件位置，跟随主窗口当前所在显示器落位到其右下角
	targetDisplay := mygo.Screen.PrimaryDisplay()
	if oldMain != nil {
		mb := oldMain.Bounds()
		if mb.Width > 0 && mb.Height > 0 {
			targetDisplay = mygo.Screen.DisplayMatching(mb)
		}
	}

	var wd mygo.Display
	if widgetWin == nil {
		widgetWin, wd = c.createWidgetWindow(targetDisplay)
		c.mu.Lock()
		c.widgetWin = widgetWin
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

	c.updateWidgetInputRegionLocked(widgetWin, clickThrough, scale)
	if !widgetWin.IsVisible() {
		widgetWin.ShowInactive()
	}

	// 销毁主窗口释放其 WebView2 渲染进程与 GPU 帧缓冲
	if oldMain != nil {
		oldMain.Hide()
		oldMain.Destroy()
	}

	c.mu.Lock()
	st := c.state
	c.mu.Unlock()

	AppStateChanged.Broadcast(st)
	return st
}

// ShowMain 恢复并聚焦主窗口，同时销毁桌面挂件窗口，始终只保留单一 WebView2 实例。
func (c *AppController) ShowMain() AppState {
	c.mu.Lock()
	c.state.Mode = ModeMain
	oldWidget := c.widgetWin
	c.widgetWin = nil
	mainWin := c.mainWin
	c.mu.Unlock()

	if mainWin == nil {
		mainWin = c.createMainWindow()
		c.mu.Lock()
		c.mainWin = mainWin
		c.mu.Unlock()
	}

	if mainWin != nil {
		if mainWin.IsMinimized() {
			mainWin.Restore()
		}
		mainWin.Show()
		mainWin.Focus()
	}

	// 销毁挂件窗口释放其 WebView2 渲染进程与透明合成层
	if oldWidget != nil {
		oldWidget.Hide()
		oldWidget.Destroy()
	}

	c.mu.Lock()
	st := c.state
	c.mu.Unlock()

	AppStateChanged.Broadcast(st)
	return st
}

// ToggleMode 在主窗口与桌面常驻挂件之间切换。
func (c *AppController) ToggleMode() AppState {
	if c.GetState().Mode == ModeMain {
		return c.PinToDesktop()
	}
	return c.ShowMain()
}

// SetClickThrough 开启或关闭桌面挂件的鼠标穿透。
// 开启时仅保留右上角“取消穿透”小按钮可点击，其余粒子区域全部穿透到桌面；同时也可通过托盘菜单或 Alt+Shift+T 取消。
func (c *AppController) SetClickThrough(enabled bool) AppState {
	c.mu.Lock()
	c.state.ClickThrough = enabled
	st := c.state
	widgetWin := c.widgetWin
	menu := c.trayMenu
	scale := c.state.WidgetScale
	c.mu.Unlock()

	c.updateWidgetInputRegionLocked(widgetWin, enabled, scale)
	if menu != nil {
		if item := menu.ItemByID("click-through"); item != nil {
			item.SetChecked(enabled)
		}
	}
	AppStateChanged.Broadcast(st)
	return st
}

// ToggleClickThrough 切换桌面挂件的鼠标穿透状态。
func (c *AppController) ToggleClickThrough() AppState {
	return c.SetClickThrough(!c.GetState().ClickThrough)
}

// SetWidgetAlwaysOnTop 切换桌面挂件是否置顶。
func (c *AppController) SetWidgetAlwaysOnTop(enabled bool) AppState {
	c.mu.Lock()
	c.state.AlwaysOnTop = enabled
	st := c.state
	widgetWin := c.widgetWin
	menu := c.trayMenu
	c.mu.Unlock()

	if widgetWin != nil {
		widgetWin.SetAlwaysOnTop(enabled)
	}
	if menu != nil {
		if item := menu.ItemByID("always-on-top"); item != nil {
			item.SetChecked(enabled)
		}
	}
	AppStateChanged.Broadcast(st)
	return st
}

// SetWidgetScale 调整并记住桌面挂件的窗口缩放比例（0.75 ~ 1.50）。
func (c *AppController) SetWidgetScale(scale float64) AppState {
	clamped := math.Round(clampFloat(scale, minWidgetScale, maxWidgetScale)*100) / 100

	c.mu.Lock()
	widgetWin := c.widgetWin
	c.state.WidgetScale = clamped
	c.prefs.WidgetScale = clamped
	clickThrough := c.state.ClickThrough
	menu := c.trayMenu
	c.mu.Unlock()

	if widgetWin != nil {
		oldBounds := widgetWin.Bounds()
		newW, newH := widgetSizeForScale(clamped)
		d := mygo.Screen.DisplayMatching(oldBounds)
		// 保持中心点稳定并约束在所在显示器安全工作区内
		cx := oldBounds.X + oldBounds.Width/2
		cy := oldBounds.Y + oldBounds.Height/2
		nx, ny := clampToWorkArea(cx-newW/2, cy-newH/2, newW, newH, d.WorkArea)
		c.moveWidgetProgrammatically(widgetWin, nx, ny, newW, newH, true)
		c.updateWidgetInputRegionLocked(widgetWin, clickThrough, clamped)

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
	}

	if menu != nil {
		c.syncScaleMenuChecked(menu, clamped)
	}
	c.scheduleSavePrefs()

	c.mu.Lock()
	st := c.state
	c.mu.Unlock()
	AppStateChanged.Broadcast(st)
	return st
}

// SetTreeZoom 记住用户在 3D 圣诞树中滚轮调节的视角缩放比例。
func (c *AppController) SetTreeZoom(zoom float64) AppState {
	clamped := math.Round(clampFloat(zoom, minTreeZoom, maxTreeZoom)*1000) / 1000
	c.mu.Lock()
	c.state.TreeZoom = clamped
	c.prefs.TreeZoom = clamped
	st := c.state
	c.mu.Unlock()

	c.scheduleSavePrefs()
	return st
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

// ResetWidgetPosition 将桌面挂件重置回当前显示器右下角并恢复默认缩放。
func (c *AppController) ResetWidgetPosition() AppState {
	c.mu.Lock()
	widgetWin := c.widgetWin
	mainWin := c.mainWin
	clickThrough := c.state.ClickThrough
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
		c.updateWidgetInputRegionLocked(widgetWin, clickThrough, 1.0)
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
	st := c.state
	c.mu.Unlock()

	if menu != nil {
		c.syncScaleMenuChecked(menu, 1.0)
	}
	c.savePrefsNow()
	AppStateChanged.Broadcast(st)
	return st
}

// Quit 彻底退出应用。
func (c *AppController) Quit() {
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
	scaleChanged := d.ScaleFactor > 0 && math.Abs(c.state.DisplayScale-d.ScaleFactor) > 0.01
	if d.ScaleFactor > 0 {
		c.state.DisplayScale = d.ScaleFactor
	}
	st := c.state
	c.mu.Unlock()

	c.scheduleSavePrefs()
	if scaleChanged {
		AppStateChanged.Broadcast(st)
	}
}

func (c *AppController) handleDisplaysChanged() {
	c.mu.Lock()
	widgetWin := c.widgetWin
	clickThrough := c.state.ClickThrough
	scale := c.state.WidgetScale
	c.mu.Unlock()

	if widgetWin == nil {
		return
	}
	x, y, w, h, d := c.resolveWidgetPlacement(mygo.Screen.PrimaryDisplay())
	c.moveWidgetProgrammatically(widgetWin, x, y, w, h, true)
	c.updateWidgetInputRegionLocked(widgetWin, clickThrough, scale)

	c.mu.Lock()
	if d.ScaleFactor > 0 {
		c.state.DisplayScale = d.ScaleFactor
	}
	st := c.state
	c.mu.Unlock()
	AppStateChanged.Broadcast(st)
}

func (c *AppController) setupWindowsAndTray() {
	c.loadPrefs()
	iconPNG := makeTrayIconPNG()

	c.mu.Lock()
	c.iconPNG = iconPNG
	initScale := c.state.WidgetScale
	c.mu.Unlock()

	// 启动时仅创建主窗口，挂件窗口按需延迟创建，避免双 WebView2 实例常驻占用内存
	mainWin := c.createMainWindow()
	c.mu.Lock()
	c.mainWin = mainWin
	c.mu.Unlock()

	// 显示器插拔、分辨率或 DPI 缩放变化时自动适配挂件位置
	mygo.Screen.OnDisplaysChanged(func() {
		go c.handleDisplaysChanged()
	})

	// 系统托盘（左键切换主窗口/挂件，右键打开控制菜单）
	menu := mygo.NewMenu([]*mygo.MenuItem{
		{
			Label: "打开主窗口 (Alt+Shift+P)",
			Click: func(*mygo.MenuItem, *mygo.Window) { go c.ShowMain() },
		},
		{
			Label: "常驻桌面挂件 (Alt+Shift+P)",
			Click: func(*mygo.MenuItem, *mygo.Window) { go c.PinToDesktop() },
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

	// 全局快捷键：随时切换主窗口 / 桌面常驻挂件
	if err := mygo.GlobalShortcut.Register("Alt+Shift+P", func() {
		go c.ToggleMode()
	}); err != nil {
		log.Printf("注册全局快捷键 Alt+Shift+P 失败: %v", err)
	}

	// 全局快捷键：随时开关挂件鼠标穿透
	if err := mygo.GlobalShortcut.Register("Alt+Shift+T", func() {
		go c.ToggleClickThrough()
	}); err != nil {
		log.Printf("注册全局快捷键 Alt+Shift+T 失败: %v", err)
	}
}

func configureWebView2MemoryFlags() {
	// 精简 WebView2 非必要特性、限制 V8 堆与 GPU/Skia 资源缓存上限、禁用多余备用渲染进程，显著降低常驻内存
	if os.Getenv("WEBVIEW2_ADDITIONAL_BROWSER_ARGUMENTS") == "" {
		_ = os.Setenv(
			"WEBVIEW2_ADDITIONAL_BROWSER_ARGUMENTS",
			"--js-flags=--max-old-space-size=64 --renderer-process-limit=1 --force-gpu-mem-available-mb=64 --gpu-program-cache-size-kb=4096 --disable-gpu-shader-disk-cache --disable-extensions --disable-background-networking --disable-sync --disable-component-update --disable-features=msWebOOUI,msPdfOOUI,msSmartScreenProtection,Translate,OptimizationHints,MediaRouter,SpareRendererForSitePerProcess,BackForwardCache --disk-cache-size=1048576 --autoplay-policy=no-user-gesture-required",
		)
	}
}

func main() {
	configureWebView2MemoryFlags()

	ctrl := newAppController()
	mygo.Bind(ctrl)

	mygo.App.WhenReady(func() {
		ctrl.setupWindowsAndTray()
	})

	// 关闭/隐藏窗口时不退出应用，保持常驻桌面与系统托盘
	mygo.App.OnWindowAllClosed(func() {})
	mygo.App.OnActivate(func(bool) {
		go ctrl.ShowMain()
	})
	mygo.App.OnBeforeQuit(func(*mygo.QuitEvent) {
		ctrl.savePrefsNow()
		ctrl.mu.Lock()
		ctrl.quitting = true
		ctrl.mu.Unlock()
	})

	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
