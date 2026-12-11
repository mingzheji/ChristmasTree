//go:build windows

package main

import "testing"

func TestRectsIntersect(t *testing.T) {
	base := winRect{Left: 100, Top: 100, Right: 460, Bottom: 560}

	if !rectsIntersect(base, winRect{Left: 0, Top: 0, Right: 1920, Bottom: 1080}) {
		t.Fatal("fullscreen rect should intersect widget rect")
	}
	if !rectsIntersect(base, winRect{Left: 459, Top: 559, Right: 600, Bottom: 700}) {
		t.Fatal("overlapping corner should intersect")
	}
	if rectsIntersect(base, winRect{Left: 460, Top: 100, Right: 800, Bottom: 560}) {
		t.Fatal("touching edge without overlap should not intersect")
	}
	if rectsIntersect(base, winRect{Left: 0, Top: 0, Right: 50, Bottom: 50}) {
		t.Fatal("disjoint rects should not intersect")
	}
	if rectsIntersect(base, winRect{Left: 200, Top: 200, Right: 200, Bottom: 300}) {
		t.Fatal("zero-width rect should not intersect")
	}
}

func TestShouldIgnoreOccluderClass(t *testing.T) {
	ignored := []string{
		"#32768",
		"tooltips_class32",
		"SysShadow",
		"IME",
		"MSCTFIME UI",
		"Shell_TrayWnd",
		"Shell_SecondaryTrayWnd",
		"NotifyIconOverflowWindow",
	}
	for _, cls := range ignored {
		if !shouldIgnoreOccluderClass(cls) {
			t.Errorf("expected class %q to be ignored", cls)
		}
	}

	activeApps := []string{
		"Chrome_WidgetWin_1",
		"MozillaWindowClass",
		"ApplicationFrameWindow",
		"CabinetWClass",
		"PPTFrameClass",
		"UnityWndClass",
	}
	for _, cls := range activeApps {
		if shouldIgnoreOccluderClass(cls) {
			t.Errorf("expected app class %q NOT to be ignored", cls)
		}
	}
}

func TestTopmostGuardNilWindowSafe(t *testing.T) {
	g := newWidgetTopmostGuard()
	g.Start(nil)
	g.Reinforce(nil)
	// Stop without active hook/UI loop should not panic when no hook was installed
	g.mu.Lock()
	if g.stopCh != nil {
		t.Fatal("expected stopCh to remain nil after Start(nil)")
	}
	g.mu.Unlock()
}
