//go:build windows

package main

import (
	"sync"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"

	"github.com/egoist/mygo"
)

var (
	winUser32   = syscall.NewLazyDLL("user32.dll")
	winDwmapi   = syscall.NewLazyDLL("dwmapi.dll")
	winKernel32 = syscall.NewLazyDLL("kernel32.dll")

	procWinSetWindowPos            = winUser32.NewProc("SetWindowPos")
	procWinGetWindowLongPtrW       = winUser32.NewProc("GetWindowLongPtrW")
	procWinIsWindow                = winUser32.NewProc("IsWindow")
	procWinIsWindowVisible         = winUser32.NewProc("IsWindowVisible")
	procWinIsIconic                = winUser32.NewProc("IsIconic")
	procWinShowWindow              = winUser32.NewProc("ShowWindow")
	procWinGetWindow               = winUser32.NewProc("GetWindow")
	procWinGetWindowRect           = winUser32.NewProc("GetWindowRect")
	procWinGetWindowThreadProcID   = winUser32.NewProc("GetWindowThreadProcessId")
	procWinGetClassNameW           = winUser32.NewProc("GetClassNameW")
	procWinSetWinEventHook         = winUser32.NewProc("SetWinEventHook")
	procWinUnhookWinEvent          = winUser32.NewProc("UnhookWinEvent")
	procWinDwmGetWindowAttribute   = winDwmapi.NewProc("DwmGetWindowAttribute")
	procWinGetCurrentProcessId     = winKernel32.NewProc("GetCurrentProcessId")
)

const (
	winGWLExStyle        = -20
	winWSExTopmost       = 0x00000008
	winHWNDTopmost       = ^uintptr(0)     // (HWND)-1
	winHWNDNoTopmost     = ^uintptr(0) - 1 // (HWND)-2
	winSWPNoSize         = 0x0001
	winSWPNoMove         = 0x0002
	winSWPNoActivate     = 0x0010
	winSWPNoOwnerZOrder  = 0x0200
	winSWShowNoActivate  = 4
	winGWHWNDPrev        = 3
	winDWMCloaked        = 14
	winEventForeground   = 0x0003
	winEventOutOfContext = 0x0000
	winEventSkipOwnProc  = 0x0002
)

type winRect struct {
	Left, Top, Right, Bottom int32
}

func rectsIntersect(a, b winRect) bool {
	if a.Right <= a.Left || a.Bottom <= a.Top || b.Right <= b.Left || b.Bottom <= b.Top {
		return false
	}
	return a.Left < b.Right && a.Right > b.Left && a.Top < b.Bottom && a.Bottom > b.Top
}

func shouldIgnoreOccluderClass(cls string) bool {
	switch cls {
	case "#32768", // 标准 Win32 弹出菜单 / 右键菜单
		"tooltips_class32", // 系统悬浮提示
		"SysShadow",        // 菜单阴影层
		"IME",              // 输入法窗口
		"MSCTFIME UI",      // 微软/第三方输入法候选框
		"Shell_TrayWnd",    // 主任务栏
		"Shell_SecondaryTrayWnd",
		"NotifyIconOverflowWindow":
		return true
	default:
		return false
	}
}

func winIsWindow(hwnd uintptr) bool {
	if hwnd == 0 {
		return false
	}
	r, _, _ := procWinIsWindow.Call(hwnd)
	return r != 0
}

func winIsWindowVisible(hwnd uintptr) bool {
	r, _, _ := procWinIsWindowVisible.Call(hwnd)
	return r != 0
}

func winIsIconic(hwnd uintptr) bool {
	r, _, _ := procWinIsIconic.Call(hwnd)
	return r != 0
}

func winHasTopmostStyle(hwnd uintptr) bool {
	idx := int32(winGWLExStyle)
	ex, _, _ := procWinGetWindowLongPtrW.Call(hwnd, uintptr(idx))
	return ex&winWSExTopmost != 0
}

func winWindowRect(hwnd uintptr) (winRect, bool) {
	var r winRect
	ok, _, _ := procWinGetWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&r)))
	return r, ok != 0
}

func winWindowPID(hwnd uintptr) uint32 {
	var pid uint32
	procWinGetWindowThreadProcID.Call(hwnd, uintptr(unsafe.Pointer(&pid)))
	return pid
}

func winWindowClassName(hwnd uintptr) string {
	var buf [128]uint16
	n, _, _ := procWinGetClassNameW.Call(hwnd, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	if n == 0 {
		return ""
	}
	return syscall.UTF16ToString(buf[:n])
}

func winIsCloaked(hwnd uintptr) bool {
	var cloaked uint32
	hr, _, _ := procWinDwmGetWindowAttribute.Call(hwnd, winDWMCloaked, uintptr(unsafe.Pointer(&cloaked)), unsafe.Sizeof(cloaked))
	return hr == 0 && cloaked != 0
}

func currentProcessID() uint32 {
	pid, _, _ := procWinGetCurrentProcessId.Call()
	return uint32(pid)
}

// findOccludingWindowAbove 检查 Z 序中位于 widgetHwnd 上方、真实可见且区域重叠的其他进程窗口。
// 返回第一个遮挡窗口句柄；若挂件已经处于最上层无遮挡则返回 0。
func findOccludingWindowAbove(widgetHwnd uintptr, selfPID uint32) uintptr {
	wr, ok := winWindowRect(widgetHwnd)
	if !ok || wr.Right <= wr.Left || wr.Bottom <= wr.Top {
		return 0
	}

	cur, _, _ := procWinGetWindow.Call(widgetHwnd, winGWHWNDPrev)
	for steps := 0; cur != 0 && steps < 512; steps++ {
		if winIsWindowVisible(cur) && winWindowPID(cur) != selfPID && !winIsCloaked(cur) {
			if cr, ok := winWindowRect(cur); ok && rectsIntersect(wr, cr) {
				if !shouldIgnoreOccluderClass(winWindowClassName(cur)) {
					return cur
				}
			}
		}
		cur, _, _ = procWinGetWindow.Call(cur, winGWHWNDPrev)
	}
	return 0
}

// widgetTopmostGuard 在 Windows 上守护桌面挂件的置顶 Z 序：
// 1. 监听全局前台窗口切换（EVENT_SYSTEM_FOREGROUND），当用户点击其他全屏应用时第一时间无焦点抢占式重申置顶；
// 2. 配合轻量级只读 Z 序巡检，捕获“当前已激活应用按 F11/点全屏按钮”或 Win+D 导致的置顶被压低情况；
// 3. 当挂件已经无遮挡时零 SetWindowPos 调用、零闪烁；遇到更高权限/系统 Band（如管理员窗口/开始菜单）时自动退避避免反复抖动。
type widgetTopmostGuard struct {
	mu           sync.Mutex
	stopCh       chan struct{}
	followup     *time.Timer
	selfPID      uint32
	hookHandle   uintptr // 仅在主 UI 线程读写
	unbeatable   uintptr // 仅在主 UI 线程读写
	activeHwnd   atomic.Uintptr
	activeGen    atomic.Uint64
}

var (
	activeTopmostGuardMu sync.RWMutex
	activeTopmostGuard   *widgetTopmostGuard

	winEventCallbackOnce sync.Once
	winEventCallbackPtr  uintptr
)

func getWinEventCallback() uintptr {
	winEventCallbackOnce.Do(func() {
		winEventCallbackPtr = syscall.NewCallback(func(hook, event, fgHwnd, idObject, idChild, idEventThread, dwmsEventTime uintptr) uintptr {
			activeTopmostGuardMu.RLock()
			g := activeTopmostGuard
			activeTopmostGuardMu.RUnlock()
			if g != nil {
				g.onForegroundChangedMainThread()
			}
			return 0
		})
	})
	return winEventCallbackPtr
}

func newWidgetTopmostGuard() *widgetTopmostGuard {
	return &widgetTopmostGuard{
		selfPID: currentProcessID(),
	}
}

func (g *widgetTopmostGuard) Start(win *mygo.Window) {
	if win == nil {
		return
	}
	hwnd := win.NativeHandle()
	if hwnd == 0 {
		return
	}

	g.mu.Lock()
	if g.stopCh != nil {
		close(g.stopCh)
		g.stopCh = nil
	}
	if g.followup != nil {
		g.followup.Stop()
		g.followup = nil
	}
	stopCh := make(chan struct{})
	g.stopCh = stopCh
	gen := g.activeGen.Add(1)
	g.activeHwnd.Store(hwnd)
	g.mu.Unlock()

	activeTopmostGuardMu.Lock()
	activeTopmostGuard = g
	activeTopmostGuardMu.Unlock()

	mygo.RunOnMain(func() {
		if g.activeGen.Load() != gen {
			return
		}
		g.unbeatable = 0
		if g.hookHandle == 0 {
			cb := getWinEventCallback()
			h, _, _ := procWinSetWinEventHook.Call(
				winEventForeground,
				winEventForeground,
				0,
				cb,
				0,
				0,
				winEventOutOfContext|winEventSkipOwnProc,
			)
			g.hookHandle = h
		}
		g.enforceOnMainThread(hwnd, true)
	})

	// 首次常驻桌面后，旧全屏主窗口销毁以及 DWM 首帧 uncloak 都是异步完成的，延迟补齐两次检查
	g.scheduleDelayedCheck(gen, hwnd, 80*time.Millisecond, true)
	g.scheduleDelayedCheck(gen, hwnd, 260*time.Millisecond, true)

	// 轻量级 Z 序巡检：捕获已聚焦应用原地进入全屏（例如 F11 或播放器全屏）
	go func() {
		ticker := time.NewTicker(350 * time.Millisecond)
		defer ticker.Stop()
		for {
			select {
			case <-stopCh:
				return
			case <-ticker.C:
				if g.activeGen.Load() != gen || g.activeHwnd.Load() != hwnd {
					return
				}
				mygo.RunOnMain(func() {
					if g.activeGen.Load() != gen || g.activeHwnd.Load() != hwnd {
						return
					}
					g.enforceOnMainThread(hwnd, false)
				})
			}
		}
	}()
}

func (g *widgetTopmostGuard) Reinforce(win *mygo.Window) {
	if win == nil {
		return
	}
	hwnd := win.NativeHandle()
	if hwnd == 0 {
		return
	}
	gen := g.activeGen.Load()
	if g.activeHwnd.Load() != hwnd {
		return
	}
	mygo.RunOnMain(func() {
		if g.activeGen.Load() != gen || g.activeHwnd.Load() != hwnd {
			return
		}
		g.enforceOnMainThread(hwnd, true)
	})
	g.scheduleDelayedCheck(gen, hwnd, 90*time.Millisecond, true)
}

func (g *widgetTopmostGuard) Stop() {
	g.mu.Lock()
	if g.stopCh != nil {
		close(g.stopCh)
		g.stopCh = nil
	}
	if g.followup != nil {
		g.followup.Stop()
		g.followup = nil
	}
	g.activeGen.Add(1)
	g.activeHwnd.Store(0)
	g.mu.Unlock()

	activeTopmostGuardMu.Lock()
	if activeTopmostGuard == g {
		activeTopmostGuard = nil
	}
	activeTopmostGuardMu.Unlock()

	mygo.RunOnMain(func() {
		g.unbeatable = 0
		if g.hookHandle != 0 {
			procWinUnhookWinEvent.Call(g.hookHandle)
			g.hookHandle = 0
		}
	})
}

func (g *widgetTopmostGuard) onForegroundChangedMainThread() {
	hwnd := g.activeHwnd.Load()
	gen := g.activeGen.Load()
	if hwnd == 0 {
		return
	}
	g.unbeatable = 0
	g.enforceOnMainThread(hwnd, true)

	// Windows 全屏窗口激活后的 Shell 全屏提权（rude app）可能滞后几十毫秒，补一次防抖检查
	g.mu.Lock()
	if g.activeGen.Load() == gen && g.activeHwnd.Load() == hwnd {
		if g.followup != nil {
			g.followup.Stop()
		}
		g.followup = time.AfterFunc(80*time.Millisecond, func() {
			if g.activeGen.Load() != gen || g.activeHwnd.Load() != hwnd {
				return
			}
			mygo.RunOnMain(func() {
				if g.activeGen.Load() != gen || g.activeHwnd.Load() != hwnd {
					return
				}
				g.enforceOnMainThread(hwnd, false)
			})
		})
	}
	g.mu.Unlock()
}

func (g *widgetTopmostGuard) scheduleDelayedCheck(gen uint64, hwnd uintptr, delay time.Duration, force bool) {
	time.AfterFunc(delay, func() {
		if g.activeGen.Load() != gen || g.activeHwnd.Load() != hwnd {
			return
		}
		mygo.RunOnMain(func() {
			if g.activeGen.Load() != gen || g.activeHwnd.Load() != hwnd {
				return
			}
			g.enforceOnMainThread(hwnd, force)
		})
	})
}

func (g *widgetTopmostGuard) enforceOnMainThread(hwnd uintptr, force bool) {
	if hwnd == 0 || !winIsWindow(hwnd) {
		return
	}
	// 如果挂件意外被最小化（例如 Win+D），静默恢复但不抢占焦点
	if winIsIconic(hwnd) {
		procWinShowWindow.Call(hwnd, winSWShowNoActivate)
	}
	if !winIsWindowVisible(hwnd) {
		return
	}

	hasTopmost := winHasTopmostStyle(hwnd)
	occluder := findOccludingWindowAbove(hwnd, g.selfPID)
	if !force && hasTopmost && occluder == 0 {
		g.unbeatable = 0
		return
	}
	if !force && hasTopmost && occluder != 0 && occluder == g.unbeatable {
		return
	}

	flags := uintptr(winSWPNoMove | winSWPNoSize | winSWPNoActivate | winSWPNoOwnerZOrder)
	procWinSetWindowPos.Call(hwnd, winHWNDTopmost, 0, 0, 0, 0, flags)

	// 某些全屏应用在 Windows 上会获得临时全屏置顶提升，若挂件原本已有 WS_EX_TOPMOST，
	// 单次 HWND_TOPMOST 可能不会越过该全屏窗口，此时通过 NOTOPMOST -> TOPMOST 刷新一次 Z 序。
	stillOccluded := findOccludingWindowAbove(hwnd, g.selfPID)
	if stillOccluded != 0 {
		procWinSetWindowPos.Call(hwnd, winHWNDNoTopmost, 0, 0, 0, 0, flags)
		procWinSetWindowPos.Call(hwnd, winHWNDTopmost, 0, 0, 0, 0, flags)
		stillOccluded = findOccludingWindowAbove(hwnd, g.selfPID)
	}

	if stillOccluded != 0 {
		g.unbeatable = stillOccluded
	} else {
		g.unbeatable = 0
	}
}
