//go:build !windows

package main

import "github.com/egoist/mygo"

type widgetTopmostGuard struct{}

func newWidgetTopmostGuard() *widgetTopmostGuard {
	return &widgetTopmostGuard{}
}

func (g *widgetTopmostGuard) Start(win *mygo.Window) {
	if win != nil {
		win.SetAlwaysOnTop(true)
	}
}

func (g *widgetTopmostGuard) Reinforce(win *mygo.Window) {
	if win != nil {
		win.SetAlwaysOnTop(true)
	}
}

func (g *widgetTopmostGuard) Stop() {}
