package main

import (
	"math"
	"slices"

	"github.com/egoist/mygo/ui"
)

const (
	photoGoldenAngle = 2.399963229728653
	photoFrameSide   = 0.065
	photoFrameFoot   = 0.20
	photoOpenSide    = 0.028
	photoOpenFoot    = 0.085
	photoMinAspect   = 0.72
	photoMaxAspect   = 1.40
)

type photoCard struct {
	photo  *treePhoto
	seated bool
	slotH  float64
	slotA  float64

	sx, sy, sz float64
	tilt, yaw  float64
	phase      float64
	aspect     float64
	bornAt     float64
	scatter    float64
	hover      float64
	focus      float64

	shown, front          bool
	vis, alpha, shade     float64
	px, py, pscale, depth float64
	facing, roll, long    float64
}

func photoSlot(i, n int) (h, a float64) {
	u := (float64(i) + 0.5) / float64(n)
	return 0.36 + 0.52*math.Pow(u, 0.8), float64(i)*photoGoldenAngle + 0.9
}

func photoSeat(h, a float64) (x, y, z float64) {
	r := canopyR(h)*1.06 + 12
	return math.Cos(a) * r, topY + h*(botY-topY) + 12, math.Sin(a) * r
}

func photoFrame(long, aspect, open float64) (pw, ph, fw, fh, side float64) {
	pw, ph = long, long/aspect
	if aspect < 1 {
		pw, ph = long*aspect, long
	}
	side = long * (photoFrameSide + (photoOpenSide-photoFrameSide)*open)
	foot := long * (photoFrameFoot + (photoOpenFoot-photoFrameFoot)*open)
	return pw, ph, pw + 2*side, ph + side + foot, side
}

func photoFitLong(aspect, maxW, maxH float64) float64 {
	if aspect >= 1 {
		return min(maxW/(1+2*photoOpenSide), maxH/(1/aspect+photoOpenSide+photoOpenFoot))
	}
	return min(maxW/(aspect+2*photoOpenSide), maxH/(1+photoOpenSide+photoOpenFoot))
}

func photoCrop(bw, bh int, aspect float64) ui.Rect {
	w, h := float64(bw), float64(bh)
	if w/h > aspect {
		cw := h * aspect
		return ui.Rect{X: float32((w - cw) / 2), W: float32(cw), H: float32(h)}
	}
	ch := w / aspect
	return ui.Rect{Y: float32((h - ch) / 2), W: float32(w), H: float32(ch)}
}

func (s *treeScene) syncPhotoCards() {
	if s.photoLib == nil {
		return
	}
	rev := s.photoLib.revision()
	if s.photoSynced && rev == s.photoRev {
		return
	}
	s.photoSynced, s.photoRev = true, rev
	photos := s.photoLib.list()
	cards := make([]photoCard, 0, len(photos))
	for _, ph := range photos {
		if i := slices.IndexFunc(s.photoCards, func(c photoCard) bool { return c.photo == ph }); i >= 0 {
			cards = append(cards, s.photoCards[i])
			continue
		}
		spread := float64(s.photoSeats)
		s.photoSeats++
		sa := spread*photoGoldenAngle + 2.1
		sr := 230 + 300*math.Mod(spread*0.618034, 1)
		cards = append(cards, photoCard{
			photo:  ph,
			sx:     math.Cos(sa) * sr,
			sy:     -220 + 420*math.Mod(spread*0.381966+0.3, 1),
			sz:     math.Sin(sa) * sr,
			tilt:   randRange(-0.13, 0.13),
			yaw:    randRange(-0.18, 0.18),
			phase:  randRange(0, math.Pi*2),
			aspect: clampFloat(float64(ph.w)/float64(max(1, ph.h)), photoMinAspect, photoMaxAspect),
			bornAt: s.photoClock,
		})
	}
	s.photoCards = cards
	if !slices.Contains(photos, s.focusPhoto) {
		s.focusPhoto = nil
	}
	if !slices.Contains(photos, s.hoverPhoto) {
		s.hoverPhoto = nil
	}
}

func (s *treeScene) photoGather(h float64) (vis, since float64) {
	if s.scattered {
		return 1, 9
	}
	t := s.assembleTime
	at := starIgnition + 0.12 + h*1.08*igniteSweepDur
	switch {
	case t >= at:
		return clampFloat((t-at)/0.5, 0, 1), t - at
	case !s.gatherFresh && t < 0.3:
		return 1 - t/0.3, 9
	}
	return 0, 9
}

func (s *treeScene) updatePhotoCards(dt, frameScale, cosY, sinY, cosX, sinX, cx, cy, fov float64) {
	s.syncPhotoCards()
	s.photoClock += dt
	dimGoal := 0.0
	if s.focusPhoto != nil {
		dimGoal = 1
	}
	s.focusDim += (dimGoal - s.focusDim) * (1 - math.Exp(-9*dt))
	s.photoOrder = s.photoOrder[:0]
	n := len(s.photoCards)
	if n == 0 {
		return
	}
	sizeGoal := 92 - 30*clampFloat(float64(n-4)/14, 0, 1)
	if s.photoSize == 0 {
		s.photoSize = sizeGoal
	}
	s.photoSize += (sizeGoal - s.photoSize) * (1 - math.Exp(-4*dt))
	settle := 1 - math.Exp(-3.5*dt)
	drift := 1 - math.Exp(-2.4*dt)
	orbitSin, orbitCos := math.Sincos(0.0045 * frameScale)
	for i := range s.photoCards {
		c := &s.photoCards[i]
		goalH, goalA := photoSlot(i, n)
		if !c.seated {
			c.seated, c.slotH, c.slotA = true, goalH, goalA
		}
		c.slotH += (goalH - c.slotH) * settle
		c.slotA += math.Remainder(goalA-c.slotA, 2*math.Pi) * settle

		vis, since := s.photoGather(c.slotH)
		born := s.photoClock - c.bornAt
		vis, since = min(vis, clampFloat(born/0.5, 0, 1)), min(since, born)
		switch {
		case s.scattered && !s.paused:
			c.sx, c.sz = c.sx*orbitCos-c.sz*orbitSin, c.sx*orbitSin+c.sz*orbitCos
			c.scatter += (1 - c.scatter) * drift
		case !s.scattered && vis <= 0:
			c.scatter = 0
		case !s.scattered && !s.paused:
			c.scatter -= c.scatter * drift
		}

		hoverGoal, focusGoal := 0.0, 0.0
		if s.focusPhoto == c.photo {
			focusGoal = 1
		} else if s.hoverPhoto == c.photo && s.focusPhoto == nil {
			hoverGoal = 1
		}
		c.hover += (hoverGoal - c.hover) * (1 - math.Exp(-14*dt))
		c.focus += (focusGoal - c.focus) * (1 - math.Exp(-8*dt))
		if math.Abs(focusGoal-c.focus) < 0.002 {
			c.focus = focusGoal
		}

		m := c.scatter * c.scatter * (3 - 2*c.scatter)
		x, y, z := photoSeat(c.slotH, c.slotA)
		x, y, z = x+(c.sx-x)*m, y+(c.sy-y)*m, z+(c.sz-z)*m
		y += math.Sin(s.time*0.9+c.phase) * (1 + 6*m)
		sx, sy, sc, dp, cz, ok := s.project(x, y, z, cosY, sinY, cosX, sinX, cx, cy, fov)
		c.shown = ok && vis > 0.002
		if !ok {
			continue
		}
		turn := c.slotA + c.yaw
		facing := -(math.Cos(turn)*sinY + math.Sin(turn)*cosY) * cosX
		near := smoothStep01(0.5 - (dp-cz)/130)
		swing := 0.0
		if since < 2.5 {
			swing = 0.42 * math.Exp(-3.2*since) * math.Sin(10*since)
		}
		c.vis, c.front = vis, dp <= cz
		c.facing = facing + (1-facing)*m
		c.alpha = clampFloat(vis*2.2, 0, 1) * (0.16 + 0.84*max(near, m)) * smoothStep01((dp-70)/150)
		c.shade = 0.72 + 0.28*max(near, m)
		c.roll = c.tilt + 0.03*math.Sin(s.time*1.1+c.phase) + swing
		c.long = s.photoSize * (1 + 0.15*m) * easeOutBack(vis, 1.4) * (1 + 0.10*c.hover)
		c.px, c.py, c.pscale, c.depth = sx, sy, sc, dp

		k := len(s.photoOrder)
		s.photoOrder = append(s.photoOrder, i)
		for ; k > 0 && s.photoCards[s.photoOrder[k-1]].depth < dp; k-- {
			s.photoOrder[k] = s.photoOrder[k-1]
		}
		s.photoOrder[k] = i
	}
}

func (s *treeScene) photoAt(x, y float64) *treePhoto {
	x, y = x+s.originX, y+s.originY
	for k := len(s.photoOrder) - 1; k >= 0; k-- {
		c := &s.photoCards[s.photoOrder[k]]
		if !c.shown || c.facing < 0.15 || c.vis < 0.6 || c.focus > 0.001 || (!c.front && c.scatter < 0.5) {
			continue
		}
		_, _, fw, fh, _ := photoFrame(c.long*c.pscale, c.aspect, 0)
		sin, cos := math.Sincos(-c.roll)
		dx, dy := (x-c.px)/c.facing, y-c.py
		if math.Abs(dx*cos-dy*sin) <= fw/2+3 && math.Abs(dx*sin+dy*cos) <= fh/2+3 {
			return c.photo
		}
	}
	return nil
}

func (s *treeScene) photoChanged() {
	if s.onPhotoFocus != nil {
		s.onPhotoFocus()
	}
}

func (s *treeScene) setFocusPhoto(ph *treePhoto) {
	if s.focusPhoto == ph {
		return
	}
	s.focusPhoto, s.hoverPhoto, s.focusAt = ph, nil, s.photoClock
	s.markInteraction()
	s.photoChanged()
}

func (s *treeScene) setHoverPhoto(ph *treePhoto) {
	if s.focusPhoto != nil {
		ph = nil
	}
	if s.hoverPhoto == ph {
		return
	}
	s.hoverPhoto = ph
	s.photoChanged()
}

func (s *treeScene) focusIndex() (idx, total int) {
	return slices.IndexFunc(s.photoCards, func(c photoCard) bool { return c.photo == s.focusPhoto }), len(s.photoCards)
}

func (s *treeScene) stepFocusPhoto(delta int) {
	idx, total := s.focusIndex()
	if s.focusPhoto == nil || idx < 0 || total < 2 {
		return
	}
	s.setFocusPhoto(s.photoCards[(idx+delta+total)%total].photo)
}

func (s *treeScene) photoAnimating() bool {
	if (s.focusPhoto == nil && s.focusDim > 0.004) || (s.focusPhoto != nil && s.focusDim < 0.996) {
		return true
	}
	for i := range s.photoCards {
		c := &s.photoCards[i]
		if (c.focus > 0 && c.focus < 1) || (c.hover > 0.01 && c.hover < 0.99) || s.photoClock-c.bornAt < 1 {
			return true
		}
	}
	return false
}

func (s *treeScene) hasBackPhotos() bool {
	for _, i := range s.photoOrder {
		if c := &s.photoCards[i]; c.shown && !c.front && c.focus <= 0.001 {
			return true
		}
	}
	return false
}

func (s *treeScene) paintPhoto(p *ui.Painter, bmp *ui.Bitmap, cx, cy, long, aspect, open, scaleX, roll, alpha, shade float64, back bool) {
	pw, ph, fw, fh, side := photoFrame(long, aspect, open)
	if alpha < 0.01 || fw*scaleX < 1 || fh < 2 {
		return
	}
	tone := func(r, g, b float64) ui.Color {
		return ui.RGBA(uint8(r*shade), uint8(g*shade), uint8(b*shade), float32(alpha))
	}
	top := cy - fh/2
	frame := ui.Rect{X: float32(cx - fw/2), Y: float32(top), W: float32(fw), H: float32(fh)}
	radius := float32(max(1, long*0.02))
	paint := func() {
		if s.forceShaders || p.Accelerated() {
			p.Shadow(frame, radius, 0, float32(long*0.03), float32(long*0.11), 0, ui.RGBA(0, 0, 0, float32(0.5*alpha)))
		}
		if back {
			p.Fill(frame, tone(205, 196, 180), radius)
			return
		}
		p.Fill(frame, tone(252, 250, 244), radius)
		bw, bh := bmp.Size()
		p.ImageRegion(bmp, photoCrop(bw, bh, aspect),
			ui.Rect{X: float32(cx - pw/2), Y: float32(top + side), W: float32(pw), H: float32(ph)},
			ui.ImageOptions{Tint: tone(255, 255, 255)})
		if pin := float32(long * 0.07 * (1 - open)); pin >= 1.5 {
			p.Fill(ui.Rect{X: float32(cx) - pin/2, Y: float32(top) - pin*0.45, W: pin, H: pin}, tone(246, 196, 92), pin/2)
		}
	}
	if roll == 0 && scaleX == 1 {
		paint()
		return
	}
	p.Transform(ui.Rotation(float32(roll*180/math.Pi)).Then(ui.Scaling(float32(scaleX), 1)), float32(cx), float32(cy), paint)
}

func (s *treeScene) drawPhotoCards(p *ui.Painter, front bool) {
	for _, i := range s.photoOrder {
		c := &s.photoCards[i]
		if !c.shown || c.front != front || c.focus > 0.001 {
			continue
		}
		s.paintPhoto(p, c.photo.thumb, c.px, c.py, c.long*c.pscale, c.aspect, 0, max(math.Abs(c.facing), 0.03), c.roll, c.alpha, c.shade, c.facing < 0)
	}
}

func (s *treeScene) drawPhotoFocus(p *ui.Painter, r ui.Rect) {
	if s.focusDim > 0.004 && !s.isWidget {
		p.Fill(r, ui.RGBA(2, 4, 12, float32(0.74*s.focusDim)), 0)
	}
	maxW, maxH := float64(r.W)*0.74, float64(r.H)*0.68
	if s.isWidget {
		maxW, maxH = float64(r.W)*0.88, float64(r.H)*0.70
	}
	midX, midY := float64(r.X)+float64(r.W)*0.5, float64(r.Y)+float64(r.H)*0.455
	for _, top := range [2]bool{false, true} {
		for i := range s.photoCards {
			c := &s.photoCards[i]
			if c.focus <= 0.001 || (c.photo == s.focusPhoto) != top {
				continue
			}
			e := c.focus * c.focus * (3 - 2*c.focus)
			aspect := clampFloat(float64(c.photo.w)/float64(max(1, c.photo.h)), 0.42, 2.4)
			from, facing := c.long*c.pscale, max(math.Abs(c.facing), 0.03)
			bmp := c.photo.thumb
			if full := s.photoLib.fullBitmap(c.photo, c.photo == s.focusPhoto, s.onPhotoFocus); full != nil && c.focus > 0.15 {
				bmp = full
			}
			s.paintPhoto(p, bmp, c.px+(midX-c.px)*e, c.py+(midY-c.py)*e, from+(photoFitLong(aspect, maxW, maxH)-from)*e,
				c.aspect+(aspect-c.aspect)*e, e, facing+(1-facing)*e, c.roll*(1-e), 1, 1, false)
		}
	}
}
