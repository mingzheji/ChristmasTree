//go:build !windows

package main

import "github.com/egoist/mygo"

func captureWindowPNG(win *mygo.Window) ([]byte, error) {
	return win.CapturePage()
}
