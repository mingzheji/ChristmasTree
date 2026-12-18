package main

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	_ "image/gif"
	"image/jpeg"
	_ "image/png"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo/ui"
	_ "golang.org/x/image/bmp"
	_ "golang.org/x/image/webp"
)

const (
	maxTreePhotos    = 24
	photoStoreSide   = 1600
	photoCardSide    = 512
	photoCorner      = 0.045
	photoMaxFileSize = 80 << 20
	photoMaxPixels   = 100_000_000
)

var errPhotoSize = errors.New("photo is empty or too large")

type treePhoto struct {
	id   string
	data []byte
	card *ui.Bitmap
	w, h int
}

type photoLibrary struct {
	mu       sync.Mutex
	dir      string
	photos   []*treePhoto
	rev      atomic.Uint64
	seq      int
	onChange func()

	fullOf      *treePhoto
	full        *ui.Bitmap
	fullLoading *treePhoto
}

type photoImport struct {
	added, unreadable, overflow int
}

func (r photoImport) message() string {
	var parts []string
	if r.added > 0 {
		parts = append(parts, fmt.Sprintf("已挂上 %d 张照片", r.added))
	}
	if r.overflow > 0 {
		parts = append(parts, fmt.Sprintf("树上最多挂 %d 张，%d 张没有挂上", maxTreePhotos, r.overflow))
	}
	if r.unreadable > 0 {
		parts = append(parts, fmt.Sprintf("%d 个文件不是能识别的图片", r.unreadable))
	}
	if len(parts) == 0 {
		return "没有可以挂上的照片"
	}
	return strings.Join(parts, "，")
}

func newPhotoLibrary() *photoLibrary {
	return &photoLibrary{}
}

func (l *photoLibrary) revision() uint64 {
	return l.rev.Load()
}

func (l *photoLibrary) list() []*treePhoto {
	l.mu.Lock()
	defer l.mu.Unlock()
	return slices.Clone(l.photos)
}

func (l *photoLibrary) count() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return len(l.photos)
}

func (l *photoLibrary) changed() {
	l.rev.Add(1)
	l.mu.Lock()
	notify := l.onChange
	l.mu.Unlock()
	if notify != nil {
		notify()
	}
}

func (l *photoLibrary) hang(ph *treePhoto) bool {
	l.mu.Lock()
	if len(l.photos) >= maxTreePhotos {
		l.mu.Unlock()
		return false
	}
	l.photos = append(l.photos, ph)
	l.mu.Unlock()
	l.changed()
	return true
}

func (l *photoLibrary) load(dir string) {
	l.mu.Lock()
	l.dir = dir
	l.mu.Unlock()
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".jpg") {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			continue
		}
		picture, err := jpeg.Decode(bytes.NewReader(data))
		if err != nil {
			continue
		}
		if !l.hang(newTreePhoto(e.Name(), data, picture)) {
			return
		}
	}
}

func (l *photoLibrary) add(paths []string) photoImport {
	var res photoImport
	for _, path := range paths {
		if l.count() >= maxTreePhotos {
			res.overflow++
			continue
		}
		ph, err := l.importFile(path)
		switch {
		case err != nil:
			res.unreadable++
		case l.hang(ph):
			res.added++
		default:
			l.deleteFile(ph)
			res.overflow++
		}
	}
	return res
}

func (l *photoLibrary) importFile(path string) (*treePhoto, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Size() > photoMaxFileSize {
		return nil, errPhotoSize
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	picture, err := preparePhoto(raw)
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, picture, &jpeg.Options{Quality: 88}); err != nil {
		return nil, err
	}
	l.mu.Lock()
	l.seq++
	id := fmt.Sprintf("%013d-%03d.jpg", time.Now().UnixMilli(), l.seq)
	dir := l.dir
	l.mu.Unlock()
	if dir != "" {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, err
		}
		if err := os.WriteFile(filepath.Join(dir, id), buf.Bytes(), 0o644); err != nil {
			return nil, err
		}
	}
	return newTreePhoto(id, buf.Bytes(), picture), nil
}

func (l *photoLibrary) deleteFile(ph *treePhoto) {
	l.mu.Lock()
	dir := l.dir
	l.mu.Unlock()
	if dir != "" {
		_ = os.Remove(filepath.Join(dir, ph.id))
	}
}

func (l *photoLibrary) remove(ph *treePhoto) bool {
	l.mu.Lock()
	i := slices.Index(l.photos, ph)
	if i < 0 {
		l.mu.Unlock()
		return false
	}
	l.photos = slices.Delete(l.photos, i, i+1)
	if l.fullOf == ph {
		l.fullOf, l.full = nil, nil
	}
	l.mu.Unlock()
	l.deleteFile(ph)
	l.changed()
	return true
}

func (l *photoLibrary) fullBitmap(ph *treePhoto, load bool, ready func()) *ui.Bitmap {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.fullOf == ph {
		return l.full
	}
	if load && l.fullLoading != ph {
		l.fullLoading = ph
		go func() {
			bmp, _ := ui.DecodeBitmap(ph.data)
			l.mu.Lock()
			current := l.fullLoading == ph
			if current {
				l.fullLoading, l.fullOf, l.full = nil, ph, bmp
			}
			l.mu.Unlock()
			if current && ready != nil {
				ready()
			}
		}()
	}
	return nil
}

func newTreePhoto(id string, data []byte, picture image.Image) *treePhoto {
	b := picture.Bounds()
	return &treePhoto{id: id, data: data, card: ui.NewBitmap(photoCardImage(picture)), w: b.Dx(), h: b.Dy()}
}

func photoCardAspect(w, h int) float64 {
	return clampFloat(float64(w)/float64(max(1, h)), photoMinAspect, photoMaxAspect)
}

func photoCardImage(picture image.Image) *image.RGBA {
	b := picture.Bounds()
	w, h := b.Dx(), b.Dy()
	cw, ch := w, h
	if aspect := photoCardAspect(w, h); float64(w) > float64(h)*aspect {
		cw = max(1, int(math.Round(float64(h)*aspect)))
	} else {
		ch = max(1, int(math.Round(float64(w)/aspect)))
	}
	x0, y0 := b.Min.X+(w-cw)/2, b.Min.Y+(h-ch)/2
	card := shrinkToRGBA(picture, image.Rect(x0, y0, x0+cw, y0+ch), photoCardSide)
	radius := photoCorner * float64(max(card.Rect.Dx(), card.Rect.Dy()))
	cw, ch = card.Rect.Dx(), card.Rect.Dy()
	for y := 0; y < min(int(math.Ceil(radius)), ch/2); y++ {
		for x := 0; x < min(int(math.Ceil(radius)), cw/2); x++ {
			cover := clampFloat(radius+0.5-math.Hypot(radius-float64(x)-0.5, radius-float64(y)-0.5), 0, 1)
			for _, at := range [4][2]int{{x, y}, {cw - 1 - x, y}, {x, ch - 1 - y}, {cw - 1 - x, ch - 1 - y}} {
				px := card.Pix[card.PixOffset(at[0], at[1]):][:4]
				for i := range px {
					px[i] = uint8(float64(px[i])*cover + 0.5)
				}
			}
		}
	}
	return card
}

func preparePhoto(raw []byte) (*image.RGBA, error) {
	cfg, _, err := image.DecodeConfig(bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	if cfg.Width < 1 || cfg.Height < 1 || int64(cfg.Width)*int64(cfg.Height) > photoMaxPixels {
		return nil, errPhotoSize
	}
	picture, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	out := shrinkToRGBA(picture, picture.Bounds(), photoStoreSide)
	if o := jpegOrientation(raw); o > 1 {
		out = orientRGBA(out, o)
	}
	return out, nil
}

func shrinkToRGBA(src image.Image, b image.Rectangle, maxSide int) *image.RGBA {
	sw, sh := b.Dx(), b.Dy()
	dw, dh := sw, sh
	if sw > maxSide || sh > maxSide {
		if sw >= sh {
			dw, dh = maxSide, max(1, sh*maxSide/sw)
		} else {
			dw, dh = max(1, sw*maxSide/sh), maxSide
		}
	}
	dst := image.NewRGBA(image.Rect(0, 0, dw, dh))
	const band = 24
	strip := image.NewRGBA(image.Rect(0, 0, sw, band*sh/dh+2))
	white := image.NewUniform(color.White)
	for y0 := 0; y0 < dh; y0 += band {
		y1 := min(dh, y0+band)
		top, bottom := y0*sh/dh, y1*sh/dh
		part := strip.SubImage(image.Rect(0, 0, sw, bottom-top)).(*image.RGBA)
		draw.Draw(part, part.Bounds(), white, image.Point{}, draw.Src)
		draw.Draw(part, part.Bounds(), src, image.Pt(b.Min.X, b.Min.Y+top), draw.Over)
		for y := y0; y < y1; y++ {
			r0, r1 := y*sh/dh-top, (y+1)*sh/dh-top
			for x := 0; x < dw; x++ {
				c0, c1 := x*sw/dw, (x+1)*sw/dw
				var r, g, bl uint32
				for yy := r0; yy < r1; yy++ {
					row := part.Pix[yy*part.Stride+c0*4 : yy*part.Stride+c1*4]
					for i := 0; i < len(row); i += 4 {
						r += uint32(row[i])
						g += uint32(row[i+1])
						bl += uint32(row[i+2])
					}
				}
				n := uint32((r1 - r0) * (c1 - c0))
				o := dst.PixOffset(x, y)
				dst.Pix[o], dst.Pix[o+1], dst.Pix[o+2], dst.Pix[o+3] = uint8((r+n/2)/n), uint8((g+n/2)/n), uint8((bl+n/2)/n), 255
			}
		}
	}
	return dst
}

func jpegOrientation(raw []byte) int {
	if len(raw) < 4 || raw[0] != 0xff || raw[1] != 0xd8 {
		return 0
	}
	for i := 2; i+4 <= len(raw); {
		if raw[i] != 0xff {
			return 0
		}
		marker, size := raw[i+1], int(binary.BigEndian.Uint16(raw[i+2:]))
		if marker == 0xda || size < 2 || i+2+size > len(raw) {
			return 0
		}
		seg := raw[i+4 : i+2+size]
		if marker == 0xe1 && len(seg) > 14 && string(seg[:6]) == "Exif\x00\x00" {
			return tiffOrientation(seg[6:])
		}
		i += 2 + size
	}
	return 0
}

func tiffOrientation(t []byte) int {
	var bo binary.ByteOrder
	switch string(t[:2]) {
	case "II":
		bo = binary.LittleEndian
	case "MM":
		bo = binary.BigEndian
	default:
		return 0
	}
	ifd := int(bo.Uint32(t[4:]))
	if ifd < 8 || ifd+2 > len(t) {
		return 0
	}
	n := int(bo.Uint16(t[ifd:]))
	for e := ifd + 2; e+12 <= len(t) && n > 0; e, n = e+12, n-1 {
		if bo.Uint16(t[e:]) == 0x0112 && bo.Uint16(t[e+2:]) == 3 {
			if o := int(bo.Uint16(t[e+8:])); o >= 1 && o <= 8 {
				return o
			}
			return 0
		}
	}
	return 0
}

func orientRGBA(src *image.RGBA, o int) *image.RGBA {
	w, h := src.Bounds().Dx(), src.Bounds().Dy()
	dw, dh := w, h
	if o >= 5 {
		dw, dh = h, w
	}
	dst := image.NewRGBA(image.Rect(0, 0, dw, dh))
	for y := 0; y < dh; y++ {
		for x := 0; x < dw; x++ {
			sx, sy := x, y
			switch o {
			case 2:
				sx, sy = w-1-x, y
			case 3:
				sx, sy = w-1-x, h-1-y
			case 4:
				sx, sy = x, h-1-y
			case 5:
				sx, sy = y, x
			case 6:
				sx, sy = y, h-1-x
			case 7:
				sx, sy = w-1-y, h-1-x
			case 8:
				sx, sy = w-1-y, x
			}
			copy(dst.Pix[dst.PixOffset(x, y):][:4], src.Pix[src.PixOffset(sx, sy):][:4])
		}
	}
	return dst
}
