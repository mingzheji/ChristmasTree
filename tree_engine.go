package main

import (
	_ "embed"
	"fmt"
	"math"
	"math/rand/v2"
	"slices"
	"strconv"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"
)

//go:embed shaders/sky.kage
var skyShaderSrc string

//go:embed shaders/particle.kage
var particleShaderSrc string

var (
	skyShader      = shader.MustCompile(skyShaderSrc)
	particleShader = shader.MustCompile(particleShaderSrc)
)

const (
	spriteGlow      float32 = 0
	spriteFlare     float32 = 1
	spriteBokeh     float32 = 2
	spriteSnowflake float32 = 3
	spriteSoftDisc  float32 = 4
	spriteRing      float32 = 5

	blendAdditive float32 = 0
	blendWidget   float32 = 1
	blendNormal   float32 = 2

	treeH   = 590.0
	baseR   = 250.0
	topY    = -treeH * 0.55
	botY    = treeH * 0.45
	floorY  = botY + 34.0

	stairTurns    = 5.5
	stairClimbDur = 2.85

	defaultTiltX = 0.12
	tiltSoftMin  = -0.22
	tiltSoftMax  = 0.42
	tiltHardMin  = -0.36
	tiltHardMax  = 0.56

	instanceStride = 8
)

type rgb3 struct {
	r, g, b float32
}

func hexRGB(s string) rgb3 {
	if len(s) > 0 && s[0] == '#' {
		s = s[1:]
	}
	if len(s) == 3 {
		s = string([]byte{s[0], s[0], s[1], s[1], s[2], s[2]})
	}
	v, _ := strconv.ParseUint(s, 16, 32)
	return rgb3{
		r: float32((v>>16)&0xff) / 255.0,
		g: float32((v>>8)&0xff) / 255.0,
		b: float32(v&0xff) / 255.0,
	}
}

type themeConfig struct {
	key          string
	label        string
	swatchColors [3]ui.Color
	bgTop        rgb3
	bgMid        rgb3
	bgBot        rgb3
	aurora1      rgb3
	aurora1A     float32
	aurora2      rgb3
	aurora2A     float32
	aurora3      rgb3
	aurora3A     float32
	moon         rgb3
	leaves       []rgb3
	ribbon       []rgb3
	ornaments    []rgb3
	snowCluster  []rgb3
	gifts        []rgb3
	giftRibbon   rgb3
	halo         []rgb3
	star         []rgb3
	firefly      rgb3
	ring         rgb3
	mist         rgb3
	bokeh        []rgb3
	widgetShade  rgb3
	widgetShadeA float32
}

func hexSlice(list ...string) []rgb3 {
	out := make([]rgb3, len(list))
	for i, s := range list {
		out[i] = hexRGB(s)
	}
	return out
}

var themes = []themeConfig{
	{
		key:          "champagne",
		label:        "流金梦境",
		swatchColors: [3]ui.Color{ui.Hex("#fff9e6"), ui.Hex("#f5c36c"), ui.Hex("#5eead4")},
		bgTop:        hexRGB("#040716"),
		bgMid:        hexRGB("#0d1633"),
		bgBot:        hexRGB("#040712"),
		aurora1:      hexRGB("#5eead4"), aurora1A: 0.10,
		aurora2:      hexRGB("#fbd38d"), aurora2A: 0.09,
		aurora3:      hexRGB("#a78bfa"), aurora3A: 0.07,
		moon:         hexRGB("#fff8e7"),
		leaves:       hexSlice("#fef3c7", "#f6d38b", "#e6fffa", "#6ee7b7", "#99f6e4", "#fffbeb"),
		ribbon:       hexSlice("#ffffff", "#fff9e6", "#fde08d", "#f6c162"),
		ornaments:    hexSlice("#ffffff", "#fda4af", "#fde047", "#bae6fd", "#f9a8d4"),
		snowCluster:  hexSlice("#ffffff", "#fef9e7", "#e0f2fe", "#fde68a"),
		gifts:        hexSlice("#f59e0b", "#fb7185", "#38bdf8", "#fde68a"),
		giftRibbon:   hexRGB("#fffbeb"),
		halo:         hexSlice("#fffbeb", "#fde68a", "#bae6fd"),
		star:         hexSlice("#ffffff", "#fffbe6", "#fde08d"),
		firefly:      hexRGB("#fde68a"),
		ring:         hexRGB("#f6d38b"),
		mist:         hexRGB("#fde68a"),
		bokeh:        hexSlice("#fde68a", "#93c5fd", "#fbcfe8", "#5eead4"),
		widgetShade:  hexRGB("#060a1a"), widgetShadeA: 0.50,
	},
	{
		key:          "midnight",
		label:        "午夜蓝星",
		swatchColors: [3]ui.Color{ui.Hex("#ffffff"), ui.Hex("#60a5fa"), ui.Hex("#1d4ed8")},
		bgTop:        hexRGB("#020512"),
		bgMid:        hexRGB("#071535"),
		bgBot:        hexRGB("#02040d"),
		aurora1:      hexRGB("#38bdf8"), aurora1A: 0.14,
		aurora2:      hexRGB("#6366f1"), aurora2A: 0.11,
		aurora3:      hexRGB("#fde094"), aurora3A: 0.07,
		moon:         hexRGB("#f0f7ff"),
		leaves:       hexSlice("#ffffff", "#e0f2fe", "#93c5fd", "#60a5fa", "#38bdf8", "#dbeafe"),
		ribbon:       hexSlice("#ffffff", "#e0f2fe", "#bae6fd", "#fef3c7"),
		ornaments:    hexSlice("#ffffff", "#fde68a", "#7dd3fc", "#c4b5fd", "#f0f9ff"),
		snowCluster:  hexSlice("#ffffff", "#e0f2fe", "#bae6fd", "#fef3c7"),
		gifts:        hexSlice("#60a5fa", "#a78bfa", "#fde68a", "#38bdf8"),
		giftRibbon:   hexRGB("#ffffff"),
		halo:         hexSlice("#e0f2fe", "#93c5fd", "#fef3c7"),
		star:         hexSlice("#ffffff", "#e0f2fe", "#fde68a"),
		firefly:      hexRGB("#bae6fd"),
		ring:         hexRGB("#60a5fa"),
		mist:         hexRGB("#38bdf8"),
		bokeh:        hexSlice("#60a5fa", "#93c5fd", "#fde68a", "#a5b4fc"),
		widgetShade:  hexRGB("#03091c"), widgetShadeA: 0.54,
	},
	{
		key:          "aurora",
		label:        "极光幻境",
		swatchColors: [3]ui.Color{ui.Hex("#e0f2fe"), ui.Hex("#67e8f9"), ui.Hex("#c084fc")},
		bgTop:        hexRGB("#020614"),
		bgMid:        hexRGB("#0a1738"),
		bgBot:        hexRGB("#030610"),
		aurora1:      hexRGB("#2dd4bf"), aurora1A: 0.13,
		aurora2:      hexRGB("#c084fc"), aurora2A: 0.10,
		aurora3:      hexRGB("#38bdf8"), aurora3A: 0.08,
		moon:         hexRGB("#eef8ff"),
		leaves:       hexSlice("#f0f9ff", "#7dd3fc", "#67e8f9", "#a5b4fc", "#d8b4fe", "#ffffff"),
		ribbon:       hexSlice("#ffffff", "#e0f2fe", "#a5f3fc", "#e9d5ff"),
		ornaments:    hexSlice("#ffffff", "#d8b4fe", "#67e8f9", "#fbcfe8", "#fef08a"),
		snowCluster:  hexSlice("#ffffff", "#cffafe", "#e9d5ff", "#e0f2fe"),
		gifts:        hexSlice("#2dd4bf", "#c084fc", "#67e8f9", "#fbcfe8"),
		giftRibbon:   hexRGB("#f0f9ff"),
		halo:         hexSlice("#e0f2fe", "#a5f3fc", "#ddd6fe"),
		star:         hexSlice("#ffffff", "#e0f2fe", "#a5f3fc"),
		firefly:      hexRGB("#a5f3fc"),
		ring:         hexRGB("#7dd3fc"),
		mist:         hexRGB("#7dd3fc"),
		bokeh:        hexSlice("#67e8f9", "#d8b4fe", "#e0f2fe", "#818cf8"),
		widgetShade:  hexRGB("#040a1d"), widgetShadeA: 0.50,
	},
	{
		key:          "sakura",
		label:        "玫瑰星海",
		swatchColors: [3]ui.Color{ui.Hex("#fff1f2"), ui.Hex("#fda4af"), ui.Hex("#fde68a")},
		bgTop:        hexRGB("#0e051a"),
		bgMid:        hexRGB("#221036"),
		bgBot:        hexRGB("#080310"),
		aurora1:      hexRGB("#f472b6"), aurora1A: 0.12,
		aurora2:      hexRGB("#fde094"), aurora2A: 0.09,
		aurora3:      hexRGB("#c084fc"), aurora3A: 0.08,
		moon:         hexRGB("#fff2f6"),
		leaves:       hexSlice("#fff1f2", "#fecdd3", "#fda4af", "#f9a8d4", "#e9d5ff", "#fef3c7"),
		ribbon:       hexSlice("#ffffff", "#fffbeb", "#fde68a", "#fbcfe8"),
		ornaments:    hexSlice("#ffffff", "#fde68a", "#f472b6", "#c4b5fd", "#fed7aa"),
		snowCluster:  hexSlice("#ffffff", "#fff1f2", "#fbcfe8", "#fef3c7"),
		gifts:        hexSlice("#f472b6", "#fde68a", "#c084fc", "#fda4af"),
		giftRibbon:   hexRGB("#fffbeb"),
		halo:         hexSlice("#fff1f2", "#fbcfe8", "#fde68a"),
		star:         hexSlice("#ffffff", "#fffbeb", "#fbcfe8"),
		firefly:      hexRGB("#fbcfe8"),
		ring:         hexRGB("#fda4af"),
		mist:         hexRGB("#fbcfe8"),
		bokeh:        hexSlice("#fbcfe8", "#fde68a", "#e9d5ff", "#fda4af"),
		widgetShade:  hexRGB("#120620"), widgetShadeA: 0.50,
	},
	{
		key:          "emerald",
		label:        "月光森境",
		swatchColors: [3]ui.Color{ui.Hex("#a7f3d0"), ui.Hex("#10b981"), ui.Hex("#fde047")},
		bgTop:        hexRGB("#020c12"),
		bgMid:        hexRGB("#08242b"),
		bgBot:        hexRGB("#02080b"),
		aurora1:      hexRGB("#34d399"), aurora1A: 0.13,
		aurora2:      hexRGB("#fbbf24"), aurora2A: 0.09,
		aurora3:      hexRGB("#38bdf8"), aurora3A: 0.07,
		moon:         hexRGB("#f2fff9"),
		leaves:       hexSlice("#d1fae5", "#6ee7b7", "#34d399", "#10b981", "#fef3c7", "#a7f3d0"),
		ribbon:       hexSlice("#ffffff", "#fef9c3", "#fde047", "#fbbf24"),
		ornaments:    hexSlice("#fffbeb", "#fde047", "#fb7185", "#93c5fd", "#ffffff"),
		snowCluster:  hexSlice("#ffffff", "#ecfdf5", "#d1fae5", "#fef9c3"),
		gifts:        hexSlice("#34d399", "#fb7185", "#fbbf24", "#93c5fd"),
		giftRibbon:   hexRGB("#fef9c3"),
		halo:         hexSlice("#d1fae5", "#fef08a", "#a7f3d0"),
		star:         hexSlice("#ffffff", "#fef9c3", "#fde047"),
		firefly:      hexRGB("#fef08a"),
		ring:         hexRGB("#6ee7b7"),
		mist:         hexRGB("#6ee7b7"),
		bokeh:        hexSlice("#6ee7b7", "#fde047", "#a7f3d0", "#fda4af"),
		widgetShade:  hexRGB("#041218"), widgetShadeA: 0.50,
	},
}

type particleKind uint8

const (
	kindLeaf particleKind = iota
	kindRibbon
	kindOrnament
	kindSnowCluster
	kindGift
	kindGiftRibbon
	kindStar
)

type treeParticle struct {
	kind         particleKind
	nonCore      bool
	strand       int
	ribbonT      float64
	giftColorIdx int

	tx, ty, tz float64
	sx, sy, sz float64
	x, y, z    float64
	hNorm      float64
	size       float64
	color      rgb3
	phase      float64
	twinkle    float64
	flare      bool
	reflect    bool
	ease       float64

	targetS     float64
	stairOffA   float64
	stairOffR   float64
	stairOffY   float64
	climbSpan   float64
	settleDur   float64
	flightSpeed float64
	visAlpha    float64
	gStartX     float64
	gStartY     float64
	gStartZ     float64

	psx, psy, pscale, pdepth, pcamZ float64
	rsx, rsy, rscale                float64
}

type haloParticle struct {
	angle, r, y, speed, bobAmp, size, phase, twinkle float64
	color                                            rgb3
}

type firefly struct {
	angle, radius, y, vy, vr, size, phase, twinkle float64
}

type bgStar struct {
	x, y, r, phase, speed float64
	flare                 bool
}

type bokehOrb struct {
	x, y, r, vx, vy, alpha, phase float64
	color                         rgb3
}

type snowFlake struct {
	x, y, r, vy, vx, sway, phase, alpha float64
	isBokeh, isFlake                    bool
}

type wandDust struct {
	x, y, vx, vy, size, alpha float64
	color                     rgb3
	sprite                    float32
}

type burstDust struct {
	x, y, vx, vy, size, alpha, decay float64
	color                            rgb3
	sprite                           float32
}

type spiralSparkle struct {
	x, y, z, vy, size, alpha float64
	color                    rgb3
}

type comet struct {
	x, y, vx, vy, life float64
	color              rgb3
}

type groundRipple struct {
	radius, angle, speed, size, phase float64
}

type baseRune struct {
	radius, angle, speed, size, phase float64
	layer                             int
}

type giftAnchor struct {
	x, y, z, r float64
	color      rgb3
	colorIdx   int
}

type lakeMist struct {
	angle, radius, y, speed, size, alpha, phase float64
}

type treeScene struct {
	isWidget bool
	audio    *soundEngine

	width, height float64
	themeIdx      int
	rotSpeed      float64
	snowCount     float64
	paused        bool
	scattered     bool
	gatherNebula  bool
	clickThrough  bool

	time         float64
	assembleTime float64
	rotY         float64
	tiltX        float64
	targetTiltX  float64
	zoom         float64
	targetZoom   float64
	zoomMin      float64
	zoomMax      float64
	defaultZoom  float64

	dragging        bool
	downX, downY    float32
	lastX, lastY    float32
	dragVelY        float64
	dragVelX        float64
	budgetScale     float64
	activeBudget    float64
	ecoLevel        float64
	lastInteractAt  time.Time
	lastFrameAt     time.Time
	lastLimitToast  time.Time
	lastZoomSyncAt  time.Time
	zoomDirty       bool

	frames     int
	lastFpsAt  time.Time
	fpsLabel   string

	treeParticles  []treeParticle
	haloParticles  []haloParticle
	fireflies      []firefly
	bgStars        []bgStar
	bokehOrbs      []bokehOrb
	snowParticles  []snowFlake
	wandTrail      []wandDust
	burstList      []burstDust
	spiralSparkles []spiralSparkle
	comets         []comet
	groundRipples  []groundRipple
	baseRunes      []baseRune
	giftAnchors    []giftAnchor
	lakeMist       []lakeMist

	// 零 GC 预分配排序缓冲与 GPU Instanced 顶点数据
	renderIdx  []int
	reflectIdx []int
	instRects  []ui.Rect
	instData   []float32

	// 预查找 Sky Shader Uniforms（零 map 分配）
	skyVals     *shader.Values
	uTime       shader.Uniform
	uEco        shader.Uniform
	uBgTop      shader.Uniform
	uBgMid      shader.Uniform
	uBgBot      shader.Uniform
	uAurora1    shader.Uniform
	uAurora2    shader.Uniform
	uAurora3    shader.Uniform
	uMoonCol    shader.Uniform

	onToast      func(string, bool)
	onZoomChange func(float64)
	onFpsChange  func()
}

func newTreeScene(isWidget bool, initialZoom float64, se *soundEngine) *treeScene {
	zMin, zMax, defZ := 0.56, 1.48, 0.76
	snow := 150.0
	if isWidget {
		zMin, zMax, defZ = 0.66, 1.34, 0.88
		snow = 44.0
	}
	z := defZ
	if initialZoom > 0 {
		z = clampFloat(initialZoom, zMin, zMax)
	}
	now := time.Now()
	s := &treeScene{
		isWidget:       isWidget,
		audio:          se,
		width:          1200,
		height:         780,
		themeIdx:       0,
		rotSpeed:       1.0,
		snowCount:      snow,
		tiltX:          defaultTiltX,
		targetTiltX:    defaultTiltX,
		zoom:           z,
		targetZoom:     z,
		zoomMin:        zMin,
		zoomMax:        zMax,
		defaultZoom:    defZ,
		budgetScale:    1.0,
		activeBudget:   1.0,
		lastInteractAt: now,
		lastFpsAt:      now,
		fpsLabel:       "60 FPS",
		instRects:      make([]ui.Rect, 0, 4200),
		instData:       make([]float32, 0, 4200*instanceStride),
		skyVals:        skyShader.NewValues(),
		uTime:          skyShader.Uniform("Time"),
		uEco:           skyShader.Uniform("Eco"),
		uBgTop:         skyShader.Uniform("BgTop"),
		uBgMid:         skyShader.Uniform("BgMid"),
		uBgBot:         skyShader.Uniform("BgBot"),
		uAurora1:       skyShader.Uniform("Aurora1"),
		uAurora2:       skyShader.Uniform("Aurora2"),
		uAurora3:       skyShader.Uniform("Aurora3"),
		uMoonCol:       skyShader.Uniform("MoonCol"),
	}
	if isWidget {
		s.width, s.height = float64(widgetBaseWidth), float64(widgetBaseHeight)
	}
	s.budgetScale = s.computeBudgetScale()
	s.initBackground()
	s.createTree(true)
	s.initSnow()
	return s
}

func randRange(minV, maxV float64) float64 {
	return minV + rand.Float64()*(maxV-minV)
}

func pickRGB(arr []rgb3) rgb3 {
	return arr[rand.IntN(len(arr))]
}

func (s *treeScene) theme() *themeConfig {
	return &themes[s.themeIdx%len(themes)]
}

func (s *treeScene) markInteraction() {
	s.lastInteractAt = time.Now()
}

func (s *treeScene) computeBudgetScale() float64 {
	area := max(1.0, s.width*s.height)
	if s.isWidget {
		ref := float64(widgetBaseWidth * widgetBaseHeight)
		return clampFloat(0.66*math.Sqrt(area/ref), 0.50, 0.88)
	}
	ref := 1280.0 * 780.0
	return clampFloat(math.Sqrt(area/ref), 0.65, 1.05)
}

func (s *treeScene) ensureSize(w, h float64) {
	if w < 10 || h < 10 {
		return
	}
	if math.Abs(w-s.width) < 1 && math.Abs(h-s.height) < 1 {
		return
	}
	s.width = w
	s.height = h
	s.budgetScale = s.computeBudgetScale()
	s.initBackground()
	s.initSnow()
	if math.Abs(s.budgetScale-s.activeBudget) >= 0.16 {
		s.createTree(false)
		s.assembleTime = stairClimbDur + 1.0
		for i := range s.treeParticles {
			p := &s.treeParticles[i]
			p.x, p.y, p.z = p.tx, p.ty, p.tz
			p.visAlpha = 1
		}
	}
}

func (s *treeScene) initBackground() {
	s.bgStars = s.bgStars[:0]
	s.bokehOrbs = s.bokehOrbs[:0]
	if s.isWidget {
		return
	}
	starCount := int(math.Round(180 * clampFloat(s.budgetScale, 0.65, 1.0)))
	for i := 0; i < starCount; i++ {
		s.bgStars = append(s.bgStars, bgStar{
			x:     randRange(0, s.width),
			y:     randRange(0, s.height*0.78),
			r:     randRange(0.7, 2.3),
			phase: randRange(0, math.Pi*2),
			speed: randRange(0.7, 2.5),
			flare: rand.Float64() < 0.08,
		})
	}
	bCols := s.theme().bokeh
	bokehCount := int(math.Round(26 * clampFloat(s.budgetScale, 0.6, 1.0)))
	for i := 0; i < bokehCount; i++ {
		s.bokehOrbs = append(s.bokehOrbs, bokehOrb{
			x:     randRange(0, s.width),
			y:     randRange(0, s.height),
			r:     randRange(26, 92),
			vx:    randRange(-0.16, 0.16),
			vy:    randRange(-0.24, -0.04),
			alpha: randRange(0.05, 0.12),
			phase: randRange(0, math.Pi*2),
			color: pickRGB(bCols),
		})
	}
}

func (s *treeScene) initSnow() {
	s.snowParticles = s.snowParticles[:0]
	mult := 1.0
	if s.isWidget {
		mult = clampFloat(s.budgetScale*1.15, 0.65, 1.0)
	}
	target := int(math.Round(s.snowCount * mult))
	for i := 0; i < target; i++ {
		dl := rand.Float64()
		isBokeh := dl > 0.85
		isFlake := !isBokeh && dl > 0.68
		r := randRange(1.5, 4.2)
		vy := randRange(0.28, 0.95)
		alpha := randRange(0.24, 0.74)
		if isBokeh {
			r = randRange(6.5, 13.5)
			vy = randRange(0.55, 1.3)
			alpha = randRange(0.09, 0.22)
		}
		s.snowParticles = append(s.snowParticles, snowFlake{
			x:       randRange(0, s.width),
			y:       randRange(0, s.height),
			r:       r,
			isBokeh: isBokeh,
			isFlake: isFlake,
			vy:      vy,
			vx:      randRange(-0.25, 0.25),
			sway:    randRange(0.45, 1.5),
			phase:   randRange(0, math.Pi*2),
			alpha:   alpha,
		})
	}
}

func (s *treeScene) createTree(withSound bool) {
	s.treeParticles = s.treeParticles[:0]
	s.haloParticles = s.haloParticles[:0]
	s.fireflies = s.fireflies[:0]
	s.groundRipples = s.groundRipples[:0]
	s.baseRunes = s.baseRunes[:0]
	s.giftAnchors = s.giftAnchors[:0]
	s.lakeMist = s.lakeMist[:0]
	s.assembleTime = 0
	s.activeBudget = s.budgetScale

	t := s.theme()
	bScale := s.activeBudget

	// 1. 树叶星尘主层
	leafBase := 2250.0
	if s.isWidget {
		leafBase = 1520.0
	}
	leafCount := int(math.Round(leafBase * bScale))
	for i := 0; i < leafCount; i++ {
		hNorm := math.Pow(rand.Float64(), 0.82)
		yBase := topY + hNorm*(botY-topY)
		tierPhase := math.Mod(hNorm*8.0, 1.0)
		tierProfile := 0.72 + 0.34*math.Pow(tierPhase, 0.65)
		maxR := hNorm * baseR * tierProfile
		radial := math.Pow(rand.Float64(), 0.34)
		r := maxR * radial
		angle := rand.Float64() * math.Pi * 2
		droop := math.Pow(radial, 1.8) * (10.0 + hNorm*16.0)
		sz := randRange(2.5, 5.0)
		if radial > 0.86 {
			sz = randRange(3.8, 7.0)
		}
		s.treeParticles = append(s.treeParticles, treeParticle{
			kind:    kindLeaf,
			tx:      math.Cos(angle) * r,
			ty:      yBase + droop,
			tz:      math.Sin(angle) * r,
			hNorm:   hNorm,
			size:    sz,
			color:   pickRGB(t.leaves),
			phase:   randRange(0, math.Pi*2),
			twinkle: randRange(1.5, 3.6),
			flare:   radial > 0.94 && rand.Float64() < 0.14,
			reflect: !s.isWidget && radial > 0.76 && hNorm > 0.42 && rand.Float64() < 0.25,
			ease:    randRange(0.032, 0.062),
		})
	}

	// 2. 螺旋丝带光流层
	perStrandBase := 285.0
	if s.isWidget {
		perStrandBase = 210.0
	}
	perStrand := int(math.Round(perStrandBase * bScale))
	for strand := 0; strand < 3; strand++ {
		for i := 0; i < perStrand; i++ {
			hNorm := float64(i) / float64(max(1, perStrand-1))
			angle := hNorm*math.Pi*2*4.6 + float64(strand)*math.Pi*2/3.0
			r := (hNorm*baseR*1.07 + 8.0) + math.Sin(hNorm*18.0)*4.0
			y := topY + 8.0 + hNorm*(botY-topY-6.0)
			jitter := randRange(-2.8, 2.8)
			s.treeParticles = append(s.treeParticles, treeParticle{
				kind:    kindRibbon,
				strand:  strand,
				ribbonT: 1.0 - hNorm,
				tx:      math.Cos(angle)*r + jitter,
				ty:      y + randRange(-2.0, 2.0),
				tz:      math.Sin(angle)*r + jitter,
				hNorm:   hNorm,
				size:    randRange(4.8, 8.8),
				color:   pickRGB(t.ribbon),
				phase:   hNorm*14.0 + float64(strand)*2.1,
				twinkle: 2.4,
				reflect: !s.isWidget && i%3 == 0,
				ease:    randRange(0.035, 0.065),
			})
		}
	}

	// 3. 树身宝石装饰球
	ornBase := 160.0
	if s.isWidget {
		ornBase = 115.0
	}
	ornCount := int(math.Round(ornBase * bScale))
	for i := 0; i < ornCount; i++ {
		hNorm := randRange(0.10, 0.96)
		y := topY + hNorm*(botY-topY)
		r := hNorm * baseR * randRange(0.86, 1.06)
		angle := randRange(0, math.Pi*2)
		s.treeParticles = append(s.treeParticles, treeParticle{
			kind:    kindOrnament,
			tx:      math.Cos(angle) * r,
			ty:      y + 6.0,
			tz:      math.Sin(angle) * r,
			hNorm:   hNorm,
			size:    randRange(9.0, 15.8),
			color:   pickRGB(t.ornaments),
			phase:   randRange(0, math.Pi*2),
			twinkle: randRange(2.2, 4.4),
			flare:   rand.Float64() < 0.48,
			reflect: !s.isWidget && hNorm > 0.34,
			ease:    randRange(0.03, 0.055),
		})
	}

	// 4. 外层轻盈雪花星簇
	clBase := 78.0
	if s.isWidget {
		clBase = 48.0
	}
	clusterCount := int(math.Round(clBase * bScale))
	for i := 0; i < clusterCount; i++ {
		hNorm := randRange(0.12, 0.95)
		y := topY + hNorm*(botY-topY) + randRange(-10, 10)
		outerR := hNorm*baseR*randRange(1.10, 1.28) + randRange(12, 34)
		angle := randRange(0, math.Pi*2)
		s.treeParticles = append(s.treeParticles, treeParticle{
			kind:    kindSnowCluster,
			nonCore: true,
			tx:      math.Cos(angle) * outerR,
			ty:      y,
			tz:      math.Sin(angle) * outerR,
			hNorm:   hNorm,
			size:    randRange(13.0, 23.0),
			color:   pickRGB(t.snowCluster),
			phase:   randRange(0, math.Pi*2),
			twinkle: randRange(0.65, 1.35),
			ease:    randRange(0.028, 0.05),
		})
	}

	// 5. 树冠下方 3D 粒子礼盒簇
	giftBoxes := 8
	edgeSamples := 5
	ribSamples := 6
	if s.isWidget {
		giftBoxes = 6
		edgeSamples = 4
		ribSamples = 4
	}
	for g := 0; g < giftBoxes; g++ {
		baseAngle := float64(g)/float64(giftBoxes)*math.Pi*2 + randRange(-0.22, 0.22)
		dist := randRange(92, 188)
		cxBox := math.Cos(baseAngle) * dist
		czBox := math.Sin(baseAngle) * dist
		bw := randRange(26, 44)
		bh := randRange(22, 38)
		bd := randRange(26, 42)
		yaw := randRange(0, math.Pi*2)
		cosG, sinG := math.Cos(yaw), math.Sin(yaw)
		cIdx := g % len(t.gifts)
		boxCol := t.gifts[cIdx]
		baseY := floorY - 2.0

		s.giftAnchors = append(s.giftAnchors, giftAnchor{
			x: cxBox, y: baseY, z: czBox,
			r: max(bw, bd) * 0.92, color: boxCol, colorIdx: cIdx,
		})

		addGiftPt := func(lx, ly, lz float64, isRib bool, ptSize float64) {
			rx := lx*cosG - lz*sinG
			rz := lx*sinG + lz*cosG
			k := kindGift
			col := boxCol
			tw := randRange(0.9, 1.9)
			if isRib {
				k = kindGiftRibbon
				col = t.giftRibbon
				tw = randRange(1.8, 3.0)
			}
			s.treeParticles = append(s.treeParticles, treeParticle{
				kind:         k,
				giftColorIdx: cIdx,
				nonCore:      !isRib && rand.Float64() < 0.35,
				tx:           cxBox + rx,
				ty:           baseY - ly,
				tz:           czBox + rz,
				hNorm:        0.98,
				size:         ptSize,
				color:        col,
				phase:        randRange(0, math.Pi*2),
				twinkle:      tw,
				reflect:      !s.isWidget && ly < bh*0.45 && rand.Float64() < 0.25,
				ease:         randRange(0.035, 0.06),
			})
		}

		hw, hd := bw*0.5, bd*0.5
		edges := [][2][3]float64{
			{{-hw, 0, -hd}, {hw, 0, -hd}}, {{hw, 0, -hd}, {hw, 0, hd}},
			{{hw, 0, hd}, {-hw, 0, hd}}, {{-hw, 0, hd}, {-hw, 0, -hd}},
			{{-hw, bh, -hd}, {hw, bh, -hd}}, {{hw, bh, -hd}, {hw, bh, hd}},
			{{hw, bh, hd}, {-hw, bh, hd}}, {{-hw, bh, hd}, {-hw, bh, -hd}},
			{{-hw, 0, -hd}, {-hw, bh, -hd}}, {{hw, 0, -hd}, {hw, bh, -hd}},
			{{hw, 0, hd}, {hw, bh, hd}}, {{-hw, 0, hd}, {-hw, bh, hd}},
		}
		for _, e := range edges {
			a, b := e[0], e[1]
			for k := 0; k <= edgeSamples; k++ {
				u := float64(k) / float64(edgeSamples)
				addGiftPt(
					a[0]+(b[0]-a[0])*u+randRange(-0.8, 0.8),
					a[1]+(b[1]-a[1])*u+randRange(-0.6, 0.6),
					a[2]+(b[2]-a[2])*u+randRange(-0.8, 0.8),
					false, randRange(3.2, 5.0),
				)
			}
		}
		for k := 0; k <= ribSamples; k++ {
			u := float64(k) / float64(ribSamples)
			addGiftPt(-hw+bw*u, bh+0.8, 0, true, randRange(4.0, 5.6))
			addGiftPt(0, bh+0.8, -hd+bd*u, true, randRange(4.0, 5.6))
			addGiftPt(0, bh*u, hd+0.6, true, randRange(3.6, 5.0))
			addGiftPt(hw+0.6, bh*u, 0, true, randRange(3.6, 5.0))
		}
		for k := 0; k < 6; k++ {
			ba := float64(k) / 6.0 * math.Pi * 2
			addGiftPt(math.Cos(ba)*6.5, bh+4.5+math.Abs(math.Sin(ba))*3.5, math.Sin(ba)*4.5, true, randRange(4.6, 6.5))
		}
	}

	// 6. 树顶伯利恒之星
	starY := topY - 22.0
	for i := 0; i < 68; i++ {
		var tx, ty, tz float64
		isTip := false
		if i < 44 {
			idx := i % 8
			a0 := float64(idx)*math.Pi/4.0 - math.Pi/2.0
			a1 := float64(idx+1)*math.Pi/4.0 - math.Pi/2.0
			r0, r1 := 7.0, 7.0
			if idx%2 == 0 {
				r0 = 24.0
			}
			if (idx+1)%2 == 0 {
				r1 = 24.0
			}
			f := rand.Float64()
			tx = math.Cos(a0)*r0*(1-f) + math.Cos(a1)*r1*f + randRange(-0.8, 0.8)
			ty = starY + math.Sin(a0)*r0*(1-f) + math.Sin(a1)*r1*f + randRange(-0.8, 0.8)
			tz = randRange(-2.5, 2.5)
			isTip = i < 4
		} else if i < 60 {
			a := float64(i-44) / 16.0 * math.Pi * 2
			tx = math.Cos(a) * 30.0
			tz = math.Sin(a) * 30.0
			ty = starY + math.Sin(a*2)*4.0
		} else {
			rad := randRange(0, 7)
			th := randRange(0, math.Pi*2)
			ph := randRange(0, math.Pi)
			tx = rad * math.Sin(ph) * math.Cos(th)
			ty = starY + rad*math.Cos(ph)
			tz = rad * math.Sin(ph) * math.Sin(th)
		}
		sz := randRange(2.2, 4.2)
		if isTip {
			sz = randRange(4.4, 6.0)
		}
		s.treeParticles = append(s.treeParticles, treeParticle{
			kind:    kindStar,
			tx:      tx, ty: ty, tz: tz,
			size:    sz,
			color:   pickRGB(t.star),
			phase:   randRange(0, math.Pi*2),
			twinkle: randRange(2.6, 5.0),
			flare:   isTip,
			ease:    0.045,
		})
	}

	// 7. 环绕星尘纱幔
	haloBase := 340.0
	if s.isWidget {
		haloBase = 140.0
	}
	haloCount := int(math.Round(haloBase * bScale))
	for i := 0; i < haloCount; i++ {
		hNorm := math.Pow(rand.Float64(), 0.78)
		dir := 1.0
		if rand.Float64() >= 0.7 {
			dir = -1.0
		}
		s.haloParticles = append(s.haloParticles, haloParticle{
			angle:   randRange(0, math.Pi*2),
			r:       hNorm*baseR*randRange(1.08, 1.48) + randRange(18, 45),
			y:       topY - 14.0 + hNorm*(botY-topY+34.0),
			speed:   randRange(0.002, 0.007) * dir,
			bobAmp:  randRange(4, 15),
			size:    randRange(2.6, 6.4),
			color:   pickRGB(t.halo),
			phase:   randRange(0, math.Pi*2),
			twinkle: randRange(1.1, 2.8),
		})
	}

	// 8. 萤火流光
	ffBase := 90.0
	if s.isWidget {
		ffBase = 38.0
	}
	ffCount := int(math.Round(ffBase * bScale))
	for i := 0; i < ffCount; i++ {
		dir := 1.0
		if rand.Float64() < 0.5 {
			dir = -1.0
		}
		s.fireflies = append(s.fireflies, firefly{
			angle:   randRange(0, math.Pi*2),
			radius:  randRange(95, baseR+180),
			y:       randRange(topY-70, floorY),
			vy:      randRange(-1.0, -0.35),
			vr:      randRange(0.003, 0.011) * dir,
			size:    randRange(5.5, 13.0),
			phase:   randRange(0, math.Pi*2),
			twinkle: randRange(1.5, 3.6),
		})
	}

	// 9. 底座多层次全息星环粒子 + 涟漪 + 湖雾
	runeBase := 108.0
	if s.isWidget {
		runeBase = 64.0
	}
	runeCount := int(math.Round(runeBase * bScale))
	for i := 0; i < runeCount; i++ {
		layer := i % 2
		rad, spd, sz := 246.0, -0.0021, 5.2
		if layer == 0 {
			rad, spd, sz = 158.0, 0.0032, 4.4
		}
		s.baseRunes = append(s.baseRunes, baseRune{
			radius: rad,
			angle:  float64(i) / float64(max(1, runeCount)) * math.Pi * 2,
			speed:  spd,
			size:   sz,
			layer:  layer,
			phase:  float64(i) / float64(max(1, runeCount)) * math.Pi * 8,
		})
	}

	ripBase := 260.0
	if s.isWidget {
		ripBase = 125.0
	}
	ripCount := int(math.Round(ripBase * bScale))
	for i := 0; i < ripCount; i++ {
		ring := i % 4
		dir := -1.0
		if ring%2 == 0 {
			dir = 1.0
		}
		s.groundRipples = append(s.groundRipples, groundRipple{
			radius: 128.0 + float64(ring)*74.0 + randRange(-12, 12),
			angle:  randRange(0, math.Pi*2),
			speed:  dir * randRange(0.0014, 0.0042),
			size:   randRange(2.8, 6.2),
			phase:  randRange(0, math.Pi*2),
		})
	}

	if !s.isWidget {
		mistCount := int(math.Round(24 * bScale))
		for i := 0; i < mistCount; i++ {
			dir := -1.0
			if i%2 == 0 {
				dir = 1.0
			}
			s.lakeMist = append(s.lakeMist, lakeMist{
				angle:  float64(i)/float64(max(1, mistCount))*math.Pi*2 + randRange(-0.2, 0.2),
				radius: randRange(80, 360),
				y:      floorY - randRange(-10, 26),
				speed:  randRange(0.0008, 0.0024) * dir,
				size:   randRange(85, 175),
				alpha:  randRange(0.03, 0.068),
				phase:  randRange(0, math.Pi*2),
			})
		}
	}

	s.prepareSpiralGather(false, withSound)
}

func (s *treeScene) applyTheme() {
	t := s.theme()
	for i := range s.treeParticles {
		p := &s.treeParticles[i]
		switch p.kind {
		case kindLeaf:
			p.color = pickRGB(t.leaves)
		case kindRibbon:
			p.color = pickRGB(t.ribbon)
		case kindOrnament:
			p.color = pickRGB(t.ornaments)
		case kindSnowCluster:
			p.color = pickRGB(t.snowCluster)
		case kindGift:
			p.color = t.gifts[p.giftColorIdx%len(t.gifts)]
		case kindGiftRibbon:
			p.color = t.giftRibbon
		case kindStar:
			p.color = pickRGB(t.star)
		}
	}
	for i := range s.giftAnchors {
		s.giftAnchors[i].color = t.gifts[s.giftAnchors[i].colorIdx%len(t.gifts)]
	}
	for i := range s.haloParticles {
		s.haloParticles[i].color = pickRGB(t.halo)
	}
	for i := range s.bokehOrbs {
		s.bokehOrbs[i].color = pickRGB(t.bokeh)
	}
}

func (s *treeScene) setTheme(idx int, notify bool) {
	if idx < 0 || idx >= len(themes) {
		return
	}
	s.markInteraction()
	s.themeIdx = idx
	s.applyTheme()
	if notify && s.onToast != nil {
		s.onToast("氛围切换："+s.theme().label, false)
	}
}

func (s *treeScene) cycleTheme(notify bool) {
	s.setTheme((s.themeIdx+1)%len(themes), notify)
}

func getStairPos(prog, offsetA, offsetR, offsetY float64) (float64, float64, float64) {
	clamped := clampFloat(prog, 0, 1)
	ang := clamped*stairTurns*math.Pi*2 + offsetA
	r := max(12.0, (1.0-clamped)*baseR*1.68+34.0+offsetR)
	y := botY + 26.0 - clamped*(botY+26.0-(topY-24.0)) + offsetY
	return math.Cos(ang) * r, y, math.Sin(ang) * r
}

func (s *treeScene) prepareSpiralGather(fromCurrent, withSound bool) {
	s.scattered = false
	s.assembleTime = 0
	s.gatherNebula = fromCurrent
	s.spiralSparkles = s.spiralSparkles[:0]

	for i := range s.treeParticles {
		p := &s.treeParticles[i]
		switch p.kind {
		case kindStar:
			p.targetS = 1.0
			p.climbSpan = 0.26
		case kindGift, kindGiftRibbon:
			p.targetS = randRange(0.02, 0.14)
			p.climbSpan = randRange(0.20, 0.30)
		case kindRibbon:
			p.targetS = clampFloat(1.0-p.hNorm, 0, 0.99)
			p.climbSpan = 0.28
		default:
			p.targetS = clampFloat(1.0-p.hNorm, 0, 0.99)
			p.climbSpan = randRange(0.22, 0.34)
		}
		p.stairOffA = randRange(-0.34, 0.34)
		p.stairOffR = randRange(-28, 38)
		p.stairOffY = randRange(-10, 10)
		p.settleDur = randRange(0.42, 0.62)
		p.flightSpeed = 0

		if !fromCurrent {
			sEntry := max(0.0, p.targetS-p.climbSpan)
			p.x, p.y, p.z = getStairPos(sEntry, p.stairOffA, p.stairOffR, p.stairOffY)
			p.visAlpha = 0
			sa := randRange(0, math.Pi*2)
			sr := randRange(320, 820)
			p.sx = math.Cos(sa) * sr
			p.sz = math.Sin(sa) * sr
			p.sy = randRange(-420, 420)
		} else {
			p.gStartX, p.gStartY, p.gStartZ = p.x, p.y, p.z
			p.visAlpha = 1
		}
	}

	if withSound && s.audio != nil {
		s.audio.PlayAssemble(s.isWidget)
	}
}

func (s *treeScene) replay(fromCurrent bool) {
	s.markInteraction()
	s.prepareSpiralGather(fromCurrent, true)
}

func (s *treeScene) resetView(silent bool) {
	s.markInteraction()
	s.targetTiltX = defaultTiltX
	s.targetZoom = s.defaultZoom
	s.dragVelY = 0
	s.dragVelX = 0
	s.zoomDirty = true
	s.lastZoomSyncAt = time.Now()
	if !silent && s.onToast != nil {
		s.onToast("视角与缩放已复位", false)
	}
}

func (s *treeScene) spawnSoftBloom(x, y float64) {
	t := s.theme()
	count := 38
	if s.isWidget {
		count = 26
	}
	for i := 0; i < count && len(s.burstList) < 160; i++ {
		a := randRange(0, math.Pi*2)
		spd := randRange(0.5, 3.8)
		var col rgb3
		if rand.Float64() < 0.5 {
			col = pickRGB(t.ribbon)
		} else {
			col = pickRGB(t.ornaments)
		}
		sp := spriteGlow
		u := rand.Float64()
		if u < 0.32 {
			sp = spriteFlare
		} else if u < 0.54 {
			sp = spriteSnowflake
		}
		s.burstList = append(s.burstList, burstDust{
			x: x, y: y,
			vx: math.Cos(a) * spd, vy: math.Sin(a)*spd - 0.5,
			size: randRange(6, 17), alpha: 1, decay: randRange(0.01, 0.022),
			color: col, sprite: sp,
		})
	}
}

func (s *treeScene) applySoftTiltDelta(dy float64) {
	factor := 1.0
	if s.targetTiltX < tiltSoftMin && dy < 0 {
		over := (tiltSoftMin - s.targetTiltX) / (tiltSoftMin - tiltHardMin)
		factor = max(0.12, 1.0-over*0.85)
	} else if s.targetTiltX > tiltSoftMax && dy > 0 {
		over := (s.targetTiltX - tiltSoftMax) / (tiltHardMax - tiltSoftMax)
		factor = max(0.12, 1.0-over*0.85)
	}
	delta := dy * 0.0038 * factor
	s.targetTiltX = clampFloat(s.targetTiltX+delta, tiltHardMin, tiltHardMax)
	s.dragVelX = s.dragVelX*0.6 + delta*0.25
}

func (s *treeScene) applyZoomFactor(factor float64) {
	s.markInteraction()
	next := clampFloat(s.targetZoom*factor, s.zoomMin, s.zoomMax)
	s.targetZoom = next
	s.zoomDirty = true
	s.lastZoomSyncAt = time.Now()

	if time.Since(s.lastLimitToast) > 1200*time.Millisecond {
		if next <= s.zoomMin+0.001 && factor < 1.0 {
			s.lastLimitToast = time.Now()
			if s.onToast != nil {
				s.onToast(fmt.Sprintf("已达最小缩放 (%d%%)", int(math.Round(s.zoomMin*100))), false)
			}
		} else if next >= s.zoomMax-0.001 && factor > 1.0 {
			s.lastLimitToast = time.Now()
			if s.onToast != nil {
				s.onToast(fmt.Sprintf("已达最大缩放 (%d%%)", int(math.Round(s.zoomMax*100))), false)
			}
		}
	}
}

func (s *treeScene) handlePointer(ev ui.InputEvent) bool {
	switch ev.Kind {
	case ui.InputPointerDown:
		if ev.Button != 0 {
			return false
		}
		s.markInteraction()
		if ev.Clicks >= 2 {
			s.resetView(false)
			s.dragging = false
			return true
		}
		s.dragging = true
		s.downX, s.downY = ev.X, ev.Y
		s.lastX, s.lastY = ev.X, ev.Y
		s.dragVelY = 0
		s.dragVelX = 0
		return true

	case ui.InputPointerMove:
		s.markInteraction()
		if s.dragging {
			dx := float64(ev.X - s.lastX)
			dy := float64(ev.Y - s.lastY)
			s.lastX, s.lastY = ev.X, ev.Y
			s.rotY += dx * 0.0062
			s.dragVelY = clampFloat(s.dragVelY*0.55+dx*0.0024*0.45, -0.095, 0.095)
			s.applySoftTiltDelta(dy)
			return true
		}
		prob := 0.50
		if s.isWidget {
			prob = 0.30
		}
		if len(s.wandTrail) < 130 && rand.Float64() < prob {
			sp := spriteGlow
			if rand.Float64() < 0.24 {
				sp = spriteFlare
			}
			s.wandTrail = append(s.wandTrail, wandDust{
				x: float64(ev.X) + randRange(-4, 4),
				y: float64(ev.Y) + randRange(-4, 4),
				vx: randRange(-0.35, 0.35), vy: randRange(-0.65, 0.18),
				size: randRange(4.5, 11), alpha: 0.76,
				color: pickRGB(s.theme().ribbon), sprite: sp,
			})
		}
		return false

	case ui.InputPointerUp:
		if s.dragging {
			if !ev.Canceled && math.Hypot(float64(ev.X-s.downX), float64(ev.Y-s.downY)) < 6 {
				s.spawnSoftBloom(float64(ev.X), float64(ev.Y))
			}
			s.dragging = false
			return true
		}
		return false

	case ui.InputScroll:
		if ev.DY == 0 {
			return false
		}
		// 滚轮或触控板平滑缩放（DY > 0 向下滚动缩小，DY < 0 向上滚动放大）
		scale := 0.0028
		if ev.Precise {
			scale = 0.0036
		}
		s.applyZoomFactor(math.Exp(-float64(ev.DY) * scale))
		return true

	case ui.InputZoom:
		if ev.Scale > 0 {
			s.applyZoomFactor(float64(ev.Scale))
			return true
		}
	}
	return false
}

func (s *treeScene) project(x, y, z, cosY, sinY, cosX, sinX, cx, cy, fov float64) (sx, sy, scale, depth, camZ float64, ok bool) {
	x1 := x*cosY - z*sinY
	z1 := x*sinY + z*cosY
	y2 := y*cosX - z1*sinX
	z2 := y*sinX + z1*cosX

	camZ = 780.0 / s.zoom
	depth = camZ + z2
	if depth <= 55.0 {
		return 0, 0, 0, 0, 0, false
	}
	scale = fov / depth
	sx = cx + x1*scale
	sy = cy + y2*scale
	return sx, sy, scale, depth, camZ, true
}

func (s *treeScene) pushQuad(cx, cy, halfW, halfH float32, col rgb3, alpha, kind, rot, mode float32) {
	if alpha <= 0.004 || halfW <= 0.4 || halfH <= 0.4 {
		return
	}
	if len(s.instRects) >= shader.MaxInstances {
		return
	}
	s.instRects = append(s.instRects, ui.Rect{
		X: cx - halfW,
		Y: cy - halfH,
		W: halfW * 2,
		H: halfH * 2,
	})
	s.instData = append(s.instData, col.r, col.g, col.b, alpha, kind, rot, mode, 0)
}

func (s *treeScene) draw(p *ui.Painter, r ui.Rect) {
	s.ensureSize(float64(r.W), float64(r.H))

	now := p.Now()
	dt := 0.016
	if !s.lastFrameAt.IsZero() {
		dt = clampFloat(now.Sub(s.lastFrameAt).Seconds(), 0.004, 0.05)
	}
	s.lastFrameAt = now

	// 持久化滚轮缩放（防抖 280ms）
	if s.zoomDirty && time.Since(s.lastZoomSyncAt) > 280*time.Millisecond {
		s.zoomDirty = false
		if s.onZoomChange != nil {
			s.onZoomChange(s.targetZoom)
		}
	}

	// 计算节能档位（鼠标穿透或长时间无交互时自动平滑降级）
	idleSec := time.Since(s.lastInteractAt).Seconds()
	ecoTarget := 0.0
	if s.isWidget && s.clickThrough {
		ecoTarget = 1.0
	} else if s.isWidget && idleSec > 25 {
		ecoTarget = 0.72
	} else if !s.isWidget && idleSec > 60 {
		ecoTarget = 0.42
	}
	s.ecoLevel += (ecoTarget - s.ecoLevel) * 0.04

	// FPS 统计
	s.frames++
	if elapsed := now.Sub(s.lastFpsAt); elapsed >= 500*time.Millisecond {
		fps := int(math.Round(float64(s.frames) / elapsed.Seconds()))
		nextLabel := fmt.Sprintf("%d FPS", fps)
		if s.ecoLevel > 0.55 {
			nextLabel = fmt.Sprintf("%d FPS · 节能", fps)
		}
		changed := nextLabel != s.fpsLabel
		s.fpsLabel = nextLabel
		s.frames = 0
		s.lastFpsAt = now
		if changed && s.onFpsChange != nil {
			s.onFpsChange()
		}
	}

	if !s.paused {
		frameScale := dt * 60.0
		s.time += dt
		s.assembleTime += dt

		// 帧率无关的惯性角速度阻尼与俯仰角弹性回弹
		if !s.dragging {
			s.rotY += (0.0056*s.rotSpeed + s.dragVelY) * frameScale
			s.dragVelY *= math.Pow(0.045, dt)
			if math.Abs(s.dragVelY) < 0.00005 {
				s.dragVelY = 0
			}
			if math.Abs(s.dragVelX) > 0.00005 {
				s.targetTiltX = clampFloat(s.targetTiltX+s.dragVelX*frameScale, tiltHardMin, tiltHardMax)
				s.dragVelX *= math.Pow(0.025, dt)
			} else {
				s.dragVelX = 0
			}
			springLerp := 1.0 - math.Exp(-5.2*dt)
			if s.targetTiltX < tiltSoftMin {
				s.targetTiltX += (tiltSoftMin - s.targetTiltX) * springLerp
			} else if s.targetTiltX > tiltSoftMax {
				s.targetTiltX += (tiltSoftMax - s.targetTiltX) * springLerp
			}
		}

		s.tiltX += (s.targetTiltX - s.tiltX) * (1.0 - math.Exp(-7.5*dt))
		s.zoom += (s.targetZoom - s.zoom) * (1.0 - math.Exp(-9.0*dt))
	}

	t := s.theme()
	eco := s.ecoLevel
	w, h := float64(r.W), float64(r.H)
	ox, oy := float64(r.X), float64(r.Y)
	cx := ox + w*0.5
	cy := oy + h*0.49
	fov := min(w, h) * 1.04
	glowMode := blendAdditive
	if s.isWidget {
		cy = oy + h*0.52
		fov = min(w, h) * 1.15
		glowMode = blendWidget
	}

	// Pass 1: 主窗口夜空 + 极光 + 新月（GPU Shader 绘制；无 GPU 时回退到原生渐变保证流畅）
	if !s.isWidget {
		if p.Accelerated() {
			s.skyVals.
				Float(s.uTime, float32(s.time)).
				Float(s.uEco, float32(eco)).
				Vec3(s.uBgTop, t.bgTop.r, t.bgTop.g, t.bgTop.b).
				Vec3(s.uBgMid, t.bgMid.r, t.bgMid.g, t.bgMid.b).
				Vec3(s.uBgBot, t.bgBot.r, t.bgBot.g, t.bgBot.b).
				Vec4(s.uAurora1, t.aurora1.r, t.aurora1.g, t.aurora1.b, t.aurora1A).
				Vec4(s.uAurora2, t.aurora2.r, t.aurora2.g, t.aurora2.b, t.aurora2A).
				Vec4(s.uAurora3, t.aurora3.r, t.aurora3.g, t.aurora3.b, t.aurora3A).
				Vec3(s.uMoonCol, t.moon.r, t.moon.g, t.moon.b)
			skyShader.Draw(p, r, shader.Options{Values: s.skyVals})
		} else {
			p.FillGradient(r, ui.LinearGradient{
				Angle: 180,
				Stops: []ui.GradientStop{
					{Color: ui.RGB(uint8(t.bgTop.r*255), uint8(t.bgTop.g*255), uint8(t.bgTop.b*255)), At: 0},
					{Color: ui.RGB(uint8(t.bgMid.r*255), uint8(t.bgMid.g*255), uint8(t.bgMid.b*255)), At: 0.56},
					{Color: ui.RGB(uint8(t.bgBot.r*255), uint8(t.bgBot.g*255), uint8(t.bgBot.b*255)), At: 1},
				},
			}, 0)
		}
	}

	// Pass 2: 收集全部粒子与光晕到同一批 Instanced 数组中，最后一次性 GPU 绘制！
	s.instRects = s.instRects[:0]
	s.instData = s.instData[:0]
	frameScale := dt * 60.0
	if s.paused {
		frameScale = 0
	}

	whiteRGB := rgb3{1, 1, 1}
	starRGB := hexRGB("#eef6ff")
	iceRGB := hexRGB("#e0f2fe")

	// 背景星空、流星与柔和焦外散景
	if !s.isWidget {
		starStep := 1
		if eco > 0.35 {
			starStep = 2
		}
		for i := 0; i < len(s.bgStars); i += starStep {
			st := &s.bgStars[i]
			a := 0.20 + 0.65*(0.5+0.5*math.Sin(s.time*st.speed+st.phase))
			sz := st.r * 2.2
			sp := spriteGlow
			col := starRGB
			if st.flare {
				sz = st.r * 5.2
				sp = spriteFlare
				col = whiteRGB
			}
			s.pushQuad(float32(ox+st.x), float32(oy+st.y), float32(sz), float32(sz), col, float32(a), sp, 0, blendAdditive)
		}

		if !s.paused && eco < 0.35 && rand.Float64() < 0.0055*frameScale {
			dir := -1.0
			sx := randRange(w*0.45, w*0.92)
			if rand.Float64() < 0.5 {
				dir = 1.0
				sx = randRange(w*0.08, w*0.55)
			}
			s.comets = append(s.comets, comet{
				x: sx, y: randRange(h*0.05, h*0.28),
				vx: dir * randRange(5.5, 9.0), vy: randRange(1.6, 3.6),
				life: 1.0, color: pickRGB(t.ribbon),
			})
		}
		for i := len(s.comets) - 1; i >= 0; i-- {
			c := &s.comets[i]
			c.x += c.vx * frameScale
			c.y += c.vy * frameScale
			c.life -= 0.015 * frameScale
			if c.life <= 0 {
				s.comets = slices.Delete(s.comets, i, i+1)
				continue
			}
			if !s.paused {
				for k := 0; k < 2 && len(s.wandTrail) < 130; k++ {
					s.wandTrail = append(s.wandTrail, wandDust{
						x: c.x + randRange(-2, 2), y: c.y + randRange(-2, 2),
						vx: -c.vx*0.08 + randRange(-0.25, 0.25), vy: -c.vy*0.08 + randRange(-0.25, 0.25),
						size: randRange(3.5, 8.5), alpha: c.life * 0.7, color: c.color, sprite: spriteGlow,
					})
				}
			}
			s.pushQuad(float32(ox+c.x), float32(oy+c.y), 14, 14, whiteRGB, float32(c.life), spriteFlare, 0, blendAdditive)
		}

		bokehStep := 1
		if eco > 0.35 {
			bokehStep = 2
		}
		for i := 0; i < len(s.bokehOrbs); i += bokehStep {
			b := &s.bokehOrbs[i]
			b.x += b.vx * frameScale
			b.y += b.vy * frameScale
			if b.y < -b.r {
				b.y = h + b.r
				b.x = randRange(0, w)
			}
			if b.x < -b.r {
				b.x = w + b.r
			}
			if b.x > w+b.r {
				b.x = -b.r
			}
			pulse := b.alpha * (0.72 + 0.28*math.Sin(s.time*0.85+b.phase))
			s.pushQuad(float32(ox+b.x), float32(oy+b.y), float32(b.r), float32(b.r), b.color, float32(pulse), spriteBokeh, 0, blendAdditive)
		}
	}

	cosY, sinY := math.Cos(s.rotY), math.Sin(s.rotY)
	cosX, sinX := math.Cos(s.tiltX), math.Sin(s.tiltX)

	// 树身核心辉光 + 底座三层全息星环 + 礼盒接地柔光
	if !s.scattered {
		// 透明桌面挂件：仅在树心区域铺极轻柔且严格限制在树轮廓内的微暗托底，确保边缘完全透明无黑块
		if s.isWidget {
			if sx, sy, sc, _, _, ok := s.project(0, 36, 0, cosY, sinY, cosX, sinX, cx, cy, fov); ok {
				s.pushQuad(float32(sx), float32(sy), float32(195*sc), float32(280*sc), t.widgetShade, t.widgetShadeA*0.48, spriteSoftDisc, 0, blendNormal)
			}
		}

		breathe := 1.0 + math.Sin(s.time*1.1)*0.06
		spineLayers := [3]struct{ y, r, a float64 }{
			{topY + 90, 105, 0.12},
			{10, 195, 0.15},
			{botY - 75, 255, 0.14},
		}
		wBoost := 1.0
		if s.isWidget {
			wBoost = 1.25
		}
		for i, l := range spineLayers {
			if eco > 0.8 && i == 0 {
				continue
			}
			if sx, sy, sc, _, _, ok := s.project(0, l.y, 0, cosY, sinY, cosX, sinX, cx, cy, fov); ok {
				rad := float32(l.r * sc * breathe)
				s.pushQuad(float32(sx), float32(sy), rad, rad, t.ring, float32(l.a*wBoost*(1-eco*0.18)), spriteSoftDisc, 0, glowMode)
				s.pushQuad(float32(sx), float32(sy), rad*1.12, rad*1.12, t.mist, float32(l.a*0.44*(1-eco*0.25)), spriteSoftDisc, 0, glowMode)
			}
		}

		if sx, sy, sc, _, _, ok := s.project(0, floorY, 0, cosY, sinY, cosX, sinX, cx, cy, fov); ok {
			perspY := clampFloat(0.16+math.Abs(sinX)*0.56, 0.16, 0.56)
			basePulse := 0.96 + 0.04*math.Sin(s.time*1.4)
			baseRad := float32(305 * sc * basePulse)
			discA := 0.20
			innerA := 0.22
			outerA := 0.15
			if s.isWidget {
				discA, innerA, outerA = 0.28, 0.26, 0.18
			}
			s.pushQuad(float32(sx), float32(sy), baseRad, baseRad*float32(perspY), t.ring, float32(discA*(1-eco*0.2)), spriteSoftDisc, 0, glowMode)

			innerR := float32(162 * sc * (0.98 + 0.02*math.Sin(s.time*1.8)))
			s.pushQuad(float32(sx), float32(sy), innerR, innerR*float32(perspY), t.ring, float32(innerA*(1-eco*0.25)), spriteRing, 0, glowMode)

			if eco < 0.85 {
				outerR := float32(250 * sc * (0.98 + 0.02*math.Cos(s.time*1.2)))
				s.pushQuad(float32(sx), float32(sy), outerR, outerR*float32(perspY), t.mist, float32(outerA*(1-eco*0.3)), spriteRing, 0, glowMode)
			}

			giftFade := clampFloat((s.assembleTime-0.35)*0.9, 0, 1)
			if giftFade > 0.01 {
				for g := range s.giftAnchors {
					if eco > 0.85 && g%2 == 1 {
						continue
					}
					ga := &s.giftAnchors[g]
					if gx, gy, gsc, _, _, gok := s.project(ga.x, ga.y, ga.z, cosY, sinY, cosX, sinX, cx, cy, fov); gok {
						gr := float32(ga.r * gsc)
						s.pushQuad(float32(gx), float32(gy), gr, gr*float32(perspY*1.2), ga.color, float32(0.24*giftFade*(1-eco*0.25)), spriteSoftDisc, 0, glowMode)
					}
				}
			}
		}
	}

	// 湖面薄雾
	if !s.isWidget && eco < 0.75 {
		mistStep := 1
		if eco > 0.3 {
			mistStep = 2
		}
		for i := 0; i < len(s.lakeMist); i += mistStep {
			m := &s.lakeMist[i]
			m.angle += m.speed * frameScale
			if sx, sy, sc, _, _, ok := s.project(math.Cos(m.angle)*m.radius, m.y, math.Sin(m.angle)*m.radius, cosY, sinY, cosX, sinX, cx, cy, fov); ok {
				sz := float32(m.size * sc)
				a := m.alpha * (0.75 + 0.25*math.Sin(s.time*0.7+m.phase))
				if s.scattered {
					a *= 0.35
				}
				s.pushQuad(float32(sx), float32(sy), sz, sz*0.42, t.mist, float32(a), spriteBokeh, 0, blendAdditive)
			}
		}
	}

	// 底座中圈星符光点 + 外圈涟漪
	runeStep := 1
	if eco > 0.7 {
		runeStep = 2
	}
	for i := 0; i < len(s.baseRunes); i += runeStep {
		rn := &s.baseRunes[i]
		rn.angle += rn.speed * max(0.35, s.rotSpeed) * frameScale
		yOff := 0.0
		if rn.layer == 0 {
			yOff = 3.0
		}
		if sx, sy, sc, dp, cz, ok := s.project(math.Cos(rn.angle)*rn.radius, floorY-yOff, math.Sin(rn.angle)*rn.radius, cosY, sinY, cosX, sinX, cx, cy, fov); ok {
			pulse := 0.24 + 0.36*(0.5+0.5*math.Sin(s.time*1.6+rn.phase))
			depthFade := clampFloat(1.18-(dp-cz)/620.0, 0.38, 1.15)
			a := pulse * depthFade * (1 - eco*0.25)
			if s.scattered {
				a = pulse * 0.18 * (1 - eco*0.25)
			}
			sz := float32(rn.size * sc)
			s.pushQuad(float32(sx), float32(sy), sz, sz, t.ring, float32(a), spriteGlow, 0, glowMode)
		}
	}

	ripStep := 1
	if eco > 0.65 {
		ripStep = 2
	}
	for i := 0; i < len(s.groundRipples); i += ripStep {
		gp := &s.groundRipples[i]
		gp.angle += gp.speed * max(0.35, s.rotSpeed) * frameScale
		if sx, sy, sc, _, _, ok := s.project(math.Cos(gp.angle)*gp.radius, floorY, math.Sin(gp.angle)*gp.radius, cosY, sinY, cosX, sinX, cx, cy, fov); ok {
			a := (0.14 + 0.20*math.Sin(s.time*1.8+gp.phase)) * min(1.0, sc) * (1 - eco*0.2)
			if s.scattered {
				a *= 0.2
			}
			sz := float32(gp.size * sc)
			s.pushQuad(float32(sx), float32(sy), sz, sz, t.ring, float32(a), spriteGlow, 0, glowMode)
		}
	}

	// 螺旋汇聚拖尾微星尘
	waveS := s.assembleTime / stairClimbDur
	if !s.paused && !s.scattered && waveS >= 0 && waveS <= 1.03 {
		headS := min(1.0, waveS)
		emit := 8
		if eco > 0.6 {
			emit = 4
		}
		for k := 0; k < emit; k++ {
			sx, sy, sz := getStairPos(max(0.0, headS-randRange(0, 0.045)), randRange(-0.26, 0.26), randRange(-26, 26), randRange(-8, 8))
			s.spiralSparkles = append(s.spiralSparkles, spiralSparkle{
				x: sx, y: sy, z: sz, vy: randRange(-0.2, 0.15),
				size: randRange(3.5, 7.8), alpha: randRange(0.55, 0.9), color: pickRGB(t.ribbon),
			})
		}
	}

	// 更新与投影主树粒子
	s.renderIdx = s.renderIdx[:0]
	s.reflectIdx = s.reflectIdx[:0]
	for idx := range s.treeParticles {
		p := &s.treeParticles[idx]
		if eco > 0.65 && p.nonCore && idx%2 == 1 {
			continue
		}
		p.flightSpeed = 0

		if s.scattered {
			p.visAlpha = 1
			if !s.paused {
				orbit := 0.0045 * frameScale
				cosO, sinO := math.Cos(orbit), math.Sin(orbit)
				p.sx, p.sz = p.sx*cosO-p.sz*sinO, p.sx*sinO+p.sz*cosO
				dx, dy, dz := p.sx-p.x, p.sy-p.y, p.sz-p.z
				distXZ := math.Hypot(dx, dz)
				unwind := min(0.06, distXZ*0.00018) * frameScale
				easeStep := 1.0 - math.Pow(1.0-p.ease, frameScale)
				p.x += dx*easeStep + dz*unwind
				p.z += dz*easeStep - dx*unwind
				p.y += dy * easeStep
				p.flightSpeed = min(1.0, distXZ/260.0)
			}
		} else if !s.gatherNebula {
			sStart := max(0.0, p.targetS-p.climbSpan)
			if waveS < sStart {
				p.visAlpha = 0
				continue
			} else if waveS < p.targetS {
				climbU := (waveS - sStart) / max(0.001, p.targetS-sStart)
				curS := sStart + (p.targetS-sStart)*climbU
				p.x, p.y, p.z = getStairPos(curS, p.stairOffA, p.stairOffR, p.stairOffY)
				p.visAlpha = min(1.0, climbU*4.5)
				p.flightSpeed = 1
			} else {
				settleElapsed := s.assembleTime - p.targetS*stairClimbDur
				p.visAlpha = 1
				if settleElapsed < p.settleDur {
					u := settleElapsed / p.settleDur
					e := 1.0 - math.Pow(1.0-u, 3)
					ex, ey, ez := getStairPos(p.targetS, p.stairOffA, p.stairOffR, p.stairOffY)
					p.x = ex + (p.tx-ex)*e
					p.y = ey + (p.ty-ey)*e
					p.z = ez + (p.tz-ez)*e
					p.flightSpeed = 1.0 - e
				} else {
					p.x, p.y, p.z = p.tx, p.ty, p.tz
				}
			}
		} else {
			p.visAlpha = 1
			sJoin := max(0.0, p.targetS-p.climbSpan*1.15)
			sPull := max(0.0, sJoin-0.22)
			if waveS < sPull {
				if !s.paused {
					pre := 0.006 * frameScale
					cosP, sinP := math.Cos(pre), math.Sin(pre)
					p.gStartX, p.gStartZ = p.gStartX*cosP-p.gStartZ*sinP, p.gStartX*sinP+p.gStartZ*cosP
				}
				p.x, p.y, p.z = p.gStartX, p.gStartY, p.gStartZ
			} else if waveS < p.targetS {
				joinU := min(1.0, (waveS-sPull)/max(0.06, sJoin-sPull+0.14))
				eJoin := 1.0 - math.Pow(1.0-joinU, 2.5)
				curS := min(p.targetS, max(sJoin, waveS))
				stx, sty, stz := getStairPos(curS, p.stairOffA, p.stairOffR, p.stairOffY)
				p.x = p.gStartX + (stx-p.gStartX)*eJoin
				p.y = p.gStartY + (sty-p.gStartY)*eJoin
				p.z = p.gStartZ + (stz-p.gStartZ)*eJoin
				p.flightSpeed = math.Sin(joinU * math.Pi * 0.5)
			} else {
				settleElapsed := s.assembleTime - p.targetS*stairClimbDur
				if settleElapsed < p.settleDur {
					u := settleElapsed / p.settleDur
					e := 1.0 - math.Pow(1.0-u, 3)
					ex, ey, ez := getStairPos(p.targetS, p.stairOffA, p.stairOffR, p.stairOffY)
					p.x = ex + (p.tx-ex)*e
					p.y = ey + (p.ty-ey)*e
					p.z = ez + (p.tz-ez)*e
					p.flightSpeed = 1.0 - e
				} else {
					p.x, p.y, p.z = p.tx, p.ty, p.tz
				}
			}
		}

		driftBase := 1.45
		freqX, freqY := 1.05, 0.85
		if p.kind == kindGift || p.kind == kindGiftRibbon {
			driftBase = 0.35
		} else if p.kind == kindSnowCluster {
			driftBase = 3.2
			freqX, freqY = 0.65, 0.52
		}
		drift := driftBase * (1.0 - p.flightSpeed)
		if s.scattered {
			drift = 15.0
		}
		px := p.x + math.Sin(s.time*freqX+p.phase)*drift
		py := p.y + math.Cos(s.time*freqY+p.phase)*drift*0.6
		pz := p.z

		sx, sy, sc, dp, cz, ok := s.project(px, py, pz, cosY, sinY, cosX, sinX, cx, cy, fov)
		if !ok {
			continue
		}
		p.psx, p.psy, p.pscale, p.pdepth, p.pcamZ = sx, sy, sc, dp, cz
		s.renderIdx = append(s.renderIdx, idx)

		if !s.scattered && eco < 0.5 && p.reflect && p.flightSpeed < 0.35 {
			mirrorY := floorY + (floorY-py)*0.44
			rippleX := px + math.Sin(s.time*2.4+py*0.04)*4.0
			if rsx, rsy, rsc, _, _, rok := s.project(rippleX, mirrorY, pz, cosY, sinY, cosX, sinX, cx, cy, fov); rok {
				p.rsx, p.rsy, p.rscale = rsx, rsy, rsc
				s.reflectIdx = append(s.reflectIdx, idx)
			}
		}
	}

	// 水面倒影
	for _, idx := range s.reflectIdx {
		p := &s.treeParticles[idx]
		sz := float32(p.size * p.rscale * 1.25)
		s.pushQuad(float32(p.rsx), float32(p.rsy), sz, sz*0.52, p.color, float32(0.18*min(1.0, p.rscale)), spriteBokeh, 0, blendAdditive)
	}

	// 螺旋拖尾星尘
	for i := len(s.spiralSparkles) - 1; i >= 0; i-- {
		spk := &s.spiralSparkles[i]
		spk.y += spk.vy * frameScale
		spk.alpha -= 0.022 * frameScale
		if spk.alpha <= 0 {
			s.spiralSparkles = slices.Delete(s.spiralSparkles, i, i+1)
			continue
		}
		if sx, sy, sc, _, _, ok := s.project(spk.x, spk.y, spk.z, cosY, sinY, cosX, sinX, cx, cy, fov); ok {
			sz := float32(spk.size * sc)
			s.pushQuad(float32(sx), float32(sy), sz, sz, spk.color, float32(spk.alpha*min(1.0, sc)), spriteGlow, 0, glowMode)
		}
	}

	// 按深度从远到近排序主树粒子
	slices.SortFunc(s.renderIdx, func(a, b int) int {
		da, db := s.treeParticles[a].pdepth, s.treeParticles[b].pdepth
		if da > db {
			return -1
		}
		if da < db {
			return 1
		}
		return 0
	})

	breathWaveY := 1.0 - math.Mod(s.time*0.24, 1.4)
	flowSpeed := 0.34 * max(0.45, s.rotSpeed)

	for _, idx := range s.renderIdx {
		p := &s.treeParticles[idx]
		waveDist := math.Abs(p.hNorm - breathWaveY)
		auroraBoost := 1.0
		if waveDist < 0.16 {
			auroraBoost = 1.0 + (1.0-waveDist/0.16)*0.38
		}

		// 近景 / 中景 / 远景分层电影感
		depthNorm := (p.pdepth - p.pcamZ) / 260.0
		isNear := depthNorm < -0.25
		isFar := depthNorm > 0.35
		depthFreq := 1.04
		depthSize := 1.0
		depthAlpha := 1.0
		if isNear {
			depthFreq = 0.78
			depthSize = 1.0 + min(0.28, (-depthNorm-0.25)*0.26)
			depthAlpha = 1.06
		} else if isFar {
			depthFreq = 0.62
			depthSize = max(0.76, 1.0-(depthNorm-0.35)*0.18)
			depthAlpha = max(0.56, 1.0-(depthNorm-0.35)*0.34)
		}

		// 丝带光点流：每条丝带 2 股非对称彗尾光脉冲沿路径顺滑流动
		ribbonBoost := 1.0
		ribbonAlpha := 1.0
		ribbonHeadFlare := false
		if p.kind == kindRibbon {
			maxPulse := 0.0
			basePhase := math.Mod(s.time*flowSpeed+float64(p.strand)*0.3333, 1.0)
			for k := 0; k < 2; k++ {
				head := math.Mod(basePhase+float64(k)*0.5, 1.0)
				behind := math.Mod(head-p.ribbonT+1.0, 1.0)
				pulse := 0.0
				if behind < 0.16 {
					pulse = math.Pow(1.0-behind/0.16, 2.15)
				} else if behind > 0.965 {
					pulse = (behind - 0.965) / 0.035
				}
				if pulse > maxPulse {
					maxPulse = pulse
				}
			}
			ribbonBoost = 0.82 + maxPulse*0.72
			ribbonAlpha = 0.48 + maxPulse*0.68
			ribbonHeadFlare = maxPulse > 0.86 && !isFar
		}

		twinkle := 0.6 + 0.4*math.Sin(s.time*p.twinkle*depthFreq+p.phase)
		focusOffset := math.Abs(p.pdepth-p.pcamZ) / 280.0
		isFront := p.pdepth < p.pcamZ-35.0
		isSoftBokeh := !p.flare && p.kind != kindSnowCluster && focusOffset > 0.74 && (p.kind == kindOrnament || p.kind == kindLeaf)
		dofExpand := 1.0
		if isSoftBokeh {
			dofExpand = 1.0 + (focusOffset-0.74)*0.68
		}

		tipDamp := 1.0
		if p.kind != kindStar && p.kind != kindGift && p.kind != kindGiftRibbon {
			tipDamp = 0.44 + 0.56*min(1.0, p.hNorm/0.28)
		}
		tipSize := 1.0
		if p.kind == kindRibbon {
			tipSize = 0.64 + 0.36*min(1.0, p.hNorm/0.30)
		}

		specFlare := ribbonHeadFlare || (isFront && twinkle > 0.93 && p.kind == kindOrnament)
		specMul := 1.0
		if specFlare {
			specMul = 1.24
		}
		sz := max(1.5, p.size*p.pscale*depthSize*ribbonBoost*auroraBoost*dofExpand*tipSize*specMul)

		sp := spriteGlow
		rot := float32(0)
		if p.kind == kindSnowCluster {
			sp = spriteSnowflake
			rot = float32(s.time*0.25 + p.phase)
		} else if p.flare || specFlare {
			sp = spriteFlare
		} else if isSoftBokeh {
			sp = spriteBokeh
		}

		baseAlpha := 0.88
		switch p.kind {
		case kindStar:
			baseAlpha = 0.50
		case kindSnowCluster:
			baseAlpha = 0.78
		case kindGift:
			baseAlpha = 0.78
		case kindGiftRibbon:
			baseAlpha = 0.94
		case kindLeaf:
			if isSoftBokeh {
				baseAlpha = 0.58
			} else {
				baseAlpha = 0.80
			}
		default:
			if isSoftBokeh {
				baseAlpha = 0.58
			}
		}

		boostA := 1.0
		if auroraBoost > 1.0 {
			boostA = 1.08
		}
		a := min(1.0, twinkle*baseAlpha*ribbonAlpha*depthAlpha*tipDamp*boostA*p.visAlpha)
		col := p.color
		if ribbonHeadFlare {
			col = whiteRGB
		}
		s.pushQuad(float32(p.psx), float32(p.psy), float32(sz), float32(sz), col, float32(a), sp, rot, glowMode)
	}

	// 树身环绕星尘纱幔
	if !s.scattered {
		veilFade := clampFloat((s.assembleTime-0.8)*0.6, 0, 1)
		haloStep := 1
		if eco > 0.75 {
			haloStep = 3
		} else if eco > 0.35 {
			haloStep = 2
		}
		for i := 0; i < len(s.haloParticles); i += haloStep {
			hp := &s.haloParticles[i]
			hp.angle += hp.speed * max(0.4, s.rotSpeed) * frameScale
			hy := hp.y + math.Sin(s.time*0.8+hp.phase)*hp.bobAmp
			if sx, sy, sc, _, _, ok := s.project(math.Cos(hp.angle)*hp.r, hy, math.Sin(hp.angle)*hp.r, cosY, sinY, cosX, sinX, cx, cy, fov); ok {
				tw := 0.25 + 0.55*(0.5+0.5*math.Sin(s.time*hp.twinkle+hp.phase))
				sz := float32(hp.size * sc)
				s.pushQuad(float32(sx), float32(sy), sz, sz, hp.color, float32(tw*0.52*veilFade), spriteGlow, 0, glowMode)
			}
		}
	}

	// 树顶伯利恒之星辉光（主十字星芒 + 对角反旋星芒）
	if !s.scattered && s.assembleTime > stairClimbDur-0.15 {
		if sx, sy, sc, _, _, ok := s.project(0, topY-22, 0, cosY, sinY, cosX, sinX, cx, cy, fov); ok {
			fadeIn := min(1.0, (s.assembleTime-(stairClimbDur-0.15))*1.1)
			pulse := 1.0 + math.Sin(s.time*2.4)*0.1
			haloSz := float32(48 * sc * pulse)
			s.pushQuad(float32(sx), float32(sy), haloSz*0.70, haloSz*0.70, t.star[2], float32(0.18*fadeIn), spriteBokeh, 0, glowMode)
			s.pushQuad(float32(sx), float32(sy), haloSz, haloSz, t.star[1], float32(0.46*fadeIn), spriteFlare, float32(math.Sin(s.time*0.45)*0.08), glowMode)
			s.pushQuad(float32(sx), float32(sy), haloSz*0.64, haloSz*0.64, t.star[0], float32(0.24*fadeIn), spriteFlare, float32(math.Pi/4+math.Cos(s.time*0.6)*0.12), glowMode)

			prob := 0.26
			if s.isWidget {
				prob = 0.16
			}
			if !s.paused && eco < 0.7 && rand.Float64() < prob*frameScale {
				s.spiralSparkles = append(s.spiralSparkles, spiralSparkle{
					x: randRange(-16, 16), y: topY - 14 + randRange(-6, 6), z: randRange(-16, 16),
					vy: randRange(0.35, 0.95), size: randRange(2.4, 5.2), alpha: randRange(0.45, 0.78),
					color: pickRGB(t.star),
				})
			}
		}
	}

	// 萤火流光
	ffStep := 1
	if eco > 0.75 {
		ffStep = 3
	} else if eco > 0.35 {
		ffStep = 2
	}
	for i := 0; i < len(s.fireflies); i += ffStep {
		f := &s.fireflies[i]
		f.y += f.vy * frameScale
		f.angle += f.vr * frameScale
		if f.y < topY-75 {
			f.y = floorY
			f.radius = randRange(70, baseR+150)
		}
		if sx, sy, sc, _, _, ok := s.project(math.Cos(f.angle)*f.radius, f.y, math.Sin(f.angle)*f.radius, cosY, sinY, cosX, sinX, cx, cy, fov); ok {
			a := 0.24 + 0.60*(0.5+0.5*math.Sin(s.time*f.twinkle+f.phase))
			sz := float32(f.size * sc)
			s.pushQuad(float32(sx), float32(sy), sz, sz, t.firefly, float32(a), spriteGlow, 0, glowMode)
		}
	}

	// 漫天雪舞（含六角雪花结晶 + 散景雪斑 + 微雪尘）
	snowStep := 1
	if eco > 0.75 {
		snowStep = 3
	} else if eco > 0.35 {
		snowStep = 2
	}
	for i := 0; i < len(s.snowParticles); i += snowStep {
		sn := &s.snowParticles[i]
		sn.y += sn.vy * frameScale
		sn.x += (sn.vx + math.Sin(s.time*sn.sway+sn.phase)*0.45) * frameScale
		if sn.y > h+20 {
			sn.y = -20
			sn.x = randRange(0, w)
		}
		if sn.x < -20 {
			sn.x = w + 20
		}
		if sn.x > w+20 {
			sn.x = -20
		}
		sp := spriteGlow
		col := whiteRGB
		sz := float32(sn.r * 2.1)
		rot := float32(0)
		if sn.isBokeh {
			sp = spriteBokeh
			col = iceRGB
			sz = float32(sn.r * 2.4)
		} else if sn.isFlake {
			sp = spriteSnowflake
			sz = float32(sn.r * 2.8)
			rot = float32(s.time*0.4 + sn.phase)
		}
		s.pushQuad(float32(ox+sn.x), float32(oy+sn.y), sz, sz, col, float32(sn.alpha), sp, rot, glowMode)
	}

	// 鼠标仙女棒星尘拖尾
	for i := len(s.wandTrail) - 1; i >= 0; i-- {
		wt := &s.wandTrail[i]
		wt.x += wt.vx * frameScale
		wt.y += wt.vy * frameScale
		wt.alpha -= 0.022 * frameScale
		if wt.alpha <= 0 {
			s.wandTrail = slices.Delete(s.wandTrail, i, i+1)
			continue
		}
		s.pushQuad(float32(ox+wt.x), float32(oy+wt.y), float32(wt.size), float32(wt.size), wt.color, float32(wt.alpha), wt.sprite, 0, glowMode)
	}

	// 单击绽放柔光星花
	for i := len(s.burstList) - 1; i >= 0; i-- {
		b := &s.burstList[i]
		b.x += b.vx * frameScale
		b.y += b.vy * frameScale
		b.vy += 0.025 * frameScale
		drag := math.Pow(0.985, frameScale)
		b.vx *= drag
		b.vy *= drag
		b.alpha -= b.decay * frameScale
		if b.alpha <= 0 {
			s.burstList = slices.Delete(s.burstList, i, i+1)
			continue
		}
		s.pushQuad(float32(ox+b.x), float32(oy+b.y), float32(b.size), float32(b.size), b.color, float32(b.alpha), b.sprite, 0, glowMode)
	}

	// 单次 GPU Instanced Draw 渲染全部粒子与光晕！（无 GPU 时走轻量化圆点回退）
	if len(s.instRects) > 0 {
		if p.Accelerated() {
			particleShader.DrawInstances(p, shader.Instances{
				Rects:  s.instRects,
				Data:   s.instData,
				Stride: instanceStride,
			}, shader.Options{})
		} else {
			for i := 0; i < len(s.instRects); i += 4 {
				rc := s.instRects[i]
				off := i * instanceStride
				col := ui.RGBA(
					uint8(clampFloat(float64(s.instData[off])*255, 0, 255)),
					uint8(clampFloat(float64(s.instData[off+1])*255, 0, 255)),
					uint8(clampFloat(float64(s.instData[off+2])*255, 0, 255)),
					s.instData[off+3],
				)
				p.Fill(rc, col, rc.W*0.5)
			}
		}
	}

	// 驱动下一帧渲染（挂件节能模式自动降帧到 30/36 FPS）
	if !s.paused {
		if s.isWidget && s.ecoLevel > 0.85 {
			p.AnimationFrameRate(30)
		} else if s.isWidget && s.ecoLevel > 0.45 {
			p.AnimationFrameRate(36)
		} else {
			p.AnimationFrame()
		}
	}
}
