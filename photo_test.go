package main

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

var (
	testMagenta = color.RGBA{232, 28, 204, 255}
	testLime    = color.RGBA{96, 236, 24, 255}
)

func writeTestPNG(t *testing.T, dir, name string, w, h int, fill color.RGBA) string {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for i := 0; i < len(img.Pix); i += 4 {
		img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = fill.R, fill.G, fill.B, 255
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func writeTurnedJPEG(t *testing.T, dir, name string, orientation byte) string {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 400, 200))
	for y := 0; y < 200; y++ {
		for x := 0; x < 400; x++ {
			c := color.RGBA{220, 30, 30, 255}
			if x >= 200 {
				c = color.RGBA{30, 30, 220, 255}
			}
			img.SetRGBA(x, y, c)
		}
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 95}); err != nil {
		t.Fatal(err)
	}
	exif := []byte{0xff, 0xe1, 0, 34, 'E', 'x', 'i', 'f', 0, 0, 'M', 'M', 0, 42, 0, 0, 0, 8, 0, 1, 0x01, 0x12, 0, 3, 0, 0, 0, 1, 0, orientation, 0, 0, 0, 0, 0, 0}
	raw := append(append(append([]byte{}, buf.Bytes()[:2]...), exif...), buf.Bytes()[2:]...)
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, raw, 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func countNear(img *image.RGBA, want color.RGBA) (n int, box image.Rectangle) {
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			c := img.RGBAAt(x, y)
			if absInt(int(c.R)-int(want.R)) < 40 && absInt(int(c.G)-int(want.G)) < 40 && absInt(int(c.B)-int(want.B)) < 40 {
				n++
				box = box.Union(image.Rect(x, y, x+1, y+1))
			}
		}
	}
	return n, box
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func settlePhotos(scene *treeScene, tr *ui.Tester, frames int) {
	cosY, sinY := math.Cos(scene.rotY), math.Sin(scene.rotY)
	cosX, sinX := math.Cos(scene.viewTilt), math.Sin(scene.viewTilt)
	for i := 0; i < frames; i++ {
		scene.updatePhotoCards(1.0/60, 1, cosY, sinY, cosX, sinX, scene.width/2, scene.height/2, min(scene.width, scene.height))
	}
	if tr != nil {
		tr.Frame()
	}
}

func facePhoto(scene *treeScene, tr *ui.Tester, ph *treePhoto) *photoCard {
	for i := range scene.photoCards {
		if c := &scene.photoCards[i]; c.photo == ph {
			scene.rotSpeed = 0
			scene.rotY = -math.Pi/2 - (c.slotA + c.yaw)
			settlePhotos(scene, tr, 1)
			return c
		}
	}
	return nil
}

func TestPhotoLibraryImportsShrinksAndPersists(t *testing.T) {
	src, store := t.TempDir(), filepath.Join(t.TempDir(), "photos")
	big := writeTestPNG(t, src, "big.png", 3000, 2000, testMagenta)
	turned := writeTurnedJPEG(t, src, "turned.jpg", 6)
	notes := filepath.Join(src, "notes.txt")
	if err := os.WriteFile(notes, []byte("not a picture"), 0o644); err != nil {
		t.Fatal(err)
	}

	lib := newPhotoLibrary()
	changes := 0
	lib.onChange = func() { changes++ }
	lib.load(store)
	res := lib.add([]string{big, notes, turned, src})
	if res.added != 2 || res.unreadable != 2 || res.overflow != 0 {
		t.Fatalf("expected two photos hung and two files refused, got %+v", res)
	}
	if msg := res.message(); !strings.Contains(msg, "已挂上 2 张照片") || !strings.Contains(msg, "2 个文件不是能识别的图片") {
		t.Fatalf("the import message does not say what happened: %q", msg)
	}
	photos := lib.list()
	if len(photos) != 2 || changes != 2 || lib.revision() != 2 {
		t.Fatalf("expected 2 photos and 2 change notices, got %d photos, %d notices, revision %d", len(photos), changes, lib.revision())
	}

	if photos[0].w != photoStoreSide || photos[0].h != photoStoreSide*2000/3000 {
		t.Fatalf("a 3000x2000 photo should be stored %d wide with its shape kept, got %dx%d", photoStoreSide, photos[0].w, photos[0].h)
	}
	if tw, th := photos[0].card.Size(); tw != photoCardSide || th != photoCardSide*2000/3000 {
		t.Fatalf("the card bitmap should be %d wide, got %dx%d", photoCardSide, tw, th)
	}
	card := photoCardImage(image.NewRGBA(image.Rect(0, 0, 900, 600)))
	if card.Rect.Dx() != photoCardSide || card.Rect.Dy() != photoCardSide*600/900 {
		t.Fatalf("a 3:2 photo should keep its shape as a card, got %v", card.Rect)
	}
	wide, tall := photoCardImage(image.NewRGBA(image.Rect(0, 0, 2400, 600))), photoCardImage(image.NewRGBA(image.Rect(40, 10, 340, 1210)))
	if wide.Rect.Dx() != photoCardSide || absInt(wide.Rect.Dy()-288) > 1 || absInt(tall.Rect.Dx()-288) > 1 || tall.Rect.Dy() != photoCardSide {
		t.Fatalf("a panorama and a tall strip should be cropped to 16:9 cards, got %v and %v", wide.Rect, tall.Rect)
	}
	white := image.NewRGBA(image.Rect(0, 0, 400, 300))
	for i := range white.Pix {
		white.Pix[i] = 255
	}
	lit := photoCardImage(white)
	for _, at := range []image.Point{{0, 0}, {399, 0}, {0, 299}, {399, 299}} {
		if a := lit.RGBAAt(at.X, at.Y).A; a != 0 {
			t.Fatalf("the card's corner at %v should be cut round, its alpha is %d", at, a)
		}
	}
	for _, at := range []image.Point{{200, 0}, {0, 150}, {399, 150}, {200, 299}, {30, 30}, {200, 150}} {
		if c := lit.RGBAAt(at.X, at.Y); c != (color.RGBA{255, 255, 255, 255}) {
			t.Fatalf("only the corners of a card are cut, but %v is %v", at, c)
		}
	}

	stored, err := jpeg.Decode(bytes.NewReader(photos[0].data))
	if err != nil || stored.Bounds().Dx() != photoStoreSide {
		t.Fatalf("the stored photo is not a %d wide JPEG: %v", photoStoreSide, err)
	}
	if r, g, b, _ := stored.At(800, 500).RGBA(); absInt(int(r>>8)-232) > 12 || absInt(int(g>>8)-28) > 12 || absInt(int(b>>8)-204) > 12 {
		t.Fatalf("the stored photo lost its colour: %d %d %d", r>>8, g>>8, b>>8)
	}

	if photos[1].w != 200 || photos[1].h != 400 {
		t.Fatalf("a 400x200 photo taken sideways should be stored upright as 200x400, got %dx%d", photos[1].w, photos[1].h)
	}
	upright, err := jpeg.Decode(bytes.NewReader(photos[1].data))
	if err != nil {
		t.Fatal(err)
	}
	topR, _, topB, _ := upright.At(100, 40).RGBA()
	botR, _, botB, _ := upright.At(100, 360).RGBA()
	if topR>>8 < 150 || topB>>8 > 90 || botB>>8 < 150 || botR>>8 > 90 {
		t.Fatalf("the sideways photo was not turned upright: top %d/%d bottom %d/%d", topR>>8, topB>>8, botR>>8, botB>>8)
	}

	again := newPhotoLibrary()
	again.load(store)
	reloaded := again.list()
	if len(reloaded) != 2 || reloaded[0].id != photos[0].id || reloaded[1].id != photos[1].id || reloaded[1].h != 400 {
		t.Fatalf("the photos should come back in the same order next launch, got %d", len(reloaded))
	}

	loaded := make(chan struct{}, 4)
	ready := func() { loaded <- struct{}{} }
	if lib.fullBitmap(photos[0], false, ready) != nil || lib.fullBitmap(photos[0], true, ready) != nil {
		t.Fatal("the full picture is decoded in the background, and only when asked for")
	}
	<-loaded
	if full := lib.fullBitmap(photos[0], false, ready); full == nil {
		t.Fatal("the full picture should be ready once its decode finished")
	} else if fw, fh := full.Size(); fw != photoStoreSide || fh != photos[0].h {
		t.Fatalf("the full picture should be the stored %dx%d, got %dx%d", photoStoreSide, photos[0].h, fw, fh)
	}
	if lib.fullBitmap(photos[1], false, ready) != nil || lib.fullBitmap(photos[0], false, ready) == nil {
		t.Fatal("peeking at another photo must not drop or replace the one that is open")
	}

	if !lib.remove(photos[0]) || lib.remove(photos[0]) || lib.count() != 1 {
		t.Fatal("removing a photo should take it off once")
	}
	if _, err := os.Stat(filepath.Join(store, photos[0].id)); !os.IsNotExist(err) {
		t.Fatalf("the removed photo's stored copy should be deleted: %v", err)
	}
	if _, err := os.Stat(big); err != nil {
		t.Fatalf("removing a photo must leave the original file alone: %v", err)
	}

	small := writeTestPNG(t, src, "small.png", 60, 40, testLime)
	many := make([]string, maxTreePhotos+3)
	for i := range many {
		many[i] = small
	}
	res = lib.add(many)
	if lib.count() != maxTreePhotos || res.added != maxTreePhotos-1 || res.overflow != 4 {
		t.Fatalf("the tree should stop at %d photos, got %d with %+v", maxTreePhotos, lib.count(), res)
	}
	if !strings.Contains(res.message(), "树上最多挂 24 张") {
		t.Fatalf("the import message does not mention the limit: %q", res.message())
	}
	if last := lib.list()[maxTreePhotos-1]; last.w != 60 || last.h != 40 {
		t.Fatalf("a small photo must not be enlarged, got %dx%d", last.w, last.h)
	}
}

func TestPhotosHangOnTreeAndOpenOnClick(t *testing.T) {
	src := t.TempDir()
	ctrl := newAppController()
	defer ctrl.sound.StopAll()
	store := filepath.Join(t.TempDir(), "photos")
	ctrl.photos.load(store)
	mv := newMainViewState(ctrl)
	mv.hudOpen = true
	scene := mv.scene
	scene.paused = true
	scene.assembleTime = gatherDoneAt + 2
	tr := ui.NewTester(mv.view, 800, 560)
	if !tr.HasText("照片挂饰  ·  0 张") || !tr.HasText("＋ 添加照片") || !tr.HasText("拍照留念 (P)") {
		t.Fatal("the panel should offer adding photos and taking a snapshot")
	}

	if !tr.DropFiles(120, 200, writeTestPNG(t, src, "a.png", 900, 900, testMagenta), writeTestPNG(t, src, "b.png", 1200, 800, testLime), filepath.Join(src, "missing.png")) {
		t.Fatal("the tree should take image files dropped on it")
	}
	tr.Frame()
	photos := ctrl.photos.list()
	if len(photos) != 2 || !tr.HasText("照片挂饰  ·  2 张") {
		t.Fatalf("expected the two dropped photos on the tree, got %d", len(photos))
	}
	settlePhotos(scene, tr, 70)
	if len(scene.photoCards) != 2 {
		t.Fatalf("expected two cards on the tree, got %d", len(scene.photoCards))
	}

	card := facePhoto(scene, tr, photos[0])
	if card == nil || !card.shown || !card.front || card.facing < 0.9 || card.vis < 0.99 {
		t.Fatalf("the first photo should hang facing the viewer, got %+v", card)
	}
	if card.px < 280 || card.px > 780 || card.py < 40 || card.py > 520 {
		t.Fatalf("the photo hangs outside the window at %.0f,%.0f", card.px, card.py)
	}
	onTree, _ := countNear(tr.Image(), testMagenta)
	if onTree < 800 || onTree > 40000 {
		t.Fatalf("the photo should show as a small card on the tree, %d pixels of it show", onTree)
	}

	scene.rotY += math.Pi
	settlePhotos(scene, tr, 1)
	if hidden, _ := countNear(tr.Image(), testMagenta); card.front || card.alpha > 0.01 || hidden > onTree/20 || scene.photoAt(card.px, card.py) == photos[0] {
		t.Fatalf("a photo on the far side should be hidden behind the tree, %d pixels of it still show", hidden)
	}
	card = facePhoto(scene, tr, photos[0])

	scene.handlePointer(ui.InputEvent{Kind: ui.InputPointerMove, X: float32(card.px), Y: float32(card.py)})
	if scene.hoverPhoto != photos[0] {
		t.Fatal("pointing at a photo should mark it as the one a click opens")
	}
	settlePhotos(scene, tr, 30)
	tr.ClickAt(float32(card.px), float32(card.py))
	if scene.focusPhoto != photos[0] {
		t.Fatal("clicking a photo on the tree should open it")
	}
	settlePhotos(scene, tr, 70)
	if !tr.HasText("1 / 2") || !tr.HasText("关闭 (Esc)") || !tr.HasText("取下这张") || tr.HasText("✦ 星尘梦境") {
		t.Fatal("an opened photo should come with its controls in place of the panel")
	}
	opened, box := countNear(tr.Image(), testMagenta)
	if opened < 12*onTree || opened < 60000 {
		t.Fatalf("the opened photo should fill much of the window, %d pixels show against %d on the tree", opened, onTree)
	}
	if box.Min.X < 60 || box.Max.X > 740 || box.Min.Y < 15 || box.Max.Y > 500 || absInt(box.Min.X+box.Max.X-800) > 6 {
		t.Fatalf("the opened photo should sit centred inside the window, got %v", box)
	}
	for _, at := range []image.Point{{(box.Min.X + box.Max.X) / 2, box.Max.Y + 8}, {box.Max.X + 8, (box.Min.Y + box.Max.Y) / 2}, {(box.Min.X + box.Max.X) / 2, box.Min.Y - 8}} {
		if c := tr.Image().RGBAAt(at.X, at.Y); int(c.R)+int(c.G)+int(c.B) > 300 {
			t.Fatalf("a photo is shown without a frame, but %v beside it is as bright as %v", at, c)
		}
	}
	if w, h := photoBox(120, 1.5); w != 120 || h != 80 {
		t.Fatalf("a photo's card should be the photo itself, got %vx%v", w, h)
	}

	tr.Key(0, ui.KeyRight)
	if scene.focusPhoto != photos[1] {
		t.Fatal("the right arrow should open the next photo")
	}
	settlePhotos(scene, tr, 70)
	if !tr.HasText("2 / 2") {
		t.Fatal("the counter should follow the photo shown")
	}
	if wide, box := countNear(tr.Image(), testLime); wide < 60000 || float64(box.Dx())/float64(box.Dy()) < 1.4 {
		t.Fatalf("the opened landscape photo should keep its shape, got %d pixels in %v", wide, box)
	}
	if err := tr.Click("‹ 上一张"); err != nil || scene.focusPhoto != photos[0] {
		t.Fatalf("the previous button should go back to the first photo: %v", err)
	}

	settlePhotos(scene, tr, 70)
	tr.Key(0, ui.KeyDelete)
	tr.Frame()
	if ctrl.photos.count() != 1 || scene.focusPhoto != photos[1] || len(scene.photoCards) != 1 {
		t.Fatalf("Delete should take the open photo off and show the next, %d left", ctrl.photos.count())
	}
	if _, err := os.Stat(filepath.Join(store, photos[0].id)); !os.IsNotExist(err) {
		t.Fatal("a photo taken off the tree should not come back next launch")
	}
	settlePhotos(scene, tr, 70)
	tr.Key(0, ui.KeyEscape)
	tr.Frame()
	if scene.focusPhoto != nil || tr.HasText("关闭 (Esc)") || !tr.HasText("✦ 星尘梦境") {
		t.Fatal("Escape should close the opened photo and bring the panel back")
	}

	settlePhotos(scene, tr, 70)
	card = facePhoto(scene, tr, photos[1])
	tr.ClickAt(float32(card.px), float32(card.py))
	settlePhotos(scene, tr, 70)
	tr.ClickAt(760, 530)
	if scene.focusPhoto != nil {
		t.Fatal("clicking beside an opened photo should close it")
	}
}

func TestPhotosFollowTheGatherAndTheNebula(t *testing.T) {
	src := t.TempDir()
	ctrl := newAppController()
	defer ctrl.sound.StopAll()
	ctrl.photos.add([]string{writeTestPNG(t, src, "a.png", 300, 300, testMagenta), writeTestPNG(t, src, "b.png", 300, 400, testLime), writeTestPNG(t, src, "c.png", 400, 300, testLime)})
	scene := newTreeScene(false, 0, 0, false, nil)
	scene.photoLib = ctrl.photos
	var tr *ui.Tester
	settlePhotos(scene, tr, 45)
	if len(scene.photoCards) != 3 {
		t.Fatalf("expected three cards, got %d", len(scene.photoCards))
	}
	all := func(ok func(c *photoCard) bool) bool {
		for i := range scene.photoCards {
			if !ok(&scene.photoCards[i]) {
				return false
			}
		}
		return true
	}

	scene.assembleTime = starIgnition - 0.2
	settlePhotos(scene, tr, 1)
	if !all(func(c *photoCard) bool { return !c.shown && c.vis == 0 }) {
		t.Fatal("photos must stay hidden until the star ignites")
	}
	scene.assembleTime = gatherDoneAt + 1
	settlePhotos(scene, tr, 1)
	if !all(func(c *photoCard) bool { return c.shown && c.vis == 1 && c.scatter == 0 }) {
		t.Fatal("photos should hang on the finished tree")
	}
	for i := range scene.photoCards {
		c := &scene.photoCards[i]
		if reach := canopyR(c.slotH); c.slotH < 0.3 || c.slotH > 0.92 || reach < 100 {
			t.Fatalf("photo %d hangs at %.2f, where the tree is only %.0f wide", i, c.slotH, reach)
		}
		if c.aspect < photoMinAspect || c.aspect > photoMaxAspect {
			t.Fatalf("photo %d has a card shape of %.2f", i, c.aspect)
		}
	}

	scene.replay()
	scene.assembleTime = 0.15
	settlePhotos(scene, tr, 1)
	if !all(func(c *photoCard) bool { return c.vis > 0 && c.vis < 1 }) {
		t.Fatal("a replay should slip the photos away rather than cut them")
	}
	scene.assembleTime = 1.5
	settlePhotos(scene, tr, 1)
	if !all(func(c *photoCard) bool { return !c.shown }) {
		t.Fatal("photos must be gone while the tree gathers again")
	}

	scene.assembleTime = gatherDoneAt + 1
	scene.scattered = true
	settlePhotos(scene, tr, 150)
	if !all(func(c *photoCard) bool {
		return c.shown && c.scatter > 0.95 && c.facing > 0.9 && scene.photoAt(c.px, c.py) != nil
	}) {
		t.Fatal("photos should drift into the nebula, turned to the viewer and still clickable")
	}
	scene.replay()
	scene.assembleTime = gatherDoneAt + 1
	settlePhotos(scene, tr, 1)
	if !all(func(c *photoCard) bool { return c.shown && c.vis == 1 }) {
		t.Fatal("photos should be back on the tree once it has gathered again")
	}
	settlePhotos(scene, tr, 240)
	if !all(func(c *photoCard) bool { return c.scatter < 0.02 }) {
		t.Fatal("photos should settle back on their branches")
	}
}

func TestWidgetShowsPhotosAndSnapshotHidesPanel(t *testing.T) {
	src := t.TempDir()
	ctrl := newAppController()
	defer ctrl.sound.StopAll()
	ctrl.photos.add([]string{writeTestPNG(t, src, "a.png", 600, 800, testMagenta)})
	photo := ctrl.photos.list()[0]

	wv := newWidgetViewState(ctrl)
	wv.scene.paused = true
	wv.scene.assembleTime = gatherDoneAt + 2
	wt := ui.NewTester(wv.view, widgetBaseWidth, widgetBaseHeight)
	settlePhotos(wv.scene, wt, 70)
	card := facePhoto(wv.scene, wt, photo)
	if card == nil || !card.shown || !card.front {
		t.Fatal("the desktop widget should hang the same photos")
	}
	wt.ClickAt(float32(card.px), float32(card.py))
	settlePhotos(wv.scene, wt, 70)
	if wv.scene.focusPhoto != photo {
		t.Fatal("clicking a photo in the widget should open it")
	}
	n, box := countNear(wt.Image(), testMagenta)
	if n < 30000 || box.Min.X < 4 || box.Max.X > widgetBaseWidth-4 || box.Min.Y < 4 || box.Max.Y > widgetBaseHeight-4 {
		t.Fatalf("the opened photo should fit inside the widget, got %d pixels in %v", n, box)
	}
	wt.ClickAt(float32(card.px), float32(card.py))
	if wv.scene.focusPhoto != nil {
		t.Fatal("a second click should close the photo in the widget")
	}

	mv := newMainViewState(ctrl)
	mv.hudOpen = true
	mv.scene.paused = true
	tr := ui.NewTester(mv.view, 1200, 780)
	if mv.takeSnapshot(); mv.snapBusy || mv.snapHide {
		t.Fatal("a snapshot needs a window")
	}
	mv.snapHide = true
	tr.Frame()
	if tr.HasText("✦ 星尘梦境") || tr.HasText("隐藏面板 (H)") || !tr.HasText("MERRY CHRISTMAS") {
		t.Fatal("a snapshot should leave out the controls and keep the greeting")
	}
	mv.snapHide = false
	tr.Frame()
	if !tr.HasText("✦ 星尘梦境") {
		t.Fatal("the controls should return after the snapshot")
	}

	dir := filepath.Join(t.TempDir(), "shots")
	at := time.Date(2026, 12, 24, 20, 30, 5, 0, time.Local)
	first, err := saveSnapshot(dir, []byte("one"), at)
	if err != nil || filepath.Base(first) != "ChristmasTree-20261224-203005.png" {
		t.Fatalf("unexpected snapshot file %q: %v", first, err)
	}
	second, err := saveSnapshot(dir, []byte("two"), at)
	if err != nil || second == first {
		t.Fatalf("a second snapshot in the same second must not replace the first: %q %v", second, err)
	}
	if data, _ := os.ReadFile(first); string(data) != "one" {
		t.Fatal("the first snapshot was overwritten")
	}
}
