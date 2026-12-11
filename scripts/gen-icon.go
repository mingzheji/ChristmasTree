package main

import (
	"image"
	"image/color"
	"image/png"
	"math"
	"math/rand"
	"os"
	"path/filepath"
)

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

// roundedRectSDF returns signed distance to a rounded rectangle centered at (0,0) with half-size (hx, hy) and corner radius r.
func roundedRectSDF(x, y, hx, hy, r float64) float64 {
	qx := math.Abs(x) - (hx - r)
	qy := math.Abs(y) - (hy - r)
	out := math.Hypot(math.Max(qx, 0), math.Max(qy, 0))
	in := math.Min(math.Max(qx, qy), 0)
	return out + in - r
}

func addGlow(buf [][3]float64, size int, cx, cy, radius, r, g, b, intensity float64) {
	minX := int(math.Floor(cx - radius))
	maxX := int(math.Ceil(cx + radius))
	minY := int(math.Floor(cy - radius))
	maxY := int(math.Ceil(cy + radius))
	if minX < 0 {
		minX = 0
	}
	if minY < 0 {
		minY = 0
	}
	if maxX >= size {
		maxX = size - 1
	}
	if maxY >= size {
		maxY = size - 1
	}
	invR := 1.0 / radius
	for y := minY; y <= maxY; y++ {
		dy := (float64(y) - cy) * invR
		row := y * size
		for x := minX; x <= maxX; x++ {
			dx := (float64(x) - cx) * invR
			d2 := dx*dx + dy*dy
			if d2 >= 1.0 {
				continue
			}
			// Crisp bright core + smooth airy bloom
			w := math.Exp(-d2*5.5) * (1.0 - d2) * intensity
			idx := row + x
			buf[idx][0] += r * w
			buf[idx][1] += g * w
			buf[idx][2] += b * w
		}
	}
}

func addFourPointStar(buf [][3]float64, size int, cx, cy, armLen, r, g, b, intensity float64) {
	minX := int(math.Floor(cx - armLen))
	maxX := int(math.Ceil(cx + armLen))
	minY := int(math.Floor(cy - armLen))
	maxY := int(math.Ceil(cy + armLen))
	if minX < 0 {
		minX = 0
	}
	if minY < 0 {
		minY = 0
	}
	if maxX >= size {
		maxX = size - 1
	}
	if maxY >= size {
		maxY = size - 1
	}
	for y := minY; y <= maxY; y++ {
		dy := (float64(y) - cy) / armLen
		row := y * size
		for x := minX; x <= maxX; x++ {
			dx := (float64(x) - cx) / armLen
			dist := math.Hypot(dx, dy)
			if dist > 1.0 {
				continue
			}
			// Horizontal + vertical star spikes
			spikeH := math.Exp(-math.Abs(dy)*26.0) * math.Exp(-math.Abs(dx)*2.8)
			spikeV := math.Exp(-math.Abs(dx)*26.0) * math.Exp(-math.Abs(dy)*2.8)
			core := math.Exp(-dist * dist * 18.0)
			halo := math.Exp(-dist*dist*3.2) * 0.45
			w := (core*1.4 + spikeH*0.95 + spikeV*0.95 + halo) * intensity
			idx := row + x
			buf[idx][0] += r * w
			buf[idx][1] += g * w
			buf[idx][2] += b * w
		}
	}
}

func main() {
	const size = 1024
	buf := make([][3]float64, size*size)

	// 1. Deep night sky gradient + soft aurora glow
	for y := 0; y < size; y++ {
		ny := float64(y) / float64(size)
		row := y * size
		for x := 0; x < size; x++ {
			nx := float64(x) / float64(size)
			// Base gradient: midnight indigo to deep navy
			r := 0.025 + 0.035*(1-math.Abs(ny-0.55)*1.5)
			g := 0.055 + 0.065*(1-math.Abs(ny-0.55)*1.4)
			b := 0.145 + 0.125*(1-math.Abs(ny-0.55)*1.3)

			// Subtle cyan-gold radial aura behind tree center
			dc := math.Hypot(nx-0.5, (ny-0.54)*1.05)
			aura := math.Exp(-dc * dc * 5.2)
			r += 0.12 * aura
			g += 0.15 * aura
			b += 0.22 * aura

			buf[row+x] = [3]float64{r, g, b}
		}
	}

	rng := rand.New(rand.NewSource(20261225))

	// 2. Background twinkle stars
	for i := 0; i < 42; i++ {
		sx := 95 + rng.Float64()*834
		sy := 95 + rng.Float64()*834
		sr := 6 + rng.Float64()*14
		addGlow(buf, size, sx, sy, sr, 0.85, 0.93, 1.0, 0.55)
	}

	// 3. Tree canopy stardust particles (conical 3D Christmas tree silhouette)
	const topY = 235.0
	const botY = 825.0
	const baseHalfW = 295.0

	// Soft golden core glow inside the tree so it reads clearly at 16x16
	for t := 0.0; t <= 1.0; t += 0.04 {
		y := topY + t*(botY-topY)
		rad := 45 + t*155
		addGlow(buf, size, 512, y, rad, 0.85, 0.68, 0.28, 0.14)
	}

	// Dense leaf particles
	leafPalette := [][3]float64{
		{1.00, 0.95, 0.78}, // warm champagne
		{0.97, 0.83, 0.48}, // gold
		{0.62, 0.96, 0.89}, // aurora mint
		{0.48, 0.90, 0.98}, // ice cyan
		{1.00, 1.00, 0.96}, // star white
	}
	for i := 0; i < 680; i++ {
		hNorm := math.Pow(rng.Float64(), 0.78)
		y := topY + hNorm*(botY-topY)
		tier := math.Mod(hNorm*5.5, 1.0)
		maxR := hNorm * baseHalfW * (0.76 + 0.28*math.Pow(tier, 0.65))
		xOff := (rng.Float64()*2 - 1) * maxR
		yDroop := math.Pow(math.Abs(xOff)/(maxR+1), 1.8) * 18
		col := leafPalette[rng.Intn(len(leafPalette))]
		rad := 10 + rng.Float64()*18
		addGlow(buf, size, 512+xOff, y+yDroop, rad, col[0], col[1], col[2], 0.45+rng.Float64()*0.35)
	}

	// 4. Sweeping luminous golden spiral ribbon around the tree
	for i := 0; i < 240; i++ {
		hNorm := float64(i) / 240.0
		turns := 3.25
		angle := hNorm * math.Pi * 2 * turns
		// Draw front half brighter for 3D depth
		front := math.Cos(angle)
		if front < -0.25 {
			continue
		}
		r := hNorm*baseHalfW*1.04 + 10
		x := 512 + math.Sin(angle)*r
		y := topY + 12 + hNorm*(botY-topY-12) + front*14
		intensity := 0.55 + 0.55*clamp01((front+0.25)/1.25)
		addGlow(buf, size, x, y, 22, 1.0, 0.90, 0.56, intensity)
	}

	// 5. Jewel ornaments (warm gold, rose, sky blue)
	ornamentColors := [][3]float64{
		{1.0, 0.88, 0.35},
		{1.0, 0.66, 0.75},
		{0.58, 0.90, 1.0},
		{1.0, 0.98, 0.90},
	}
	for i := 0; i < 34; i++ {
		hNorm := 0.14 + rng.Float64()*0.80
		maxR := hNorm * baseHalfW * 0.88
		x := 512 + (rng.Float64()*2-1)*maxR
		y := topY + hNorm*(botY-topY)
		col := ornamentColors[i%len(ornamentColors)]
		addGlow(buf, size, x, y, 28, col[0], col[1], col[2], 0.95)
	}

	// 6. Luminous base stardust ring
	for i := 0; i < 90; i++ {
		a := float64(i) / 90.0 * math.Pi * 2
		x := 512 + math.Cos(a)*305
		y := botY + 26 + math.Sin(a)*34
		addGlow(buf, size, x, y, 16, 0.96, 0.82, 0.48, 0.38)
	}

	// 7. Crown 4-point diamond star at treetop
	addFourPointStar(buf, size, 512, topY-26, 145, 1.0, 0.95, 0.76, 1.15)

	// 8. Composite into rounded-square macOS/Windows modern app icon with subtle golden glass border
	img := image.NewNRGBA(image.Rect(0, 0, size, size))
	const pad = 44.0
	const half = float64(size)/2.0 - pad
	const cornerR = 205.0

	for y := 0; y < size; y++ {
		dy := float64(y) - float64(size-1)/2.0
		row := y * size
		for x := 0; x < size; x++ {
			dx := float64(x) - float64(size-1)/2.0
			sdf := roundedRectSDF(dx, dy, half, half, cornerR)
			// Anti-aliased edge mask
			alpha := clamp01(0.5 - sdf/2.5)
			if alpha <= 0 {
				continue
			}

			c := buf[row+x]
			// Soft filmic tone-mapping so bright highlights stay jewel-like
			r := 1.0 - math.Exp(-c[0]*1.35)
			g := 1.0 - math.Exp(-c[1]*1.35)
			b := 1.0 - math.Exp(-c[2]*1.35)

			// Subtle luminous border along the inner rim
			rim := math.Exp(-math.Pow((sdf+5.0)/6.0, 2.0)) * 0.42
			r = clamp01(r + rim*0.95)
			g = clamp01(g + rim*0.84)
			b = clamp01(b + rim*0.58)

			img.SetNRGBA(x, y, color.NRGBA{
				R: uint8(r * 255),
				G: uint8(g * 255),
				B: uint8(b * 255),
				A: uint8(alpha * 255),
			})
		}
	}

	outPath := filepath.Join("resources", "icon.png")
	if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
		panic(err)
	}
	f, err := os.Create(outPath)
	if err != nil {
		panic(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		panic(err)
	}
}
