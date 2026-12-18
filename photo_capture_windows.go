//go:build windows

package main

import (
	"bytes"
	"errors"
	"image"
	"image/png"
	"syscall"
	"unsafe"

	"github.com/egoist/mygo"
)

var (
	winGdi32 = syscall.NewLazyDLL("gdi32.dll")

	procWinGetClientRect      = winUser32.NewProc("GetClientRect")
	procWinClientToScreen     = winUser32.NewProc("ClientToScreen")
	procWinGetDC              = winUser32.NewProc("GetDC")
	procWinReleaseDC          = winUser32.NewProc("ReleaseDC")
	procWinPrintWindow        = winUser32.NewProc("PrintWindow")
	procWinCreateCompatibleDC = winGdi32.NewProc("CreateCompatibleDC")
	procWinCreateDIBSection   = winGdi32.NewProc("CreateDIBSection")
	procWinSelectObject       = winGdi32.NewProc("SelectObject")
	procWinDeleteObject       = winGdi32.NewProc("DeleteObject")
	procWinDeleteDC           = winGdi32.NewProc("DeleteDC")
)

const winPWRenderFullContent = 0x00000002

type winBitmapInfoHeader struct {
	Size          uint32
	Width, Height int32
	Planes        uint16
	BitCount      uint16
	Compression   uint32
	SizeImage     uint32
	XPelsPerMeter int32
	YPelsPerMeter int32
	ClrUsed       uint32
	ClrImportant  uint32
}

func captureWindowPNG(win *mygo.Window) ([]byte, error) {
	if img, err := printWindowPixels(win.NativeHandle()); err == nil {
		var buf bytes.Buffer
		enc := png.Encoder{CompressionLevel: png.BestSpeed}
		if err := enc.Encode(&buf, img); err == nil {
			return buf.Bytes(), nil
		}
	}
	return win.CapturePage()
}

func printWindowPixels(hwnd uintptr) (*image.RGBA, error) {
	if !winIsWindow(hwnd) {
		return nil, errors.New("no window to capture")
	}
	var bounds, client winRect
	var origin struct{ X, Y int32 }
	procWinGetWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&bounds)))
	procWinGetClientRect.Call(hwnd, uintptr(unsafe.Pointer(&client)))
	procWinClientToScreen.Call(hwnd, uintptr(unsafe.Pointer(&origin)))
	w, h := int(bounds.Right-bounds.Left), int(bounds.Bottom-bounds.Top)
	cw, ch := int(client.Right), int(client.Bottom)
	x0, y0 := int(origin.X-bounds.Left), int(origin.Y-bounds.Top)
	if cw <= 0 || ch <= 0 || x0 < 0 || y0 < 0 || x0+cw > w || y0+ch > h {
		return nil, errors.New("window has no content to capture")
	}

	dc, _, _ := procWinGetDC.Call(hwnd)
	if dc == 0 {
		return nil, errors.New("GetDC failed")
	}
	defer procWinReleaseDC.Call(hwnd, dc)
	mem, _, _ := procWinCreateCompatibleDC.Call(dc)
	if mem == 0 {
		return nil, errors.New("CreateCompatibleDC failed")
	}
	defer procWinDeleteDC.Call(mem)
	header := winBitmapInfoHeader{Size: 40, Width: int32(w), Height: -int32(h), Planes: 1, BitCount: 32}
	var bits unsafe.Pointer
	bitmap, _, _ := procWinCreateDIBSection.Call(mem, uintptr(unsafe.Pointer(&header)), 0, uintptr(unsafe.Pointer(&bits)), 0, 0)
	if bitmap == 0 || bits == nil {
		return nil, errors.New("CreateDIBSection failed")
	}
	defer procWinDeleteObject.Call(bitmap)
	previous, _, _ := procWinSelectObject.Call(mem, bitmap)
	printed, _, _ := procWinPrintWindow.Call(hwnd, mem, winPWRenderFullContent)
	procWinSelectObject.Call(mem, previous)
	if printed == 0 {
		return nil, errors.New("PrintWindow failed")
	}

	src := unsafe.Slice((*byte)(bits), w*h*4)
	img := image.NewRGBA(image.Rect(0, 0, cw, ch))
	lit := false
	for y := 0; y < ch; y++ {
		row := src[((y+y0)*w+x0)*4:][:cw*4]
		out := img.Pix[y*img.Stride:][:cw*4]
		for i := 0; i < len(row); i += 4 {
			out[i], out[i+1], out[i+2], out[i+3] = row[i+2], row[i+1], row[i], 255
			lit = lit || row[i]|row[i+1]|row[i+2] != 0
		}
	}
	if !lit {
		return nil, errors.New("window content could not be read")
	}
	return img, nil
}
