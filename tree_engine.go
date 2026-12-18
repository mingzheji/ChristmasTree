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

//go:embed shaders/post.kage
var postShaderSrc string

var (
	skyShader      = shader.MustCompile(skyShaderSrc)
	particleShader = shader.MustCompile(particleShaderSrc)
	postShader     = shader.MustCompile(postShaderSrc)
)

const (
	spriteGlow       float32 = 0
	spriteFlare      float32 = 1
	spriteBokeh      float32 = 2
	spriteSnowflake  float32 = 3
	spriteSoftDisc   float32 = 4
	spriteRing       float32 = 5
	spriteAnamorphic float32 = 6
	spriteStreak     float32 = 7
	spriteMandala    float32 = 8
	spriteThread     float32 = 9
	spriteShard      float32 = 10

	blendAdditive float32 = 0
	blendWidget   float32 = 1
	blendNormal   float32 = 2

	themeTransitionDur = 0.75

	treeH       = 640.0
	baseR       = 290.0
	canopyBulge = 0.32
	ribbonReach = 0.95
	topY        = -treeH * 0.55
	botY        = treeH * 0.45
	floorY      = botY + 34.0

	stairTurns      = 5.5
	gatherPrelude   = 0.85
	stairClimbDur   = 3.05
	gatherWaveExp   = 1.6
	waveEndAt       = gatherPrelude + stairClimbDur
	shatterAt       = waveEndAt + 0.38
	implodeAt       = shatterAt + 0.82
	starIgnition    = implodeAt + 0.44
	igniteSweepDur  = 0.95
	stageFloor      = 0.09
	stageRevealDur  = 1.6
	nebulaOrbitRate = 0.27
	gatherDoneAt    = starIgnition + igniteSweepDur*1.08 + 0.2

	defaultTiltX = 0.12
	tiltSoftMin  = -0.22
	tiltSoftMax  = 0.42
	tiltHardMin  = -0.36
	tiltHardMax  = 0.56

	instanceStride = 8
	depthBinCount  = 1024
)

type rgb3 struct {
	r, g, b float32
}

func lerpF32(a, b, t float32) float32 {
	if t <= 0 {
		return a
	}
	if t >= 1 {
		return b
	}
	return a + (b-a)*t
}

func lerpRGB(a, b rgb3, t float32) rgb3 {
	if t <= 0 {
		return a
	}
	if t >= 1 {
		return b
	}
	return rgb3{
		r: a.r + (b.r-a.r)*t,
		g: a.g + (b.g-a.g)*t,
		b: a.b + (b.b-a.b)*t,
	}
}

type themeVisuals struct {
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
	star         [3]rgb3
	firefly      rgb3
	ring         rgb3
	mist         rgb3
	widgetShade  rgb3
	widgetShadeA float32
}

func visualsFromTheme(t *themeConfig, light bool) themeVisuals {
	v := themeVisuals{
		bgTop:        t.bgTop,
		bgMid:        t.bgMid,
		bgBot:        t.bgBot,
		aurora1:      t.aurora1,
		aurora1A:     t.aurora1A,
		aurora2:      t.aurora2,
		aurora2A:     t.aurora2A,
		aurora3:      t.aurora3,
		aurora3A:     t.aurora3A,
		moon:         t.moon,
		firefly:      t.firefly,
		ring:         t.ring,
		mist:         t.mist,
		widgetShade:  t.widgetShade,
		widgetShadeA: t.widgetShadeA,
	}
	stars := t.star
	if light {
		v.firefly = t.light.firefly
		v.ring = t.light.ring
		v.mist = t.light.mist
		stars = t.light.star
	}
	for i := 0; i < 3 && i < len(stars); i++ {
		v.star[i] = stars[i]
	}
	return v
}

func lerpThemeVisuals(a, b themeVisuals, u float32) themeVisuals {
	return themeVisuals{
		bgTop:        lerpRGB(a.bgTop, b.bgTop, u),
		bgMid:        lerpRGB(a.bgMid, b.bgMid, u),
		bgBot:        lerpRGB(a.bgBot, b.bgBot, u),
		aurora1:      lerpRGB(a.aurora1, b.aurora1, u),
		aurora1A:     lerpF32(a.aurora1A, b.aurora1A, u),
		aurora2:      lerpRGB(a.aurora2, b.aurora2, u),
		aurora2A:     lerpF32(a.aurora2A, b.aurora2A, u),
		aurora3:      lerpRGB(a.aurora3, b.aurora3, u),
		aurora3A:     lerpF32(a.aurora3A, b.aurora3A, u),
		moon:         lerpRGB(a.moon, b.moon, u),
		star:         [3]rgb3{lerpRGB(a.star[0], b.star[0], u), lerpRGB(a.star[1], b.star[1], u), lerpRGB(a.star[2], b.star[2], u)},
		firefly:      lerpRGB(a.firefly, b.firefly, u),
		ring:         lerpRGB(a.ring, b.ring, u),
		mist:         lerpRGB(a.mist, b.mist, u),
		widgetShade:  lerpRGB(a.widgetShade, b.widgetShade, u),
		widgetShadeA: lerpF32(a.widgetShadeA, b.widgetShadeA, u),
	}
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

type lightPalette struct {
	leaves      []rgb3
	ribbon      []rgb3
	ornaments   []rgb3
	snowCluster []rgb3
	gifts       []rgb3
	giftRibbon  rgb3
	halo        []rgb3
	star        []rgb3
	firefly     rgb3
	ring        rgb3
	mist        rgb3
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
	light        lightPalette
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
		bgMid:        hexRGB("#081535"),
		bgBot:        hexRGB("#040712"),
		aurora1:      hexRGB("#14ffd9"), aurora1A: 0.13,
		aurora2: hexRGB("#8262ff"), aurora2A: 0.13,
		aurora3: hexRGB("#308aff"), aurora3A: 0.09,
		moon:        hexRGB("#fff8e7"),
		leaves:      hexSlice("#009981", "#02d3ac", "#2bdbcc", "#1077ac", "#68ffce", "#ffad34"),
		ribbon:      hexSlice("#ffdc76", "#ffb52b", "#ff9428", "#ffce69"),
		ornaments:   hexSlice("#ffbf38", "#ff5334", "#ffaf36", "#fff2ba", "#ff7742"),
		snowCluster: hexSlice("#ffffff", "#fef9e7", "#e0f2fe", "#fde68a"),
		gifts:       hexSlice("#f59e0b", "#fb7185", "#38bdf8", "#fde68a"),
		giftRibbon:  hexRGB("#fffbeb"),
		halo:        hexSlice("#fffbeb", "#fde68a", "#bae6fd"),
		star:        hexSlice("#ffffff", "#fffbe6", "#fde08d"),
		firefly:     hexRGB("#fde68a"),
		ring:        hexRGB("#ffab39"),
		mist:        hexRGB("#36dcca"),
		bokeh:       hexSlice("#fde68a", "#93c5fd", "#fbcfe8", "#5eead4"),
		widgetShade: hexRGB("#060a1a"), widgetShadeA: 0.50,
		light: lightPalette{
			leaves:      hexSlice("#047857", "#059669", "#0f766e", "#15803d", "#d97706", "#b45309"),
			ribbon:      hexSlice("#d97706", "#f59e0b", "#b45309", "#ca8a04"),
			ornaments:   hexSlice("#dc2626", "#e11d48", "#d97706", "#2563eb", "#9333ea"),
			snowCluster: hexSlice("#0284c7", "#0369a1", "#0ea5e9", "#d97706"),
			gifts:       hexSlice("#dc2626", "#2563eb", "#d97706", "#059669"),
			giftRibbon:  hexRGB("#b45309"),
			halo:        hexSlice("#d97706", "#059669", "#0284c7"),
			star:        hexSlice("#f59e0b", "#d97706", "#b45309"),
			firefly:     hexRGB("#d97706"),
			ring:        hexRGB("#b45309"),
			mist:        hexRGB("#0d9488"),
		},
	},
	{
		key:          "midnight",
		label:        "午夜蓝星",
		swatchColors: [3]ui.Color{ui.Hex("#ffffff"), ui.Hex("#60a5fa"), ui.Hex("#1d4ed8")},
		bgTop:        hexRGB("#020512"),
		bgMid:        hexRGB("#071535"),
		bgBot:        hexRGB("#02040d"),
		aurora1:      hexRGB("#38bdf8"), aurora1A: 0.14,
		aurora2: hexRGB("#6366f1"), aurora2A: 0.11,
		aurora3: hexRGB("#fde094"), aurora3A: 0.07,
		moon:        hexRGB("#f0f7ff"),
		leaves:      hexSlice("#ffffff", "#e0f2fe", "#93c5fd", "#60a5fa", "#38bdf8", "#dbeafe"),
		ribbon:      hexSlice("#ffffff", "#e0f2fe", "#bae6fd", "#fef3c7"),
		ornaments:   hexSlice("#ffffff", "#fde68a", "#7dd3fc", "#c4b5fd", "#f0f9ff"),
		snowCluster: hexSlice("#ffffff", "#e0f2fe", "#bae6fd", "#fef3c7"),
		gifts:       hexSlice("#60a5fa", "#a78bfa", "#fde68a", "#38bdf8"),
		giftRibbon:  hexRGB("#ffffff"),
		halo:        hexSlice("#e0f2fe", "#93c5fd", "#fef3c7"),
		star:        hexSlice("#ffffff", "#e0f2fe", "#fde68a"),
		firefly:     hexRGB("#bae6fd"),
		ring:        hexRGB("#60a5fa"),
		mist:        hexRGB("#38bdf8"),
		bokeh:       hexSlice("#60a5fa", "#93c5fd", "#fde68a", "#a5b4fc"),
		widgetShade: hexRGB("#03091c"), widgetShadeA: 0.54,
		light: lightPalette{
			leaves:      hexSlice("#1d4ed8", "#2563eb", "#0284c7", "#0369a1", "#4338ca", "#1e40af"),
			ribbon:      hexSlice("#0284c7", "#d97706", "#4f46e5", "#0369a1"),
			ornaments:   hexSlice("#d97706", "#0284c7", "#7c3aed", "#e11d48", "#1d4ed8"),
			snowCluster: hexSlice("#0369a1", "#0284c7", "#2563eb", "#4f46e5"),
			gifts:       hexSlice("#1d4ed8", "#7c3aed", "#d97706", "#0284c7"),
			giftRibbon:  hexRGB("#d97706"),
			halo:        hexSlice("#2563eb", "#0284c7", "#d97706"),
			star:        hexSlice("#f59e0b", "#d97706", "#1d4ed8"),
			firefly:     hexRGB("#0284c7"),
			ring:        hexRGB("#1d4ed8"),
			mist:        hexRGB("#0284c7"),
		},
	},
	{
		key:          "aurora",
		label:        "极光幻境",
		swatchColors: [3]ui.Color{ui.Hex("#e0f2fe"), ui.Hex("#67e8f9"), ui.Hex("#c084fc")},
		bgTop:        hexRGB("#020614"),
		bgMid:        hexRGB("#0a1738"),
		bgBot:        hexRGB("#030610"),
		aurora1:      hexRGB("#2dd4bf"), aurora1A: 0.13,
		aurora2: hexRGB("#c084fc"), aurora2A: 0.10,
		aurora3: hexRGB("#38bdf8"), aurora3A: 0.08,
		moon:        hexRGB("#eef8ff"),
		leaves:      hexSlice("#f0f9ff", "#7dd3fc", "#67e8f9", "#a5b4fc", "#d8b4fe", "#ffffff"),
		ribbon:      hexSlice("#ffffff", "#e0f2fe", "#a5f3fc", "#e9d5ff"),
		ornaments:   hexSlice("#ffffff", "#d8b4fe", "#67e8f9", "#fbcfe8", "#fef08a"),
		snowCluster: hexSlice("#ffffff", "#cffafe", "#e9d5ff", "#e0f2fe"),
		gifts:       hexSlice("#2dd4bf", "#c084fc", "#67e8f9", "#fbcfe8"),
		giftRibbon:  hexRGB("#f0f9ff"),
		halo:        hexSlice("#e0f2fe", "#a5f3fc", "#ddd6fe"),
		star:        hexSlice("#ffffff", "#e0f2fe", "#a5f3fc"),
		firefly:     hexRGB("#a5f3fc"),
		ring:        hexRGB("#7dd3fc"),
		mist:        hexRGB("#7dd3fc"),
		bokeh:       hexSlice("#67e8f9", "#d8b4fe", "#e0f2fe", "#818cf8"),
		widgetShade: hexRGB("#040a1d"), widgetShadeA: 0.50,
		light: lightPalette{
			leaves:      hexSlice("#0d9488", "#0891b2", "#0284c7", "#7c3aed", "#6366f1", "#0f766e"),
			ribbon:      hexSlice("#7c3aed", "#0891b2", "#9333ea", "#0284c7"),
			ornaments:   hexSlice("#9333ea", "#0891b2", "#db2777", "#d97706", "#4f46e5"),
			snowCluster: hexSlice("#0891b2", "#7c3aed", "#0284c7", "#6366f1"),
			gifts:       hexSlice("#0d9488", "#9333ea", "#0284c7", "#db2777"),
			giftRibbon:  hexRGB("#7c3aed"),
			halo:        hexSlice("#0891b2", "#7c3aed", "#0d9488"),
			star:        hexSlice("#7c3aed", "#0891b2", "#4f46e5"),
			firefly:     hexRGB("#0891b2"),
			ring:        hexRGB("#0891b2"),
			mist:        hexRGB("#7c3aed"),
		},
	},
	{
		key:          "sakura",
		label:        "玫瑰星海",
		swatchColors: [3]ui.Color{ui.Hex("#fff1f2"), ui.Hex("#fda4af"), ui.Hex("#fde68a")},
		bgTop:        hexRGB("#0e051a"),
		bgMid:        hexRGB("#221036"),
		bgBot:        hexRGB("#080310"),
		aurora1:      hexRGB("#f472b6"), aurora1A: 0.12,
		aurora2: hexRGB("#fde094"), aurora2A: 0.09,
		aurora3: hexRGB("#c084fc"), aurora3A: 0.08,
		moon:        hexRGB("#fff2f6"),
		leaves:      hexSlice("#fff1f2", "#fecdd3", "#fda4af", "#f9a8d4", "#e9d5ff", "#fef3c7"),
		ribbon:      hexSlice("#ffffff", "#fffbeb", "#fde68a", "#fbcfe8"),
		ornaments:   hexSlice("#ffffff", "#fde68a", "#f472b6", "#c4b5fd", "#fed7aa"),
		snowCluster: hexSlice("#ffffff", "#fff1f2", "#fbcfe8", "#fef3c7"),
		gifts:       hexSlice("#f472b6", "#fde68a", "#c084fc", "#fda4af"),
		giftRibbon:  hexRGB("#fffbeb"),
		halo:        hexSlice("#fff1f2", "#fbcfe8", "#fde68a"),
		star:        hexSlice("#ffffff", "#fffbeb", "#fbcfe8"),
		firefly:     hexRGB("#fbcfe8"),
		ring:        hexRGB("#fda4af"),
		mist:        hexRGB("#fbcfe8"),
		bokeh:       hexSlice("#fbcfe8", "#fde68a", "#e9d5ff", "#fda4af"),
		widgetShade: hexRGB("#120620"), widgetShadeA: 0.50,
		light: lightPalette{
			leaves:      hexSlice("#e11d48", "#db2777", "#be185d", "#f43f5e", "#9333ea", "#d97706"),
			ribbon:      hexSlice("#d97706", "#e11d48", "#f59e0b", "#9333ea"),
			ornaments:   hexSlice("#d97706", "#be123c", "#9333ea", "#db2777", "#b45309"),
			snowCluster: hexSlice("#e11d48", "#9333ea", "#db2777", "#d97706"),
			gifts:       hexSlice("#e11d48", "#d97706", "#9333ea", "#db2777"),
			giftRibbon:  hexRGB("#d97706"),
			halo:        hexSlice("#e11d48", "#d97706", "#9333ea"),
			star:        hexSlice("#f59e0b", "#d97706", "#e11d48"),
			firefly:     hexRGB("#db2777"),
			ring:        hexRGB("#db2777"),
			mist:        hexRGB("#9333ea"),
		},
	},
	{
		key:          "emerald",
		label:        "月光森境",
		swatchColors: [3]ui.Color{ui.Hex("#a7f3d0"), ui.Hex("#10b981"), ui.Hex("#fde047")},
		bgTop:        hexRGB("#020c12"),
		bgMid:        hexRGB("#08242b"),
		bgBot:        hexRGB("#02080b"),
		aurora1:      hexRGB("#34d399"), aurora1A: 0.13,
		aurora2: hexRGB("#fbbf24"), aurora2A: 0.09,
		aurora3: hexRGB("#38bdf8"), aurora3A: 0.07,
		moon:        hexRGB("#f2fff9"),
		leaves:      hexSlice("#d1fae5", "#6ee7b7", "#34d399", "#10b981", "#fef3c7", "#a7f3d0"),
		ribbon:      hexSlice("#ffffff", "#fef9c3", "#fde047", "#fbbf24"),
		ornaments:   hexSlice("#fffbeb", "#fde047", "#fb7185", "#93c5fd", "#ffffff"),
		snowCluster: hexSlice("#ffffff", "#ecfdf5", "#d1fae5", "#fef9c3"),
		gifts:       hexSlice("#34d399", "#fb7185", "#fbbf24", "#93c5fd"),
		giftRibbon:  hexRGB("#fef9c3"),
		halo:        hexSlice("#d1fae5", "#fef08a", "#a7f3d0"),
		star:        hexSlice("#ffffff", "#fef9c3", "#fde047"),
		firefly:     hexRGB("#fef08a"),
		ring:        hexRGB("#6ee7b7"),
		mist:        hexRGB("#6ee7b7"),
		bokeh:       hexSlice("#6ee7b7", "#fde047", "#a7f3d0", "#fda4af"),
		widgetShade: hexRGB("#041218"), widgetShadeA: 0.50,
		light: lightPalette{
			leaves:      hexSlice("#065f46", "#047857", "#059669", "#15803d", "#0f766e", "#16a34a"),
			ribbon:      hexSlice("#d97706", "#f59e0b", "#ca8a04", "#b45309"),
			ornaments:   hexSlice("#dc2626", "#d97706", "#e11d48", "#2563eb", "#ca8a04"),
			snowCluster: hexSlice("#0284c7", "#047857", "#0ea5e9", "#d97706"),
			gifts:       hexSlice("#dc2626", "#047857", "#d97706", "#2563eb"),
			giftRibbon:  hexRGB("#d97706"),
			halo:        hexSlice("#059669", "#d97706", "#047857"),
			star:        hexSlice("#f59e0b", "#d97706", "#b45309"),
			firefly:     hexRGB("#d97706"),
			ring:        hexRGB("#047857"),
			mist:        hexRGB("#d97706"),
		},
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

	tx, ty, tz  float64
	sx, sy, sz  float64
	x, y, z     float64
	hNorm       float64
	size        float64
	lumBias     float64
	color       rgb3
	fromColor   rgb3
	targetColor rgb3
	phase       float64
	twinkle     float64
	flare       bool
	reflect     bool
	ease        float64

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
	joinS       float64
	pullT0      float64
	pullT1      float64
	landT       float64
	swirl       float64
	bx, by, bz  float64
	btwist      float64
	burstT0     float64
	burstT1     float64
	heat        float64
	landFlash   float64
	absorb      float64
	landed      bool
	needle      bool
	hero        bool
	debris      bool

	psx, psy, pscale, pdepth, pcamZ float64
	rsx, rsy, rscale                float64
	prevPSX, prevPSY                float64
	hasPrevProj                     bool
	screenSpeed, screenDX, screenDY float64
	phaseSin, phaseCos, easeLog     float64

	// 隔空手势 3D 物理力场弹簧偏移与波浪换色闪光
	fx, fy, fz    float64
	fvx, fvy, fvz float64
	waveFlash     float64
}

type haloParticle struct {
	angle, r, y, speed, bobAmp, size, phase, twinkle float64
	color, fromColor, targetColor                    rgb3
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
	color, fromColor, targetColor rgb3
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
	x, y, z, r                    float64
	color, fromColor, targetColor rgb3
	colorIdx                      int
}

type lakeMist struct {
	angle, radius, y, speed, size, alpha, phase float64
}

type musicWave struct {
	radius, maxR, alpha float64
	color               rgb3
}

type gesturePt struct {
	x, y float64
}

type treeScene struct {
	isWidget   bool
	audio      *soundEngine
	camGesture *cameraGestureController

	width, height    float64
	themeIdx         int
	curVis           themeVisuals
	fromVis          themeVisuals
	toVis            themeVisuals
	themeBlend       float64
	themeWaveOriginY float64
	rotSpeed         float64
	snowCount        float64
	paused           bool
	scattered        bool
	gatherFresh      bool
	gatherFromTree   bool
	clickThrough     bool
	lightBgBoost     bool
	crystalNeedles   bool
	widgetHovered    bool
	forceShaders     bool

	hoverGlow        float64
	clickTopperPulse float64
	lastMusicSeq     uint64
	ribbonPhase      float64
	musicPulse       float64
	musicGlow        float64
	musicPitch       float64
	musicPitchTarget float64
	musicWaves       []musicWave
	widgetVivid      float32
	quadDim          float32
	viewL, viewT     float32
	viewR, viewB     float32

	time            float64
	assembleTime    float64
	assemblePending bool
	rotY            float64
	tiltX           float64
	targetTiltX     float64
	zoom            float64
	viewZoom        float64
	viewTilt        float64
	viewLookY       float64
	targetZoom      float64
	zoomMin         float64
	zoomMax         float64
	defaultZoom     float64
	sleigh          reindeerSleighState
	starFlashed     bool
	lakeRinged      bool
	shatterFired    bool
	shatterPulse    float64
	ignitePulse     float64
	blastX, blastY  float64

	dragging       bool
	gesturing      bool
	gesturePts     []gesturePt
	downX, downY   float32
	lastX, lastY   float32
	dragVelY       float64
	dragVelX       float64
	budgetScale    float64
	activeBudget   float64
	ecoLevel       float64
	lastInteractAt time.Time
	lastFrameAt    time.Time
	lastLimitToast time.Time
	lastZoomSyncAt time.Time
	zoomDirty      bool

	frames    int
	lastFpsAt time.Time
	fpsLabel  string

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
	shockWaves     []shockWave
	hand           handInteractState

	photoLib     *photoLibrary
	photoRev     uint64
	photoSynced  bool
	photoSeats   int
	photoCards   []photoCard
	photoOrder   []int
	photoClock   float64
	photoSize    float64
	focusPhoto   *treePhoto
	hoverPhoto   *treePhoto
	focusAt      float64
	focusDim     float64
	shutterFlash float64
	originX      float64
	originY      float64
	onPhotoFocus func()

	// 零 GC 预分配排序缓冲与 GPU Instanced 顶点数据
	renderIdx  []int
	sortedIdx  []int
	depthBins  [depthBinCount]int
	reflectIdx []int
	instRects  []ui.Rect
	instData   []float32

	// 预查找 Sky Shader Uniforms（零 map 分配）
	skyVals     *shader.Values
	uTime       shader.Uniform
	uEco        shader.Uniform
	uBeat       shader.Uniform
	uHandEnergy shader.Uniform
	uHandPos    shader.Uniform
	uBgTop      shader.Uniform
	uBgMid      shader.Uniform
	uBgBot      shader.Uniform
	uAurora1    shader.Uniform
	uAurora2    shader.Uniform
	uAurora3    shader.Uniform
	uMoonCol    shader.Uniform
	uStage      shader.Uniform

	postVals    *shader.Values
	uPostGain   shader.Uniform
	uPostSkyTop shader.Uniform
	uPostSkyMid shader.Uniform
	uPostReach  shader.Uniform
	uPostDim    shader.Uniform
	uPostFlash  shader.Uniform
	uPostCenter shader.Uniform
	uPostTint   shader.Uniform

	onToast       func(string, bool)
	onZoomChange  func(float64)
	onThemeChange func(int)
	onFpsChange   func()
}

func newTreeScene(isWidget bool, initialTheme int, initialZoom float64, lightBgBoost bool, se *soundEngine) *treeScene {
	zMin, zMax, defZ := 0.56, 1.48, 0.76
	snow := 150.0
	if isWidget {
		zMin, zMax, defZ = 0.66, 1.34, 0.82
		snow = 44.0
	}
	z := defZ
	if initialZoom > 0 {
		z = clampFloat(initialZoom, zMin, zMax)
	}
	if initialTheme < 0 || initialTheme >= len(themes) {
		initialTheme = 0
	}
	initVis := visualsFromTheme(&themes[initialTheme], isWidget && lightBgBoost)
	now := time.Now()
	s := &treeScene{
		isWidget:         isWidget,
		audio:            se,
		width:            1200,
		height:           780,
		themeIdx:         initialTheme,
		curVis:           initVis,
		fromVis:          initVis,
		toVis:            initVis,
		themeBlend:       1.0,
		themeWaveOriginY: 0.92,
		rotSpeed:         1.0,
		snowCount:        snow,
		lightBgBoost:     lightBgBoost,
		crystalNeedles:   true,
		tiltX:            defaultTiltX,
		targetTiltX:      defaultTiltX,
		zoom:             z,
		viewZoom:         z,
		viewTilt:         defaultTiltX,
		targetZoom:       z,
		zoomMin:          zMin,
		zoomMax:          zMax,
		defaultZoom:      defZ,
		budgetScale:      1.0,
		activeBudget:     1.0,
		lastInteractAt:   now,
		lastFpsAt:        now,
		fpsLabel:         "60 FPS",
		hand:             handInteractState{x: 0.5, y: 0.5, ix: 0.5, iy: 0.5, openness: 0.5},
		sleigh:           newReindeerSleighState(),
		instRects:        make([]ui.Rect, 0, 20000),
		instData:         make([]float32, 0, 20000*instanceStride),
		skyVals:          skyShader.NewValues(),
		uTime:            skyShader.Uniform("Time"),
		uEco:             skyShader.Uniform("Eco"),
		uBeat:            skyShader.Uniform("Beat"),
		uHandEnergy:      skyShader.Uniform("HandEnergy"),
		uHandPos:         skyShader.Uniform("HandPos"),
		uBgTop:           skyShader.Uniform("BgTop"),
		uBgMid:           skyShader.Uniform("BgMid"),
		uBgBot:           skyShader.Uniform("BgBot"),
		uAurora1:         skyShader.Uniform("Aurora1"),
		uAurora2:         skyShader.Uniform("Aurora2"),
		uAurora3:         skyShader.Uniform("Aurora3"),
		uMoonCol:         skyShader.Uniform("MoonCol"),
		uStage:           skyShader.Uniform("Stage"),
		quadDim:          1,
		viewL:            -math.MaxFloat32,
		viewT:            -math.MaxFloat32,
		viewR:            math.MaxFloat32,
		viewB:            math.MaxFloat32,
		postVals:         postShader.NewValues(),
		uPostGain:        postShader.Uniform("Gain"),
		uPostSkyTop:      postShader.Uniform("SkyTop"),
		uPostSkyMid:      postShader.Uniform("SkyMid"),
		uPostReach:       postShader.Uniform("Reach"),
		uPostDim:         postShader.Uniform("Dim"),
		uPostFlash:       postShader.Uniform("Flash"),
		uPostCenter:      postShader.Uniform("Center"),
		uPostTint:        postShader.Uniform("Tint"),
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
		// A density change must not skip the intro or retrigger the star chord.
		elapsed, scattered, flashed, ringed, fired := s.assembleTime, s.scattered, s.starFlashed, s.lakeRinged, s.shatterFired
		s.createTree(s.assemblePending)
		s.assembleTime, s.scattered, s.starFlashed, s.lakeRinged, s.shatterFired = elapsed, scattered, flashed, ringed, fired
		if scattered {
			for i := range s.treeParticles {
				p := &s.treeParticles[i]
				p.x, p.y, p.z = p.sx, p.sy, p.sz
			}
		}
	}
}

func (s *treeScene) initBackground() {
	s.bgStars = s.bgStars[:0]
	s.bokehOrbs = s.bokehOrbs[:0]
	if s.isWidget {
		return
	}
	starCount := int(math.Round(430 * clampFloat(s.budgetScale, 0.65, 1.0)))
	for i := 0; i < starCount; i++ {
		s.bgStars = append(s.bgStars, bgStar{
			x:     randRange(0, s.width),
			y:     randRange(0, s.height*0.78),
			r:     randRange(0.45, 1.45),
			phase: randRange(0, math.Pi*2),
			speed: randRange(0.7, 2.5),
			flare: rand.Float64() < 0.045,
		})
	}
	bCols := s.theme().bokeh
	bokehCount := int(math.Round(26 * clampFloat(s.budgetScale, 0.6, 1.0)))
	for i := 0; i < bokehCount; i++ {
		col := pickRGB(bCols)
		s.bokehOrbs = append(s.bokehOrbs, bokehOrb{
			x:           randRange(0, s.width),
			y:           randRange(0, s.height),
			r:           randRange(26, 92),
			vx:          randRange(-0.16, 0.16),
			vy:          randRange(-0.24, -0.04),
			alpha:       randRange(0.016, 0.045),
			phase:       randRange(0, math.Pi*2),
			color:       col,
			fromColor:   col,
			targetColor: col,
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
	leafBase := 8600.0
	if s.isWidget {
		leafBase = 2000.0
	}
	leafCount := int(math.Round(leafBase * bScale))
	for i := 0; i < leafCount; i++ {
		hNorm := math.Pow(rand.Float64(), 0.58)
		yBase := topY + hNorm*(botY-topY)
		tierPhase := math.Mod(hNorm*8.0, 1.0)
		tierProfile := 0.64 + 0.44*math.Pow(tierPhase, 0.65)
		maxR := canopyR(hNorm) * tierProfile
		radial := math.Pow(rand.Float64(), 0.34)
		r := maxR * radial
		angle := rand.Float64() * math.Pi * 2
		droop := math.Pow(radial, 1.8) * (11.0 + hNorm*18.0)
		sz := randRange(2.5, 5.0)
		if radial > 0.86 {
			sz = randRange(3.8, 7.0)
		}
		lumBias, flareOdds := 0.0, 0.14
		if !s.isWidget {
			// 主窗口：多数极细、少数较大的星尘；树冠内部压暗、每层枝梢提亮，撑出体积感
			grain := rand.Float64()
			sz = 1.7 + 3.4*math.Pow(grain, 2.4)
			if radial > 0.86 {
				sz = 2.8 + 4.2*math.Pow(grain, 1.5)
			}
			lumBias = (0.52+0.62*radial*radial)*(0.86+0.30*tierPhase) - 1
			flareOdds = 0.10
		}
		s.treeParticles = append(s.treeParticles, treeParticle{
			kind:    kindLeaf,
			tx:      math.Cos(angle) * r,
			ty:      yBase + droop,
			tz:      math.Sin(angle) * r,
			hNorm:   hNorm,
			size:    sz,
			lumBias: lumBias,
			needle:  !s.isWidget && radial > 0.86 && rand.Float64() < 0.5,
			hero:    !s.isWidget && i%97 == 0,
			debris:  i%5 == 0,
			color:   pickRGB(t.leaves),
			phase:   randRange(0, math.Pi*2),
			twinkle: randRange(1.5, 3.6),
			flare:   radial > 0.94 && rand.Float64() < flareOdds,
			reflect: !s.isWidget && radial > 0.76 && hNorm > 0.42 && rand.Float64() < 0.17,
			ease:    randRange(0.032, 0.062),
		})
	}

	// 2. 螺旋丝带光流层
	perStrandBase := 360.0
	if s.isWidget {
		perStrandBase = 260.0
	}
	perStrand := int(math.Round(perStrandBase * bScale))
	for strand := 0; strand < 3; strand++ {
		for i := 0; i < perStrand; i++ {
			hNorm := float64(i) / float64(max(1, perStrand-1))
			angle, r, y := ribbonCyl(strand, hNorm)
			jitter := randRange(-0.6, 0.6)
			s.treeParticles = append(s.treeParticles, treeParticle{
				kind:    kindRibbon,
				strand:  strand,
				ribbonT: 1.0 - hNorm,
				tx:      math.Cos(angle)*r + jitter,
				ty:      y,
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
	ornBase := 200.0
	if s.isWidget {
		ornBase = 135.0
	}
	ornCount := int(math.Round(ornBase * bScale))
	for i := 0; i < ornCount; i++ {
		hNorm := randRange(0.10, 0.96)
		y := topY + hNorm*(botY-topY)
		r := canopyR(hNorm) * randRange(0.86, 1.06)
		angle := randRange(0, math.Pi*2)
		s.treeParticles = append(s.treeParticles, treeParticle{
			kind:    kindOrnament,
			debris:  true,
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
	clBase := 50.0
	if s.isWidget {
		clBase = 48.0
	}
	clusterCount := int(math.Round(clBase * bScale))
	for i := 0; i < clusterCount; i++ {
		hNorm := randRange(0.12, 0.95)
		y := topY + hNorm*(botY-topY) + randRange(-10, 10)
		outerR := canopyR(hNorm)*randRange(1.10, 1.28) + randRange(12, 34)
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
		dist := randRange(0.37, 0.75) * baseR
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
			kind: kindStar,
			tx:   tx, ty: ty, tz: tz,
			size:    sz,
			color:   pickRGB(t.star),
			phase:   randRange(0, math.Pi*2),
			twinkle: randRange(2.6, 5.0),
			flare:   isTip,
			ease:    0.045,
		})
	}

	// 7. 环绕星尘纱幔
	haloBase := 400.0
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
			r:       canopyR(hNorm)*randRange(1.08, 1.48) + randRange(18, 45),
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
	runeBase := 124.0
	if s.isWidget {
		runeBase = 72.0
	}
	runeCount := int(math.Round(runeBase * bScale))
	for i := 0; i < runeCount; i++ {
		layer := i % 2
		rad, spd, sz := 0.984*baseR, -0.0021, 5.2
		if layer == 0 {
			rad, spd, sz = 0.632*baseR, 0.0032, 4.4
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

	ripBase := 300.0
	if s.isWidget {
		ripBase = 140.0
	}
	ripCount := int(math.Round(ripBase * bScale))
	for i := 0; i < ripCount; i++ {
		ring := i % 4
		dir := -1.0
		if ring%2 == 0 {
			dir = 1.0
		}
		s.groundRipples = append(s.groundRipples, groundRipple{
			radius: baseR*(0.512+0.296*float64(ring)) + randRange(-12, 12),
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
				radius: randRange(0.32, 1.44) * baseR,
				y:      floorY - randRange(-10, 26),
				speed:  randRange(0.0008, 0.0024) * dir,
				size:   randRange(85, 175),
				alpha:  randRange(0.03, 0.068),
				phase:  randRange(0, math.Pi*2),
			})
		}
	}

	s.applyPaletteTargets(true)
	s.curVis = visualsFromTheme(t, s.useLightPalette())
	s.fromVis = s.curVis
	s.toVis = s.curVis
	s.themeBlend = 1.0

	s.prepareSpiralGather(true, withSound)
}

func (s *treeScene) useLightPalette() bool {
	return s.isWidget && s.lightBgBoost
}

func (s *treeScene) setLightBgBoost(enabled bool) {
	if s.lightBgBoost == enabled {
		return
	}
	s.lightBgBoost = enabled
	s.markInteraction()
	if s.isWidget {
		s.startThemeTransition()
	}
}

func (s *treeScene) applyPaletteTargets(immediate bool) {
	t := s.theme()
	light := s.useLightPalette()

	leaves := t.leaves
	ribbon := t.ribbon
	ornaments := t.ornaments
	snowCluster := t.snowCluster
	gifts := t.gifts
	giftRibbon := t.giftRibbon
	halo := t.halo
	star := t.star
	if light {
		leaves = t.light.leaves
		ribbon = t.light.ribbon
		ornaments = t.light.ornaments
		snowCluster = t.light.snowCluster
		gifts = t.light.gifts
		giftRibbon = t.light.giftRibbon
		halo = t.light.halo
		star = t.light.star
	}

	for i := range s.treeParticles {
		p := &s.treeParticles[i]
		var target rgb3
		switch p.kind {
		case kindLeaf:
			target = pickRGB(leaves)
		case kindRibbon:
			target = pickRGB(ribbon)
		case kindOrnament:
			target = pickRGB(ornaments)
		case kindSnowCluster:
			target = pickRGB(snowCluster)
		case kindGift:
			target = gifts[p.giftColorIdx%len(gifts)]
		case kindGiftRibbon:
			target = giftRibbon
		case kindStar:
			target = pickRGB(star)
		}
		if immediate {
			p.color = target
			p.fromColor = target
			p.targetColor = target
		} else {
			p.fromColor = p.color
			p.targetColor = target
		}
	}
	for i := range s.giftAnchors {
		target := gifts[s.giftAnchors[i].colorIdx%len(gifts)]
		if immediate {
			s.giftAnchors[i].color = target
			s.giftAnchors[i].fromColor = target
			s.giftAnchors[i].targetColor = target
		} else {
			s.giftAnchors[i].fromColor = s.giftAnchors[i].color
			s.giftAnchors[i].targetColor = target
		}
	}
	for i := range s.haloParticles {
		target := pickRGB(halo)
		if immediate {
			s.haloParticles[i].color = target
			s.haloParticles[i].fromColor = target
			s.haloParticles[i].targetColor = target
		} else {
			s.haloParticles[i].fromColor = s.haloParticles[i].color
			s.haloParticles[i].targetColor = target
		}
	}
	for i := range s.bokehOrbs {
		target := pickRGB(t.bokeh)
		if immediate {
			s.bokehOrbs[i].color = target
			s.bokehOrbs[i].fromColor = target
			s.bokehOrbs[i].targetColor = target
		} else {
			s.bokehOrbs[i].fromColor = s.bokehOrbs[i].color
			s.bokehOrbs[i].targetColor = target
		}
	}
}

func (s *treeScene) startThemeTransition() {
	t := s.theme()
	s.fromVis = s.curVis
	s.toVis = visualsFromTheme(t, s.useLightPalette())
	s.themeBlend = 0.0
	s.applyPaletteTargets(false)
}

func (s *treeScene) advanceThemeTransition(dt float64) {
	if s.themeBlend >= 1.0 {
		return
	}
	s.themeBlend = min(1.0, s.themeBlend+dt/themeTransitionDur)
	b := s.themeBlend
	u := float32(b * b * (3.0 - 2.0*b))
	done := s.themeBlend >= 1.0
	if done {
		u = 1.0
	}
	s.curVis = lerpThemeVisuals(s.fromVis, s.toVis, u)
	originY := s.themeWaveOriginY
	for i := range s.treeParticles {
		p := &s.treeParticles[i]
		if done {
			p.color = p.targetColor
			p.waveFlash = 0
			continue
		}
		// 波浪染色：从 originY 向全树荡漾推进，波峰粒子短暂闪耀星芒
		dist := math.Abs(p.hNorm - originY)
		start := dist * 0.55
		localB := clampFloat((b-start)/0.45, 0, 1)
		localU := float32(localB * localB * (3.0 - 2.0*localB))
		p.color = lerpRGB(p.fromColor, p.targetColor, localU)
		if localB > 0.02 && localB < 0.98 {
			p.waveFlash = math.Sin(localB * math.Pi)
		} else {
			p.waveFlash = 0
		}
	}
	for i := range s.giftAnchors {
		g := &s.giftAnchors[i]
		g.color = lerpRGB(g.fromColor, g.targetColor, u)
	}
	for i := range s.haloParticles {
		h := &s.haloParticles[i]
		h.color = lerpRGB(h.fromColor, h.targetColor, u)
	}
	for i := range s.bokehOrbs {
		bk := &s.bokehOrbs[i]
		bk.color = lerpRGB(bk.fromColor, bk.targetColor, u)
	}
}

func (s *treeScene) setTheme(idx int, notify bool) {
	if idx < 0 || idx >= len(themes) {
		return
	}
	s.markInteraction()
	if idx != s.themeIdx {
		s.themeIdx = idx
		s.startThemeTransition()
		if s.onThemeChange != nil {
			s.onThemeChange(idx)
		}
	}
	if notify && s.onToast != nil {
		s.onToast("氛围切换："+s.theme().label, false)
	}
}

func (s *treeScene) cycleTheme(notify bool) {
	s.setTheme((s.themeIdx+1)%len(themes), notify)
}

func (s *treeScene) prevTheme(notify bool) {
	s.setTheme((s.themeIdx-1+len(themes))%len(themes), notify)
}

func (p *treeParticle) climbProgress(start, u float64) float64 {
	travel := u - (0.50+0.48*math.Sin(p.phase))*u*(1-u)
	return start + (p.targetS-start)*travel
}

func gatherWaveAt(t float64) float64 {
	return math.Pow(clampFloat((t-gatherPrelude)/stairClimbDur, 0, 1), gatherWaveExp)
}

func gatherTimeAt(waveS float64) float64 {
	return gatherPrelude + stairClimbDur*math.Pow(clampFloat(waveS, 0, 1), 1/gatherWaveExp)
}

func (s *treeScene) stageLight() (radius, level, ambient float64) {
	t := s.assembleTime
	if s.isWidget || s.scattered || t >= starIgnition+stageRevealDur {
		return 9, 1, 1
	}
	if t >= starIgnition {
		u := (t - starIgnition) / stageRevealDur
		return 2.6 * (1 - math.Pow(1-u, 1.6)), stageFloor, stageFloor + (1-stageFloor)*smoothStep01(u*1.8)
	}
	dark := 1.0
	if !s.gatherFresh {
		dark = smoothStep01(t / 0.55)
	}
	level = stageFloor + (1-stageFloor)*(1-dark)
	return 0, level, level
}

func shatterCharge(t float64) float64 {
	if t >= shatterAt {
		return 0
	}
	return smoothStep01((t - (waveEndAt - 0.1)) / (shatterAt - waveEndAt + 0.1))
}

func gatherCharge(t float64) float64 {
	if t >= starIgnition {
		return 0
	}
	return smoothStep01((t - implodeAt) / (starIgnition - implodeAt))
}

func shatterAmount(t float64) float64 {
	const rise = 0.085
	switch {
	case t <= shatterAt || t >= starIgnition:
		return 0
	case t < implodeAt:
		u := t - shatterAt
		return (1 - math.Exp(-u/rise)) * (0.84 + 0.16*u/(implodeAt-shatterAt))
	default:
		v := (t - implodeAt) / (starIgnition - implodeAt)
		return (1 - math.Exp(-(implodeAt-shatterAt)/rise)) * (1 - math.Pow(v, 2.6))
	}
}

func shatterHang(t float64) float64 {
	return smoothStep01((t-shatterAt)/0.3) * (1 - smoothStep01((t-implodeAt)/0.3))
}

type gatherCam struct {
	zoom, lookY, tilt, spin float64
}

var gatherCamKeys = [...]struct {
	t float64
	gatherCam
}{
	{0, gatherCam{2.00, 190, -0.20, 1.0}},
	{gatherPrelude, gatherCam{1.86, 180, -0.20, 1.3}},
	{gatherPrelude + stairClimbDur*0.55, gatherCam{1.36, 82, -0.12, 2.4}},
	{waveEndAt, gatherCam{1.12, -43, -0.04, 2.5}},
	{shatterAt, gatherCam{1.22, -43, -0.04, 1.2}},
	{shatterAt + 0.16, gatherCam{1.08, -22, -0.02, 0.5}},
	{implodeAt, gatherCam{1.22, 0, 0, 0.25}},
	{starIgnition - 0.08, gatherCam{0.93, 0, 0, 0.3}},
	{starIgnition + 0.14, gatherCam{1.05, 0, 0, 0.4}},
	{starIgnition + 0.9, gatherCam{1, 0, 0, 1}},
}

func (s *treeScene) gatherCamera() gatherCam {
	rest := gatherCam{zoom: 1, spin: 1}
	keys := gatherCamKeys[:]
	t := s.assembleTime
	if s.isWidget || s.scattered || t >= keys[len(keys)-1].t {
		return rest
	}
	i := 0
	for i+2 < len(keys) && t >= keys[i+1].t {
		i++
	}
	span := keys[i+1].t - keys[i].t
	u := clampFloat((t-keys[i].t)/span, 0, 1)
	h00, h10 := 2*u*u*u-3*u*u+1, u*u*u-2*u*u+u
	h01, h11 := -2*u*u*u+3*u*u, u*u*u-u*u
	along := func(pick func(*gatherCam) float64) float64 {
		v0, v1 := pick(&keys[i].gatherCam), pick(&keys[i+1].gatherCam)
		m0, m1 := 0.0, 0.0
		if i > 0 {
			m0 = (v1 - pick(&keys[i-1].gatherCam)) / (keys[i+1].t - keys[i-1].t)
		}
		if i+2 < len(keys) {
			m1 = (pick(&keys[i+2].gatherCam) - v0) / (keys[i+2].t - keys[i].t)
		}
		return h00*v0 + h10*span*m0 + h01*v1 + h11*span*m1
	}
	cam := gatherCam{
		zoom:  along(func(c *gatherCam) float64 { return c.zoom }),
		lookY: along(func(c *gatherCam) float64 { return c.lookY }),
		tilt:  along(func(c *gatherCam) float64 { return c.tilt }),
		spin:  along(func(c *gatherCam) float64 { return c.spin }),
	}
	if !s.gatherFresh {
		in := smoothStep01(t / 0.6)
		cam = gatherCam{1 + (cam.zoom-1)*in, cam.lookY * in, cam.tilt * in, 1 + (cam.spin-1)*in}
	}
	return cam
}

func easeOutBack(u, overshoot float64) float64 {
	v := u - 1
	return 1 + (overshoot+1)*v*v*v + overshoot*v*v
}

func canopyR(hNorm float64) float64 {
	return baseR * hNorm * (1 + canopyBulge*(1-hNorm))
}

func stairCyl(prog, offsetA, offsetR, offsetY float64) (ang, r, y float64) {
	clamped := clampFloat(prog, 0, 1)
	ang = clamped*stairTurns*math.Pi*2 + offsetA
	r = max(12.0, (1.0-clamped)*baseR*1.68+34.0+offsetR)
	y = botY + 26.0 - clamped*(botY+26.0-(topY-24.0)) + offsetY
	return ang, r, y
}

func getStairPos(prog, offsetA, offsetR, offsetY float64) (float64, float64, float64) {
	ang, r, y := stairCyl(prog, offsetA, offsetR, offsetY)
	return math.Cos(ang) * r, y, math.Sin(ang) * r
}

func ribbonCyl(strand int, hNorm float64) (ang, r, y float64) {
	// Three interwoven strands follow the same helix.
	braid := hNorm*math.Pi*12 + float64(strand)*math.Pi*2/3
	ang = hNorm*math.Pi*2*4.15 + 0.06*math.Sin(braid)
	h := hNorm * ribbonReach
	r = (canopyR(h)*1.10 + 9.0) + math.Sin(braid)*7.0
	y = topY + 8.0 + h*(botY-topY-6.0) + math.Cos(braid)*(4+7*hNorm)
	return ang, r, y
}

func (p *treeParticle) pathCyl(prog float64) (ang, r, y float64) {
	if p.kind == kindRibbon {
		return ribbonCyl(p.strand, 1-clampFloat(prog, 0, 1))
	}
	return stairCyl(prog, p.stairOffA, p.stairOffR, p.stairOffY)
}

func (p *treeParticle) pathPos(prog float64) (float64, float64, float64) {
	ang, r, y := p.pathCyl(prog)
	return math.Cos(ang) * r, y, math.Sin(ang) * r
}

func (s *treeScene) driftBlend(t float64) float64 {
	if s.gatherFresh {
		return 1
	}
	tau := 0.6
	if s.gatherFromTree {
		tau = 0.3
	}
	return 1 - math.Exp(-max(0.0, t)/tau)
}

func (p *treeParticle) driftPos(cosO, sinO, blend float64) (x, y, z float64) {
	ox := p.sx*cosO - p.sz*sinO
	oz := p.sx*sinO + p.sz*cosO
	return p.gStartX + (ox-p.gStartX)*blend, p.gStartY + (p.sy-p.gStartY)*blend, p.gStartZ + (oz-p.gStartZ)*blend
}

type gatherFrame struct {
	t, waveS, alpha, blend, wobble float64
	orbitCos, orbitSin             float64
	shatter                        float64
}

func (s *treeScene) gatherFrameAt(t float64) gatherFrame {
	gf := gatherFrame{t: t, waveS: gatherWaveAt(t), alpha: 1, blend: s.driftBlend(t), wobble: 1, shatter: shatterAmount(t)}
	if s.gatherFresh {
		gf.alpha = smoothStep01(t / 0.5)
	}
	if s.gatherFromTree {
		gf.wobble = gf.blend
	}
	gf.orbitCos, gf.orbitSin = math.Cos(nebulaOrbitRate*t), math.Sin(nebulaOrbitRate*t)
	return gf
}

func (p *treeParticle) gatherTo(gf *gatherFrame) {
	p.visAlpha = gf.alpha
	p.flightSpeed, p.heat, p.landFlash, p.absorb, p.landed = 0, 0, 0, 0, false
	if gf.t >= p.landT && p.kind == kindOrnament {
		p.burstTo(gf)
		return
	}
	if gf.t >= p.landT {
		settleElapsed := gf.t - p.landT
		p.landed = true
		if settleElapsed < p.settleDur {
			u := settleElapsed / p.settleDur
			e := easeOutBack(u, 1.15)
			ex, ey, ez := p.pathPos(p.targetS)
			p.x = ex + (p.tx-ex)*e
			p.y = ey + (p.ty-ey)*e
			p.z = ez + (p.tz-ez)*e
			p.flightSpeed = (1 - u) * (1 - u) * (1 - u)
		} else {
			p.x, p.y, p.z = p.tx, p.ty, p.tz
		}
		if settleElapsed < 1.8 {
			p.heat = math.Exp(-settleElapsed / 0.30)
			d := (settleElapsed - 0.7*p.settleDur) / 0.11
			p.landFlash = math.Exp(-d * d)
		}
		if snap := gf.t - starIgnition; snap >= 0 && snap < 1.8 {
			p.heat = max(p.heat, math.Exp(-snap/0.30))
			d := snap / 0.12
			p.landFlash = max(p.landFlash, math.Exp(-d*d))
		}
		p.shatterBy(gf)
		return
	}
	fx, fy, fz := p.driftPos(gf.orbitCos, gf.orbitSin, gf.blend)
	if gf.t <= p.pullT0 {
		p.x, p.y, p.z = fx, fy, fz
		return
	}
	joinU := min(1.0, (gf.t-p.pullT0)/max(0.001, p.pullT1-p.pullT0))
	eJoin := joinU * joinU * (3 - 2*joinU)
	climbU := clampFloat((gf.waveS-p.joinS)/max(1e-9, p.targetS-p.joinS), 0, 1)
	// Stagger progress along the helix. Equal progress collapses every
	// airborne particle into one overexposed point at the wave front.
	curS := p.climbProgress(p.joinS, climbU)
	ha, hr, hy := p.pathCyl(curS)
	ang := ha - p.swirl*(1-eJoin)
	rad := math.Hypot(fx, fz)
	rad += (hr - rad) * eJoin
	p.x, p.y, p.z = math.Cos(ang)*rad, fy+(hy-fy)*eJoin, math.Sin(ang)*rad
	p.flightSpeed = math.Sin(joinU * math.Pi * 0.5)
	p.heat = eJoin
}

func (p *treeParticle) burstTo(gf *gatherFrame) {
	const starY = topY - 22.0
	switch {
	case gf.t >= p.burstT1:
		elapsed := gf.t - p.burstT1
		p.landed = true
		p.x, p.y, p.z = p.tx, p.ty, p.tz
		if elapsed < 1.8 {
			p.heat = math.Exp(-elapsed / 0.30)
			d := elapsed / 0.13
			p.landFlash = math.Exp(-d * d)
		}
	case gf.t >= p.burstT0:
		u := (gf.t - p.burstT0) / (p.burstT1 - p.burstT0)
		out := 1 - (1-u)*(1-u)
		p.x, p.y, p.z = p.tx*out, starY+(p.ty-starY)*u*u, p.tz*out
		p.flightSpeed, p.heat = 1, 1
		p.absorb = max(0.0, 1-u*5)
	default:
		u := min(1.0, (gf.t-p.landT)/0.18)
		e := u * u * (3 - 2*u)
		ex, ey, ez := p.pathPos(p.targetS)
		p.x, p.y, p.z = ex*(1-e), ey+(starY-ey)*e, ez*(1-e)
		p.flightSpeed, p.heat, p.absorb = 1, 1, e
		p.shatterBy(gf)
	}
}

func (p *treeParticle) shatterBy(gf *gatherFrame) {
	s := gf.shatter
	if s <= 0 {
		return
	}
	sin, cos := math.Sincos(p.btwist * s)
	x, z := p.x+p.bx*s, p.z+p.bz*s
	p.x, p.y, p.z = x*cos-z*sin, p.y+p.by*s, x*sin+z*cos
	out := min(1.0, 3*s)
	p.landed = p.landed && s < 0.02
	p.flightSpeed = max(0.35*out, p.flightSpeed*(1-out))
	p.heat = max(p.heat, 0.75*min(1.0, 2*s))
	p.absorb *= 1 - out
}

func (s *treeScene) prepareSpiralGather(fresh, withSound bool) {
	s.gatherFresh = fresh
	s.gatherFromTree = !fresh && !s.scattered
	s.scattered = false
	s.assembleTime = 0
	s.starFlashed = false
	s.lakeRinged = false
	s.shatterFired = false
	s.shatterPulse = 0
	s.ignitePulse = 0
	s.spiralSparkles = s.spiralSparkles[:0]

	spreadR, spreadY, minPull, blast := 1.0, 1.0, 0.12, 1.0
	if s.isWidget {
		spreadR, spreadY, blast = 0.55, 1.3, 0.5
	}
	if s.gatherFromTree {
		minPull = 0.4
	}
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
		case kindOrnament:
			p.targetS = 1.0
			p.climbSpan = randRange(0.45, 0.70)
			p.burstT0 = starIgnition + randRange(0, 0.05)
			p.burstT1 = starIgnition + max(0.16, p.hNorm*1.08*igniteSweepDur*randRange(0.94, 1.0))
		default:
			p.targetS = clampFloat(1.0-p.hNorm, 0, 0.99)
			p.climbSpan = randRange(0.22, 0.34)
		}
		strand := i % 3
		if p.kind == kindRibbon {
			strand = p.strand
		}
		p.stairOffA = float64(strand)*math.Pi*2/3 + randRange(-0.30, 0.30)
		p.stairOffR = randRange(-34, 52)
		p.stairOffY = randRange(-14, 14)
		p.settleDur = randRange(0.42, 0.62)
		p.flightSpeed = 0
		p.heat, p.landFlash, p.absorb, p.landed = 0, 0, 0, false

		if fresh || s.gatherFromTree {
			sa := randRange(0, math.Pi*2)
			sr := randRange(320, 820) * spreadR
			p.sx = math.Cos(sa) * sr
			p.sz = math.Sin(sa) * sr
			p.sy = randRange(-420, 420) * spreadY
		}
		if fresh {
			p.x, p.y, p.z = p.sx, p.sy, p.sz
			p.fx, p.fy, p.fz = 0, 0, 0
			p.visAlpha = 0
		} else {
			p.visAlpha = 1
		}
		p.gStartX, p.gStartY, p.gStartZ = p.x+p.fx, p.y+p.fy, p.z+p.fz
		p.fx, p.fy, p.fz = 0, 0, 0
		p.fvx, p.fvy, p.fvz = 0, 0, 0

		p.joinS = max(0.0, p.targetS-p.climbSpan*1.15)
		p.landT = gatherTimeAt(p.targetS)
		p.pullT0 = max(minPull, gatherTimeAt(p.joinS)-randRange(0.55, 0.9))
		p.pullT1 = min(p.landT, max(gatherTimeAt(min(p.targetS, p.joinS+0.14)), p.pullT0+0.3))

		orbit := nebulaOrbitRate * p.pullT0
		fx, _, fz := p.driftPos(math.Cos(orbit), math.Sin(orbit), s.driftBlend(p.pullT0))
		ha, _, _ := p.pathCyl(p.joinS)
		p.swirl = math.Mod(ha-math.Atan2(fz, fx), 2*math.Pi)
		for p.swirl < 0.3*math.Pi {
			p.swirl += 2 * math.Pi
		}

		dirX, dirY, dirZ := p.tx+randRange(-40, 40), p.ty-30+randRange(-40, 40), p.tz+randRange(-40, 40)
		reach := 130 + 420*math.Pow(rand.Float64(), 1.5)
		p.btwist = randRange(0.25, 0.7)
		switch p.kind {
		case kindOrnament:
			a := randRange(0, math.Pi*2)
			dirX, dirY, dirZ = math.Cos(a), randRange(-0.45, 0.95), math.Sin(a)
			reach = randRange(300, 640)
		case kindGift, kindGiftRibbon:
			reach, p.btwist = randRange(18, 46), 0.06
		case kindStar:
			reach = randRange(90, 260)
		}
		norm := max(1e-6, math.Hypot(math.Hypot(dirX, dirY), dirZ))
		p.bx, p.by, p.bz = dirX/norm*reach*blast, dirY/norm*reach*blast, dirZ/norm*reach*blast
	}

	// Wait for the first visible frame so window setup cannot consume the intro.
	s.assemblePending = withSound
}

func (s *treeScene) replay() {
	s.markInteraction()
	s.prepareSpiralGather(false, true)
}

func (s *treeScene) scatter() {
	s.markInteraction()
	s.scattered = true
	s.spawnShockWave(s.width*0.5, s.height*0.48, 30, max(s.width, s.height)*0.5, 650, 0.78, 0.85, s.curVis.star[1])
	if s.audio != nil {
		s.audio.PlayScatter(s.isWidget)
	}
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
	s.clickTopperPulse = 1.0
	t := s.theme()
	ribbonCols := t.ribbon
	ornCols := t.ornaments
	if s.useLightPalette() {
		ribbonCols = t.light.ribbon
		ornCols = t.light.ornaments
	}
	count := 38
	if s.isWidget {
		count = 26
	}
	for i := 0; i < count && len(s.burstList) < 160; i++ {
		a := randRange(0, math.Pi*2)
		spd := randRange(0.5, 3.8)
		var col rgb3
		if rand.Float64() < 0.5 {
			col = pickRGB(ribbonCols)
		} else {
			col = pickRGB(ornCols)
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

func recognizeGesture(pts []gesturePt) string {
	n := len(pts)
	if n == 0 {
		return ""
	}
	start := pts[0]
	end := pts[n-1]
	dx := end.x - start.x
	dy := end.y - start.y
	endDist := math.Hypot(dx, dy)

	totalLen := 0.0
	minX, maxX := start.x, start.x
	minY, maxY := start.y, start.y
	sumX, sumY := start.x, start.y
	for i := 1; i < n; i++ {
		totalLen += math.Hypot(pts[i].x-pts[i-1].x, pts[i].y-pts[i-1].y)
		if pts[i].x < minX {
			minX = pts[i].x
		}
		if pts[i].x > maxX {
			maxX = pts[i].x
		}
		if pts[i].y < minY {
			minY = pts[i].y
		}
		if pts[i].y > maxY {
			maxY = pts[i].y
		}
		sumX += pts[i].x
		sumY += pts[i].y
	}

	if totalLen < 20 && endDist < 16 {
		return "tap"
	}

	spanX := maxX - minX
	spanY := maxY - minY

	// 画圈识别：路径足够长、包围盒有一定尺寸、起终点相对闭合且绕质心累计旋转超过 218°
	if n >= 8 && totalLen >= 140 && spanX >= 42 && spanY >= 42 && endDist <= totalLen*0.46 {
		cx := sumX / float64(n)
		cy := sumY / float64(n)
		totalAngle := 0.0
		prevAng := math.Atan2(pts[0].y-cy, pts[0].x-cx)
		for i := 1; i < n; i++ {
			ang := math.Atan2(pts[i].y-cy, pts[i].x-cx)
			da := ang - prevAng
			for da > math.Pi {
				da -= math.Pi * 2
			}
			for da < -math.Pi {
				da += math.Pi * 2
			}
			totalAngle += da
			prevAng = ang
		}
		if math.Abs(totalAngle) >= 3.8 {
			return "circle"
		}
	}

	// 四向滑动识别
	if endDist >= 64 && endDist >= totalLen*0.50 {
		adx := math.Abs(dx)
		ady := math.Abs(dy)
		if adx >= ady*1.25 {
			if dx > 0 {
				return "right"
			}
			return "left"
		}
		if ady >= adx*1.25 {
			if dy < 0 {
				return "up"
			}
			return "down"
		}
	}

	return ""
}

func (s *treeScene) finishGesture() {
	g := recognizeGesture(s.gesturePts)
	switch g {
	case "tap":
		pt := s.gesturePts[len(s.gesturePts)-1]
		s.spawnSoftBloom(pt.x, pt.y)
	case "circle":
		s.replay()
		if s.onToast != nil {
			s.onToast("✦ 手势：画圈重播螺旋汇聚", false)
		}
	case "right":
		s.cycleTheme(false)
		if s.onToast != nil {
			s.onToast("✦ 手势右划：切换氛围 · "+s.theme().label, false)
		}
	case "left":
		s.prevTheme(false)
		if s.onToast != nil {
			s.onToast("✦ 手势左划：切换氛围 · "+s.theme().label, false)
		}
	case "up":
		s.scatter()
		if s.onToast != nil {
			s.onToast("✦ 手势上划：化作银河星云", false)
		}
	case "down":
		s.replay()
		if s.onToast != nil {
			s.onToast("✦ 手势下划：螺旋盘旋复原", false)
		}
	}
}

func (s *treeScene) handlePointer(ev ui.InputEvent) bool {
	switch ev.Kind {
	case ui.InputPointerDown:
		if !s.isWidget && ev.Button == 1 {
			s.markInteraction()
			s.gesturing = true
			s.gesturePts = append(s.gesturePts[:0], gesturePt{x: float64(ev.X), y: float64(ev.Y)})
			return true
		}
		if ev.Button != 0 {
			return false
		}
		s.markInteraction()
		if ev.Clicks >= 2 && s.focusPhoto == nil && s.photoAt(float64(ev.X), float64(ev.Y)) == nil {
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
		if s.gesturing {
			px, py := float64(ev.X), float64(ev.Y)
			if len(s.gesturePts) == 0 {
				s.gesturePts = append(s.gesturePts, gesturePt{x: px, y: py})
			} else {
				last := s.gesturePts[len(s.gesturePts)-1]
				if math.Hypot(px-last.x, py-last.y) >= 4.0 && len(s.gesturePts) < 256 {
					s.gesturePts = append(s.gesturePts, gesturePt{x: px, y: py})
				}
			}
			if len(s.wandTrail) < 180 {
				sp := spriteGlow
				if rand.Float64() < 0.42 {
					sp = spriteFlare
				}
				s.wandTrail = append(s.wandTrail, wandDust{
					x: px + randRange(-3, 3), y: py + randRange(-3, 3),
					vx: randRange(-0.25, 0.25), vy: randRange(-0.45, 0.12),
					size: randRange(7.5, 15.0), alpha: 0.92,
					color: s.curVis.star[0], sprite: sp,
				})
			}
			return true
		}
		if s.dragging {
			dx := float64(ev.X - s.lastX)
			dy := float64(ev.Y - s.lastY)
			s.lastX, s.lastY = ev.X, ev.Y
			s.rotY += dx * 0.0062
			s.dragVelY = clampFloat(s.dragVelY*0.55+dx*0.0024*0.45, -0.095, 0.095)
			s.applySoftTiltDelta(dy)
			return true
		}
		s.setHoverPhoto(s.photoAt(float64(ev.X), float64(ev.Y)))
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
				x:  float64(ev.X) + randRange(-4, 4),
				y:  float64(ev.Y) + randRange(-4, 4),
				vx: randRange(-0.35, 0.35), vy: randRange(-0.65, 0.18),
				size: randRange(4.5, 11), alpha: 0.76,
				color: pickRGB(s.theme().ribbon), sprite: sp,
			})
		}
		return false

	case ui.InputPointerUp:
		if s.gesturing && (ev.Button == 1 || ev.Canceled) {
			s.gesturing = false
			if !ev.Canceled {
				s.gesturePts = append(s.gesturePts, gesturePt{x: float64(ev.X), y: float64(ev.Y)})
				s.finishGesture()
			}
			s.gesturePts = s.gesturePts[:0]
			return true
		}
		if s.dragging {
			if !ev.Canceled && math.Hypot(float64(ev.X-s.downX), float64(ev.Y-s.downY)) < 6 {
				switch ph := s.photoAt(float64(ev.X), float64(ev.Y)); {
				case s.focusPhoto != nil:
					if s.photoClock-s.focusAt > 0.35 {
						s.setFocusPhoto(nil)
					}
				case ph != nil:
					s.setFocusPhoto(ph)
				default:
					s.spawnSoftBloom(float64(ev.X), float64(ev.Y))
				}
			}
			s.dragging = false
			return true
		}
		return false

	case ui.InputScroll:
		// 触控板双指横向滑动：主窗平滑旋转 3D 圣诞树
		if !s.isWidget && ev.Precise && ev.DX != 0 && math.Abs(float64(ev.DX)) > math.Abs(float64(ev.DY))*1.15 {
			s.markInteraction()
			s.rotY += float64(ev.DX) * 0.0085
			s.dragVelY = clampFloat(s.dragVelY*0.5+float64(ev.DX)*0.0028*0.5, -0.095, 0.095)
			return true
		}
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
	y -= s.viewLookY
	x1 := x*cosY - z*sinY
	z1 := x*sinY + z*cosY
	y2 := y*cosX - z1*sinX
	z2 := y*sinX + z1*cosX

	camZ = 780.0 / s.viewZoom
	depth = camZ + z2
	if depth <= 55.0 {
		return 0, 0, 0, 0, 0, false
	}
	scale = fov / depth
	sx = cx + x1*scale
	sy = cy + y2*scale
	return sx, sy, scale, depth, camZ, true
}

func (s *treeScene) sortRenderByDepth() {
	if len(s.renderIdx) < 2 {
		return
	}
	far, near := math.Inf(-1), math.Inf(1)
	for _, idx := range s.renderIdx {
		d := s.treeParticles[idx].pdepth
		far, near = max(far, d), min(near, d)
	}
	scale := (depthBinCount - 1) / max(1e-6, far-near)
	clear(s.depthBins[:])
	for _, idx := range s.renderIdx {
		s.depthBins[int((far-s.treeParticles[idx].pdepth)*scale)]++
	}
	at := 0
	for b, n := range s.depthBins {
		s.depthBins[b] = at
		at += n
	}
	if cap(s.sortedIdx) < len(s.renderIdx) {
		s.sortedIdx = make([]int, len(s.renderIdx), cap(s.renderIdx))
	}
	s.sortedIdx = s.sortedIdx[:len(s.renderIdx)]
	for _, idx := range s.renderIdx {
		b := int((far - s.treeParticles[idx].pdepth) * scale)
		s.sortedIdx[s.depthBins[b]] = idx
		s.depthBins[b]++
	}
	s.renderIdx, s.sortedIdx = s.sortedIdx, s.renderIdx
}

func (s *treeScene) pushQuad(cx, cy, halfW, halfH float32, col rgb3, alpha, kind, rot, mode float32) {
	s.pushQuadExtra(cx, cy, halfW, halfH, col, alpha, kind, rot, mode, s.widgetVivid)
}

func (s *treeScene) pushQuadExtra(cx, cy, halfW, halfH float32, col rgb3, alpha, kind, rot, mode, extra float32) {
	alpha *= s.quadDim
	if alpha <= 0.004 || halfW <= 0.4 || halfH <= 0.4 {
		return
	}
	if cx+halfW <= s.viewL || cx-halfW >= s.viewR || cy+halfH <= s.viewT || cy-halfH >= s.viewB {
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
	s.instData = append(s.instData, col.r, col.g, col.b, alpha, kind, rot, mode, extra)
}

// Ribbon particles are contiguous in creation order even after renderIdx is depth sorted.
func (s *treeScene) pushRibbonThread(idx int, color rgb3, opacity float64) {
	if idx == 0 {
		return
	}
	p, prev := &s.treeParticles[idx], &s.treeParticles[idx-1]
	if prev.kind != kindRibbon || prev.strand != p.strand || !prev.hasPrevProj || !prev.landed ||
		p.flightSpeed >= 0.05 || prev.flightSpeed >= 0.05 {
		return
	}
	dx, dy := p.psx-prev.psx, p.psy-prev.psy
	length := math.Hypot(dx, dy)
	if length <= 0.4 || length >= 52*p.pscale {
		return
	}
	// The shader uses five pixels beyond each end for the soft edge.
	r := float32(length*0.5 + 5)
	a := min(1.0, 1.25*opacity*min(p.visAlpha, prev.visAlpha))
	s.pushQuadExtra(float32((p.psx+prev.psx)*0.5), float32((p.psy+prev.psy)*0.5),
		r, r, color, float32(a), spriteThread, float32(-math.Atan2(dy, dx)), blendAdditive, 0.33)
}

func (s *treeScene) drawInstances(p *ui.Painter, from, to int) {
	if from >= to {
		return
	}
	if s.forceShaders || p.Accelerated() {
		particleShader.DrawInstances(p, shader.Instances{
			Rects:  s.instRects[from:to],
			Data:   s.instData[from*instanceStride : to*instanceStride],
			Stride: instanceStride,
		}, shader.Options{})
		return
	}
	for i := from; i < to; i += 4 {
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

func (s *treeScene) draw(p *ui.Painter, r ui.Rect) {
	s.ensureSize(float64(r.W), float64(r.H))

	now := p.Now()
	dt := 0.016
	if !s.lastFrameAt.IsZero() {
		dt = max(0.0, now.Sub(s.lastFrameAt).Seconds())
	}
	s.lastFrameAt = now
	// Keep the assembly on the soundtrack timeline even if a GPU frame stalls.
	assemblyDT := dt
	dt = clampFloat(dt, 0.004, 0.05)
	if s.paused {
		s.lastFrameAt = time.Time{}
	}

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
		s.ribbonPhase = math.Mod(s.ribbonPhase+dt*0.26*max(0.45, s.rotSpeed)*(1+s.musicPulse*0.75), 1)
		if s.assemblePending && !s.scattered {
			s.assemblePending = false
			assemblyDT = 0
			if s.audio != nil {
				s.audio.PlayAssemble(s.isWidget)
			}
		}
		s.assembleTime += assemblyDT

		// 帧率无关的惯性角速度阻尼与俯仰角弹性回弹
		if !s.dragging {
			s.rotY += (0.0056*s.rotSpeed*s.gatherCamera().spin + s.dragVelY) * frameScale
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
	cam := s.gatherCamera()
	s.viewZoom, s.viewTilt, s.viewLookY = s.zoom*cam.zoom, s.tiltX+cam.tilt, cam.lookY

	// 主题色彩平滑渐变（即使暂停时也允许平滑完成换色）
	s.advanceThemeTransition(dt)

	// 透明挂件悬停/点击微交互光晕与八音盒节拍视觉联动
	hoverTarget := 0.0
	if s.isWidget && s.widgetHovered && !s.clickThrough {
		hoverTarget = 1.0
	}
	s.hoverGlow += (hoverTarget - s.hoverGlow) * (1.0 - math.Exp(-7.5*dt))
	s.clickTopperPulse *= math.Exp(-4.6 * dt)
	if s.clickTopperPulse < 0.004 {
		s.clickTopperPulse = 0
	}
	s.ignitePulse *= math.Exp(-2.4 * dt)
	if s.ignitePulse < 0.004 {
		s.ignitePulse = 0
	}
	s.shatterPulse *= math.Exp(-5.0 * dt)
	if s.shatterPulse < 0.004 {
		s.shatterPulse = 0
	}
	s.shutterFlash *= math.Exp(-6.0 * dt)
	if s.shutterFlash < 0.004 {
		s.shutterFlash = 0
	}

	if s.audio != nil {
		mb := s.audio.MusicBeat()
		if mb.active && mb.seq != s.lastMusicSeq {
			s.lastMusicSeq = mb.seq
			strength := 0.88
			if mb.hasBass {
				strength = 1.18
			}
			if strength > s.musicPulse {
				s.musicPulse = strength
			}
			s.musicPitchTarget = mb.pitchNorm
			if !s.scattered && len(s.musicWaves) < 8 {
				wCol := s.curVis.ring
				if mb.hasBass {
					wCol = s.curVis.star[2]
				}
				s.musicWaves = append(s.musicWaves, musicWave{
					radius: 48,
					maxR:   1.34 * baseR,
					alpha:  0.46 * strength,
					color:  wCol,
				})
			}
			// 高音或重拍时从树顶伯利恒之星洒出一小簇金色星屑
			if !s.paused && !s.scattered && s.assembleTime > starIgnition && (mb.hasBass || mb.pitchNorm > 0.58) {
				sparkN := 5
				if s.isWidget {
					sparkN = 3
				}
				for k := 0; k < sparkN && len(s.spiralSparkles) < 120; k++ {
					s.spiralSparkles = append(s.spiralSparkles, spiralSparkle{
						x: randRange(-14, 14), y: topY - 18 + randRange(-6, 6), z: randRange(-14, 14),
						vy: randRange(0.25, 0.85), size: randRange(2.8, 6.2), alpha: randRange(0.58, 0.92),
						color: s.curVis.star[k%3],
					})
				}
			}
		} else if !mb.active {
			s.lastMusicSeq = 0
		}
	}
	s.musicPulse *= math.Exp(-3.6 * dt)
	if s.musicPulse < 0.004 {
		s.musicPulse = 0
	}
	s.musicGlow += (min(1.0, s.musicPulse*0.95) - s.musicGlow) * (1.0 - math.Exp(-9.5*dt))
	s.musicPitch += (s.musicPitchTarget - s.musicPitch) * (1.0 - math.Exp(-10.0*dt))

	t := s.theme()
	vis := &s.curVis
	eco := s.ecoLevel
	w, h := float64(r.W), float64(r.H)
	ox, oy := float64(r.X), float64(r.Y)

	// 摄像头隔空手势状态消费（旋转、缩放、开合爆散/聚合、风场、五声竖琴）
	s.updateCameraGesture(dt, ox, oy, w, h)

	cx := ox + w*0.5
	cy := oy + h*0.49
	fov := min(w, h) * 1.04
	glowMode := blendAdditive
	s.widgetVivid = 0
	if s.isWidget {
		cy = oy + h*0.55
		fov = min(w, h) * 1.15
		glowMode = blendWidget
		if s.lightBgBoost {
			s.widgetVivid = 0.90
		} else {
			s.widgetVivid = 0.25
		}
	}

	stageRadius, stageLevel, ambient := s.stageLight()
	skyLevel := stageLevel + (1-stageLevel)*smoothStep01(stageRadius/1.6)
	starU, starV := 0.5, 0.2
	if sx, sy, _, _, _, ok := s.project(0, topY-22, 0, 1, 0, math.Cos(s.viewTilt), math.Sin(s.viewTilt), cx, cy, fov); ok {
		starU, starV = (sx-ox)/w, (sy-oy)/h
	}

	// Pass 1: 主窗口夜空 + 帘幕极光 + 远景雪山 + 新月（GPU Shader 绘制；无 GPU 时回退到原生渐变）
	if !s.isWidget {
		if s.forceShaders || p.Accelerated() {
			s.skyVals.
				Float(s.uTime, float32(s.time)).
				Float(s.uEco, float32(eco)).
				Float(s.uBeat, float32(min(1.6, s.musicGlow+s.ignitePulse*1.1))).
				Float(s.uHandEnergy, float32(s.hand.energy)).
				Vec2(s.uHandPos, float32(s.hand.x), float32(s.hand.y)).
				Vec3(s.uBgTop, vis.bgTop.r, vis.bgTop.g, vis.bgTop.b).
				Vec3(s.uBgMid, vis.bgMid.r, vis.bgMid.g, vis.bgMid.b).
				Vec3(s.uBgBot, vis.bgBot.r, vis.bgBot.g, vis.bgBot.b).
				Vec4(s.uAurora1, vis.aurora1.r, vis.aurora1.g, vis.aurora1.b, vis.aurora1A).
				Vec4(s.uAurora2, vis.aurora2.r, vis.aurora2.g, vis.aurora2.b, vis.aurora2A).
				Vec4(s.uAurora3, vis.aurora3.r, vis.aurora3.g, vis.aurora3.b, vis.aurora3A).
				Vec3(s.uMoonCol, vis.moon.r, vis.moon.g, vis.moon.b).
				Vec4(s.uStage, float32(starU), float32(starV), float32(stageRadius), float32(stageLevel))
			skyShader.Draw(p, r, shader.Options{Values: s.skyVals})
		} else {
			p.FillGradient(r, ui.LinearGradient{
				Angle: 180,
				Stops: []ui.GradientStop{
					{Color: ui.RGB(uint8(float64(vis.bgTop.r)*255*skyLevel), uint8(float64(vis.bgTop.g)*255*skyLevel), uint8(float64(vis.bgTop.b)*255*skyLevel)), At: 0},
					{Color: ui.RGB(uint8(float64(vis.bgMid.r)*255*skyLevel), uint8(float64(vis.bgMid.g)*255*skyLevel), uint8(float64(vis.bgMid.b)*255*skyLevel)), At: 0.56},
					{Color: ui.RGB(uint8(float64(vis.bgBot.r)*255*skyLevel), uint8(float64(vis.bgBot.g)*255*skyLevel), uint8(float64(vis.bgBot.b)*255*skyLevel)), At: 1},
				},
			}, 0)
		}
	}

	// Pass 2: 收集全部粒子与光晕到同一批 Instanced 数组中，最后一次性 GPU 绘制！
	s.instRects = s.instRects[:0]
	s.instData = s.instData[:0]
	s.viewL, s.viewT, s.viewR, s.viewB = float32(ox), float32(oy), float32(ox+w), float32(oy+h)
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
			a := (0.20 + 0.65*(0.5+0.5*math.Sin(s.time*st.speed+st.phase))) * (0.5 + 0.5*ambient)
			sz := st.r * 1.65
			sp := spriteGlow
			col := starRGB
			if st.flare {
				sz = st.r * 6.0
				sp = spriteFlare
				col = whiteRGB
			}
			s.pushQuad(float32(ox+st.x), float32(oy+st.y), float32(sz), float32(sz), col, float32(a), sp, 0, blendAdditive)
		}

		if !s.paused && eco < 0.35 && ambient > 0.9 && rand.Float64() < 0.0055*frameScale {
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
			cAng := math.Atan2(c.vy, c.vx)
			s.pushQuad(float32(ox+c.x-math.Cos(cAng)*18), float32(oy+c.y-math.Sin(cAng)*18), 36, 36, c.color, float32(c.life*0.85), spriteStreak, float32(-cAng), blendAdditive)
		}

		// 极光月夜星尘驯鹿雪橇彩蛋（飞越极光与弯月，向后撒落金色星尘尾迹）
		s.quadDim = float32(ambient)
		s.updateAndPushReindeerSleigh(dt, ox, oy, w, h, eco, blendAdditive)
		s.quadDim = 1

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
			pulse := b.alpha * (0.72 + 0.28*math.Sin(s.time*0.85+b.phase)) * ambient
			s.pushQuad(float32(ox+b.x), float32(oy+b.y), float32(b.r), float32(b.r), b.color, float32(pulse), spriteBokeh, 0, blendAdditive)
		}
	}

	cosY, sinY := math.Cos(s.rotY), math.Sin(s.rotY)
	cosX, sinX := math.Cos(s.viewTilt), math.Sin(s.viewTilt)
	s.originX, s.originY = ox, oy
	s.updatePhotoCards(dt, frameScale, cosY, sinY, cosX, sinX, cx, cy, fov)

	// 树身核心辉光 + 底座三层全息星环 + 八音盒光波 + 礼盒接地柔光
	if !s.scattered {
		formFade := smoothStep01(gatherWaveAt(s.assembleTime)*1.25) * (1 - 0.9*shatterAmount(s.assembleTime))
		stageFade := 1.0
		if s.gatherFresh {
			stageFade = smoothStep01(s.assembleTime / 0.7)
		}
		igniteGlow := 1.0 + s.ignitePulse*0.9 + 0.8*shatterCharge(s.assembleTime) + 0.8*s.shatterPulse
		// 仅在深底挂件模式下铺极淡暗晕；浅色/白底模式改用贴合圆锥轮廓的极柔主题色树冠内衬，饱满立体无灰污
		if s.isWidget {
			if !s.lightBgBoost {
				if sx, sy, sc, _, _, ok := s.project(0, 36, 0, cosY, sinY, cosX, sinX, cx, cy, fov); ok {
					s.pushQuad(float32(sx), float32(sy), float32(0.78*baseR*sc), float32(0.43*treeH*sc), vis.widgetShade, vis.widgetShadeA*0.28*float32(formFade), spriteSoftDisc, 0, blendNormal)
				}
			} else {
				coneVeils := [4]struct{ h, wide, ry, a float64 }{
					{0.21, 1.17, 92, 0.14},
					{0.43, 1.09, 114, 0.15},
					{0.67, 1.00, 125, 0.14},
					{0.91, 0.90, 103, 0.12},
				}
				for _, cv := range coneVeils {
					if sx, sy, sc, _, _, ok := s.project(0, topY+cv.h*(botY-topY), 0, cosY, sinY, cosX, sinX, cx, cy, fov); ok {
						s.pushQuad(float32(sx), float32(sy), float32(canopyR(cv.h)*cv.wide*sc), float32(cv.ry*sc), vis.mist, float32(cv.a*formFade*(1-eco*0.2)), spriteSoftDisc, 0, glowMode)
					}
				}
			}
		}

		beatBoost := 1.0 + s.musicPulse*0.24
		breathe := (1.0 + math.Sin(s.time*1.1)*0.06) * (1.0 + s.musicPulse*0.09)
		spineLayers := [3]struct{ y, r, a float64 }{
			{topY + 0.15*treeH, 0.46 * baseR, 0.12},
			{10, 0.84 * baseR, 0.15},
			{botY - 0.13*treeH, 1.04 * baseR, 0.14},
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
				s.pushQuad(float32(sx), float32(sy), rad, rad, vis.mist, float32(l.a*wBoost*beatBoost*formFade*igniteGlow*(1-eco*0.18)), spriteSoftDisc, 0, glowMode)
				s.pushQuad(float32(sx), float32(sy), rad*1.12, rad*1.12, vis.mist, float32(l.a*0.44*beatBoost*formFade*igniteGlow*(1-eco*0.25)), spriteSoftDisc, 0, glowMode)
			}
		}

		if sx, sy, sc, _, _, ok := s.project(0, floorY, 0, cosY, sinY, cosX, sinX, cx, cy, fov); ok {
			perspY := clampFloat(0.16+math.Abs(sinX)*0.56, 0.16, 0.56)
			basePulse := (0.96 + 0.04*math.Sin(s.time*1.4)) * (1.0 + s.musicPulse*0.07)
			baseRad := float32(1.22 * baseR * sc * basePulse)
			discA := 0.20
			innerA := 0.22
			outerA := 0.15
			if s.isWidget {
				discA, innerA, outerA = 0.28, 0.26, 0.18
			}
			s.pushQuad(float32(sx), float32(sy), baseRad, baseRad*float32(perspY), vis.ring, float32(discA*beatBoost*stageFade*(0.5+0.5*formFade)*igniteGlow*(1-eco*0.2)), spriteSoftDisc, 0, glowMode)

			innerR := float32(0.65 * baseR * sc * (0.98 + 0.02*math.Sin(s.time*1.8) + s.musicPulse*0.045))
			s.pushQuad(float32(sx), float32(sy), innerR, innerR*float32(perspY), vis.ring, float32(innerA*beatBoost*stageFade*igniteGlow*(1-eco*0.25)), spriteRing, 0, glowMode)

			if eco < 0.85 {
				outerR := float32(baseR * sc * (0.98 + 0.02*math.Cos(s.time*1.2) + s.musicPulse*0.03))
				s.pushQuad(float32(sx), float32(sy), outerR, outerR*float32(perspY), vis.mist, float32(outerA*beatBoost*stageFade*igniteGlow*(1-eco*0.3)), spriteRing, 0, glowMode)
			}

			// 螺旋汇聚或开场期间：冰湖底座浮现透视压扁的双层旋转金色星芒法阵
			if eco < 0.75 && s.assembleTime < starIgnition+1.4 {
				mFade := smoothStep01((s.assembleTime-0.1)/0.6) * (1.0 - smoothStep01((s.assembleTime-(starIgnition-0.2))/1.5))
				if mFade > 0.01 {
					mRad := float32(1.06 * baseR * sc * (0.92 + 0.08*mFade))
					s.pushQuad(float32(sx), float32(sy), mRad, mRad*float32(perspY), vis.star[1], float32(0.30*mFade), spriteMandala, float32(s.time*0.55), glowMode)
					s.pushQuad(float32(sx), float32(sy), mRad*0.68, mRad*0.68*float32(perspY), vis.ring, float32(0.25*mFade), spriteMandala, float32(-s.time*0.90), glowMode)
				}
			}

			// 八音盒音符扩散全息光波环
			for i := len(s.musicWaves) - 1; i >= 0; i-- {
				mw := &s.musicWaves[i]
				if !s.paused {
					mw.radius += 225.0 * dt
					mw.alpha *= math.Exp(-2.65 * dt)
				}
				if mw.radius > mw.maxR || mw.alpha < 0.012 {
					s.musicWaves = slices.Delete(s.musicWaves, i, i+1)
					continue
				}
				wr := float32(mw.radius * sc)
				s.pushQuad(float32(sx), float32(sy), wr, wr*float32(perspY), mw.color, float32(mw.alpha*(1-eco*0.22)), spriteRing, 0, glowMode)
			}

			giftFade := clampFloat((s.assembleTime-gatherPrelude-0.35)*0.9, 0, 1)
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
				a := m.alpha * (0.75 + 0.25*math.Sin(s.time*0.7+m.phase)) * ambient
				if s.scattered {
					a *= 0.35
				}
				s.pushQuad(float32(sx), float32(sy), sz, sz*0.42, vis.mist, float32(a), spriteBokeh, 0, blendAdditive)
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
			s.pushQuad(float32(sx), float32(sy), sz, sz, vis.ring, float32(a), spriteGlow, 0, glowMode)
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
			s.pushQuad(float32(sx), float32(sy), sz, sz, vis.ring, float32(a), spriteGlow, 0, glowMode)
		}
	}

	// 螺旋汇聚拖尾微星尘
	gf := s.gatherFrameAt(s.assembleTime)
	if !s.paused && !s.scattered && gf.t >= gatherPrelude && gf.t <= waveEndAt+0.08 {
		headS := gf.waveS
		emit := 8
		if eco > 0.6 {
			emit = 4
		}
		for k := 0; k < emit; k++ {
			sx, sy, sz := getStairPos(max(0.0, headS-randRange(0, 0.045)), float64(rand.IntN(3))*math.Pi*2/3+randRange(-0.26, 0.26), randRange(-26, 26), randRange(-8, 8))
			if k%4 == 3 {
				ang, rad, y := ribbonCyl(rand.IntN(3), 1-max(0.0, headS-randRange(0, 0.03)))
				sx, sy, sz = math.Cos(ang)*rad, y, math.Sin(ang)*rad
			}
			s.spiralSparkles = append(s.spiralSparkles, spiralSparkle{
				x: sx, y: sy, z: sz, vy: randRange(-0.2, 0.15),
				size: randRange(3.5, 7.8), alpha: randRange(0.55, 0.9), color: pickRGB(t.ribbon),
			})
		}
	}

	hotRGB := lerpRGB(vis.star[2], whiteRGB, 0.35)
	if s.useLightPalette() {
		hotRGB = vis.star[2]
	}

	// 更新与投影主树粒子
	s.renderIdx = s.renderIdx[:0]
	s.reflectIdx = s.reflectIdx[:0]
	// 手掌连续张开度呼吸膨胀（张掌尚未触发爆散前即呈现蓄力微扩质感）
	openExpand := 0.0
	if !s.scattered && s.hand.active && s.hand.energy > 0.05 {
		openExpand = clampFloat((s.hand.openness-0.40)/0.50, 0, 1) * s.hand.energy
	}
	sinO, cosO := math.Sincos(0.0045 * frameScale)
	swaySinX, swayCosX := math.Sincos(s.time * 1.05)
	swaySinY, swayCosY := math.Sincos(s.time * 0.85)
	slowSinX, slowCosX := math.Sincos(s.time * 0.65)
	slowSinY, slowCosY := math.Sincos(s.time * 0.52)
	for idx := range s.treeParticles {
		p := &s.treeParticles[idx]
		if eco > 0.65 && p.nonCore && idx%2 == 1 {
			continue
		}
		p.flightSpeed = 0
		p.heat, p.landFlash, p.absorb, p.landed = 0, 0, 0, false

		if s.scattered {
			p.visAlpha = 1
			if !s.paused {
				p.sx, p.sz = p.sx*cosO-p.sz*sinO, p.sx*sinO+p.sz*cosO
				dx, dy, dz := p.sx-p.x, p.sy-p.y, p.sz-p.z
				distXZ := math.Sqrt(dx*dx + dz*dz)
				unwind := min(0.06, distXZ*0.00018) * frameScale
				if p.easeLog == 0 {
					p.easeLog = math.Log(1.0 - p.ease)
				}
				easeStep := 1.0 - math.Exp(p.easeLog*frameScale)
				p.x += dx*easeStep + dz*unwind
				p.z += dz*easeStep - dx*unwind
				p.y += dy * easeStep
				p.flightSpeed = min(1.0, distXZ/260.0)
			}
		} else {
			p.gatherTo(&gf)
		}

		driftBase := 1.45
		sinTX, cosTX, sinTY, cosTY := swaySinX, swayCosX, swaySinY, swayCosY
		if p.kind == kindGift || p.kind == kindGiftRibbon {
			driftBase = 0.35
		} else if p.kind == kindSnowCluster {
			driftBase = 3.2
			sinTX, cosTX, sinTY, cosTY = slowSinX, slowCosX, slowSinY, slowCosY
		}
		if p.phaseSin == 0 && p.phaseCos == 0 {
			p.phaseSin, p.phaseCos = math.Sincos(p.phase)
		}
		drift := driftBase * (1.0 - p.flightSpeed)
		if s.scattered {
			drift = 15.0
		} else if !p.landed {
			drift = max(driftBase, 15.0*gf.wobble) * (1.0 - p.flightSpeed)
		}
		// 施加连续手掌张开度微膨胀 + 3D 弹簧物理力场偏移
		radMul := 1.0
		if openExpand > 0.01 && p.kind != kindGift && p.kind != kindGiftRibbon {
			radMul = 1.0 + openExpand*0.18
		}
		px := p.x*radMul + p.fx + (sinTX*p.phaseCos+cosTX*p.phaseSin)*drift
		py := p.y + p.fy + (cosTY*p.phaseCos-sinTY*p.phaseSin)*drift*0.6
		pz := p.z*radMul + p.fz

		sx, sy, sc, dp, cz, ok := s.project(px, py, pz, cosY, sinY, cosX, sinX, cx, cy, fov)
		if !ok {
			p.hasPrevProj = false
			continue
		}
		if p.hasPrevProj && !s.paused {
			dvx := sx - p.prevPSX
			dvy := sy - p.prevPSY
			if d2 := dvx*dvx + dvy*dvy; d2 < 180.0*180.0 {
				p.screenSpeed = math.Sqrt(d2)
				p.screenDX, p.screenDY = dvx, dvy
			} else {
				p.screenSpeed = 0
			}
		} else if !s.paused {
			p.screenSpeed = 0
		}
		p.prevPSX, p.prevPSY, p.hasPrevProj = sx, sy, true
		p.psx, p.psy, p.pscale, p.pdepth, p.pcamZ = sx, sy, sc, dp, cz
		if !s.paused && (s.hand.active || p.fx != 0 || p.fy != 0 || p.fz != 0 || p.fvx != 0 || p.fvy != 0 || p.fvz != 0) {
			s.applyHandForceToParticle(p, dt, ox, oy, w, h, cosY, sinY)
		}
		s.renderIdx = append(s.renderIdx, idx)

		streaming := !s.isWidget && !p.landed && p.heat > 0.3 && idx%3 == 0 && py > floorY-330
		if !s.scattered && eco < 0.5 && (streaming || (p.reflect && p.landed && p.flightSpeed < 0.35)) {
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
		if !p.landed {
			near := clampFloat(1-(floorY-p.y)/330, 0, 1)
			s.pushQuad(float32(p.rsx), float32(p.rsy), sz*2.6, sz*0.24, lerpRGB(p.color, hotRGB, float32(0.6*p.heat)), float32(0.30*near*p.heat*min(1.0, p.rscale)*p.visAlpha), spriteGlow, 0, blendAdditive)
			continue
		}
		s.pushQuad(float32(p.rsx), float32(p.rsy), sz*1.85, sz*0.22, p.color, float32(0.22*min(1.0, p.rscale)*p.visAlpha), spriteGlow, 0, blendAdditive)
	}

	// 点亮瞬间：树顶星的闪光映在冰湖上
	if !s.isWidget && !s.scattered && s.ignitePulse > 0.02 && eco < 0.75 {
		if sx, sy, sc, _, _, ok := s.project(0, floorY+70, 0, cosY, sinY, cosX, sinX, cx, cy, fov); ok {
			s.pushQuad(float32(sx), float32(sy), float32(64*sc), float32(150*sc), vis.star[2], float32(0.30*s.ignitePulse), spriteSoftDisc, 0, blendAdditive)
			s.pushQuad(float32(sx), float32(sy-52*sc), float32(330*sc), float32(30*sc), vis.star[1], float32(0.42*s.ignitePulse), spriteAnamorphic, 0, blendAdditive)
		}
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
	s.sortRenderByDepth()

	breathWaveY := 1.0 - math.Mod(s.time*0.24, 1.4)
	noteBandY := 0.88 - s.musicPitch*0.72
	igniteFront := -1.0
	if !s.scattered && s.assembleTime >= starIgnition && s.assembleTime < starIgnition+igniteSweepDur+0.4 {
		igniteFront = (s.assembleTime - starIgnition) / igniteSweepDur
	}
	chargeUp := 0.0
	if !s.scattered {
		chargeUp = shatterCharge(s.assembleTime)
	}
	starLight := 0.0
	if !s.scattered && !s.useLightPalette() {
		starLight = smoothStep01((s.assembleTime - starIgnition) / 0.5)
	}

	photoSplit := len(s.instRects)
	for _, idx := range s.renderIdx {
		p := &s.treeParticles[idx]
		waveDist := math.Abs(p.hNorm - breathWaveY)
		auroraBoost := 1.0
		if waveDist < 0.16 {
			auroraBoost = 1.0 + (1.0-waveDist/0.16)*0.38
		}
		// 八音盒音高光带：高音点亮树冠上层，低音点亮树身下层与挂饰
		if s.musicPulse > 0.02 && (p.kind == kindOrnament || p.kind == kindLeaf || p.kind == kindRibbon) {
			noteDist := math.Abs(p.hNorm - noteBandY)
			if noteDist < 0.20 {
				wNote := (1.0 - noteDist/0.20) * s.musicPulse
				if p.kind == kindOrnament {
					auroraBoost += wNote * 0.44
				} else {
					auroraBoost += wNote * 0.22
				}
			}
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
			basePhase := math.Mod(s.ribbonPhase+float64(p.strand)*0.3333, 1.0)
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
		isSoftBokeh := !p.flare && p.kind != kindSnowCluster && focusOffset > 0.74 && p.heat < 0.5 && (p.kind == kindOrnament || p.kind == kindLeaf)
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

		flash := p.landFlash
		if igniteFront >= 0 {
			if d := math.Abs(p.hNorm*1.08 - igniteFront); d < 0.15 {
				c := 1 - d/0.15
				flash = max(flash, c*c*(3-2*c))
			}
		}
		specFlare := ribbonHeadFlare || (isFront && twinkle > 0.93 && p.kind == kindOrnament) || (p.waveFlash > 0.72 && !isFar) ||
			(flash > 0.5 && !isFar && (p.kind == kindOrnament || idx%4 == 0))
		specMul := 1.0
		if specFlare {
			specMul = 1.24
		}
		waveMul := 1.0 + p.waveFlash*0.30 + openExpand*0.09 + flash*0.42
		if chargeUp > 0 {
			waveMul += chargeUp * (0.14 + 0.12*math.Sin(s.time*38+p.phase))
		}
		sz := max(1.5, p.size*p.pscale*depthSize*ribbonBoost*auroraBoost*dofExpand*tipSize*specMul*waveMul)
		if s.useLightPalette() {
			sz *= 1.16
		}
		if reach := max(3.7*sz, 72.0); s.scattered && (p.psx < ox-reach || p.psx > ox+w+reach || p.psy < oy-reach || p.psy > oy+h+reach) {
			continue
		}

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
		if !s.scattered && (gf.shatter > 0 || p.needle || p.hero) {
			grain := math.Mod(p.phase*7.3, 1)
			tumble := float32(p.phase*3 + s.time*(0.6+2.0*grain))
			switch {
			case gf.shatter > 0.04 && p.debris:
				grow := 2.0 + 3.4*grain*grain
				if p.kind == kindOrnament {
					grow = 2.6
					if s.isWidget {
						grow = 1.5
					}
				}
				sp, rot = spriteShard, tumble
				sz *= 1 + (grow-1)*min(1.0, gf.shatter*4)
			case gf.shatter > 0:
				sz *= 1 + 0.8*gf.shatter
			case p.hero && !p.landed:
				sp, rot = spriteShard, tumble
				sz *= 4.5
			case p.needle && s.crystalNeedles && p.landed && p.landFlash < 0.5 && sp == spriteGlow:
				out := p.psx - cx
				sp, rot = spriteShard, float32(math.Pi/2-math.Atan2(0.45*math.Abs(out)+2, out)+(grain-0.5)*1.1)
				sz *= (1.15 + 0.7*min(1.0, math.Abs(out)/(46*p.pscale))) * (0.8 + 0.5*grain)
			}
		}

		baseAlpha := 0.88
		switch p.kind {
		case kindStar:
			baseAlpha = 0.50
		case kindSnowCluster:
			baseAlpha = 0.50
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
		a := min(1.0, twinkle*baseAlpha*ribbonAlpha*depthAlpha*tipDamp*boostA*p.visAlpha*(1+p.lumBias))
		a = min(1.0, a*(1+1.1*flash+0.35*chargeUp)+0.25*flash*p.visAlpha) * smoothStep01((p.pdepth-70)/150)
		col := p.color
		// 树顶星的暖光洒在上层树冠
		if starLight > 0 && p.hNorm < 0.38 && (p.kind == kindLeaf || p.kind == kindSnowCluster) {
			lit := (1 - p.hNorm/0.38) * (1 - p.hNorm/0.38) * starLight
			col = lerpRGB(col, vis.star[2], float32(0.45*lit))
			a = min(1.0, a*(1+0.3*lit))
		}
		if warm := max((0.5+0.3*math.Sin(p.phase*5))*p.heat, 0.6*flash); warm > 0.01 {
			col = lerpRGB(col, hotRGB, float32(warm))
		}
		if ribbonHeadFlare {
			if s.useLightPalette() {
				col = vis.star[0]
			} else {
				col = whiteRGB
			}
		}
		extra := s.widgetVivid
		if !s.isWidget {
			extra = float32(0.75 * max(p.flightSpeed, p.heat, flash))
		}
		if !s.scattered && p.flightSpeed > 0 {
			sz *= (1 - 0.46*p.flightSpeed) * (1 - 0.72*p.absorb)
			a *= 1 - 0.42*p.flightSpeed
		}
		if !s.isWidget && !s.scattered && p.landed && p.kind == kindRibbon {
			// Fade the far side behind the canopy. Only join settled neighbours.
			front := smoothStep01(0.5 - depthNorm*2)
			a *= 0.22 + front*0.78
			s.pushRibbonThread(idx, vis.ring, (0.22+front*0.54)*ribbonAlpha*tipDamp)
		}
		s.pushQuadExtra(float32(p.psx), float32(p.psy), float32(sz), float32(sz), col, float32(a), sp, rot, glowMode, extra)
		// 高速飞行/爆散/拨动粒子：沿运动方向拉出电影级彗星光丝拖尾（Motion Streaks）
		if eco < 0.65 && p.screenSpeed > 3.1 && p.visAlpha > 0.25 {
			forceActive := math.Abs(p.fvx)+math.Abs(p.fvy)+math.Abs(p.fvz) > 22.0
			// The helix is dense enough that a subset of trails still reads as one stream.
			meteor := p.kind == kindOrnament && gf.t >= p.burstT0 && !p.landed
			trailing := p.flightSpeed > 0.14 && (s.scattered || idx%3 == 0 || meteor)
			if trailing || forceActive || (s.scattered && p.screenSpeed > 4.2) {
				reach := p.screenSpeed * 1.75
				streakR := clampFloat(reach, sz*1.85, 52.0)
				trailAlpha := min(0.88, a*clampFloat((p.screenSpeed-2.6)/11.0, 0.22, 0.85))
				if s.scattered && !forceActive {
					streakR = min(reach, 40)
					if reach <= sz*1.2 {
						trailAlpha = 0
					} else if idx%3 != 0 {
						trailAlpha *= 1 - smoothStep01((reach-16)/10)
					}
				} else if !forceActive && !meteor {
					streakR = min(streakR, 26)
				}
				if trailAlpha > 0.004 {
					back := streakR * 0.38 / p.screenSpeed
					s.pushQuadExtra(float32(p.psx-p.screenDX*back), float32(p.psy-p.screenDY*back), float32(streakR), float32(streakR), col, float32(trailAlpha), spriteStreak, float32(-math.Atan2(p.screenDY, p.screenDX)), glowMode, extra)
				}
			}
		}
		// 前景峰值闪烁宝石挂饰叠一层克制的微型横向电影光刃
		if eco < 0.65 && isFront && p.kind == kindOrnament && twinkle > 0.965 && p.visAlpha > 0.9 {
			glintW := float32(sz * (2.6 + s.musicPulse*0.9))
			glintH := float32(max(2.0, sz*0.58))
			s.pushQuad(float32(p.psx), float32(p.psy), glintW, glintH, col, float32(a*0.36), spriteAnamorphic, 0, glowMode)
		}
		// 挂饰轮流亮起大颗的四芒星
		if eco < 0.65 && p.kind == kindOrnament && p.landed && !isFar && twinkle > 0.86 && p.visAlpha > 0.9 && !s.useLightPalette() {
			k := (twinkle - 0.86) / 0.14
			sparkR := float32(sz * (1.9 + 1.7*k))
			s.pushQuad(float32(p.psx), float32(p.psy), sparkR, sparkR, lerpRGB(col, whiteRGB, 0.45), float32(a*k*0.7), spriteFlare, float32(p.phase), glowMode)
		}
	}

	// 丝带光笔：三股笔尖沿丝带轨迹随波前自下而上画出
	if !s.scattered && gf.t > gatherPrelude && gf.t < waveEndAt {
		tipA := smoothStep01((gf.t-gatherPrelude)/0.3) * (1 - smoothStep01((gf.t-(waveEndAt-0.2))/0.2))
		tipExtra := s.widgetVivid
		if !s.isWidget {
			tipExtra = 0.5
		}
		for strand := 0; strand < 3; strand++ {
			ang, rad, y := ribbonCyl(strand, 1-gf.waveS)
			if sx, sy, sc, _, _, ok := s.project(math.Cos(ang)*rad, y, math.Sin(ang)*rad, cosY, sinY, cosX, sinX, cx, cy, fov); ok {
				tipR := float32((11 + 3*math.Sin(s.time*9+float64(strand)*2.1)) * sc)
				s.pushQuadExtra(float32(sx), float32(sy), tipR*2.4, tipR*2.4, vis.ring, float32(0.30*tipA), spriteSoftDisc, 0, glowMode, tipExtra)
				s.pushQuadExtra(float32(sx), float32(sy), tipR, tipR, vis.star[1], float32(0.9*tipA), spriteFlare, float32(s.time*1.3), glowMode, tipExtra)
			}
		}
		// 彗星头：一颗看得清的大光球带着拖尾沿丝带绕树而上
		for k := 9; k >= 0; k-- {
			fade := 1 - float64(k)/10
			ang, rad, y := ribbonCyl(0, 1-max(0.0, gf.waveS-float64(k)*0.0055))
			if sx, sy, sc, _, _, ok := s.project(math.Cos(ang)*rad, y, math.Sin(ang)*rad, cosY, sinY, cosX, sinX, cx, cy, fov); ok {
				tailR := float32((7 + 15*fade) * sc)
				s.pushQuadExtra(float32(sx), float32(sy), tailR, tailR, lerpRGB(vis.ring, vis.star[1], float32(fade)), float32(0.55*fade*fade*tipA), spriteGlow, 0, glowMode, tipExtra)
				if k == 0 {
					s.pushQuadExtra(float32(sx), float32(sy), tailR*2.6, tailR*2.6, vis.ring, float32(0.34*tipA), spriteSoftDisc, 0, glowMode, tipExtra)
					s.pushQuadExtra(float32(sx), float32(sy), tailR*1.9, tailR*1.9, vis.star[0], float32(0.95*tipA), spriteFlare, 0, glowMode, tipExtra)
				}
			}
		}
	}

	// 树身环绕星尘纱幔
	if !s.scattered {
		veilFade := clampFloat((s.assembleTime-gatherPrelude-0.8)*0.6, 0, 1)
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

	// 树顶伯利恒之星辉光（电影级变形镜头横向光晕 + 主十字星芒 + 对角反旋星芒）
	if !s.scattered && s.assembleTime > waveEndAt-0.1 && s.assembleTime < implodeAt {
		if sx, sy, sc, _, _, ok := s.project(0, -30, 0, cosY, sinY, cosX, sinX, cx, cy, fov); ok {
			reach := 430.0
			if s.isWidget {
				reach = 240.0
			}
			if charge := shatterCharge(s.assembleTime); charge > 0 {
				for k := 0; k < 2; k++ {
					c := clampFloat(charge*1.4-float64(k)*0.4, 0, 1)
					ringR := float32((reach*(1-c*c) + 60) * sc)
					s.pushQuad(float32(sx), float32(sy), ringR, ringR, vis.star[1+k], float32(0.5*c), spriteRing, 0, glowMode)
				}
			}
			if !s.shatterFired && s.assembleTime >= shatterAt {
				s.shatterFired = true
				if s.assembleTime < shatterAt+0.4 {
					s.shatterPulse = 1
					if !s.isWidget {
						s.spawnShockWave(sx, sy, 40, max(w, h)*0.66, 980, 0.95, 0, vis.star[1])
						s.spawnShockWave(sx, sy, 20, max(w, h)*0.42, 560, 0.70, 0, vis.ring)
						s.spawnSoftBloom(sx-ox, sy-oy)
					}
				}
			}
			if s.shatterPulse > 0.02 {
				flashR := float32((reach*0.35 + reach*0.6*(1-s.shatterPulse)) * sc)
				s.pushQuad(float32(sx), float32(sy), flashR, flashR, vis.star[2], float32(0.5*s.shatterPulse), spriteSoftDisc, 0, glowMode)
				s.pushQuad(float32(sx), float32(sy), flashR*2.6, flashR*0.16, vis.star[1], float32(0.7*s.shatterPulse), spriteAnamorphic, 0, glowMode)
			}
		}
	}
	if !s.scattered && s.assembleTime > implodeAt && s.assembleTime < starIgnition {
		if sx, sy, sc, _, _, ok := s.project(0, topY-22, 0, cosY, sinY, cosX, sinX, cx, cy, fov); ok {
			charge := gatherCharge(s.assembleTime)
			reach := 150.0
			if s.isWidget {
				reach = 84.0
			}
			for k := 0; k < 2; k++ {
				c := clampFloat(charge*1.4-float64(k)*0.4, 0, 1)
				ringR := float32((reach*(1-c*c) + 9) * sc)
				s.pushQuad(float32(sx), float32(sy), ringR, ringR, vis.star[1+k], float32(0.62*c), spriteRing, 0, glowMode)
			}
			coreR := float32((7 + 15*charge) * sc)
			s.pushQuad(float32(sx), float32(sy), coreR, coreR, vis.star[0], float32(0.75*charge), spriteGlow, 0, glowMode)
			s.pushQuad(float32(sx), float32(sy), coreR*float32(5.5-3.2*charge), coreR*0.55, vis.star[1], float32(0.5*charge), spriteAnamorphic, 0, glowMode)
		}
	}
	if !s.scattered && s.assembleTime >= starIgnition {
		if sx, sy, sc, _, _, ok := s.project(0, topY-22, 0, cosY, sinY, cosX, sinX, cx, cy, fov); ok {
			// 螺旋盘旋复原高潮：主星点亮瞬间绽放金色法阵冲击波与星尘礼花
			if !s.starFlashed {
				s.starFlashed = true
				s.ignitePulse = 1
				s.clickTopperPulse = 1.0
				if !s.isWidget {
					s.clickTopperPulse = 1.30
					s.spawnShockWave(sx, sy, 22, min(w, h)*0.40, 540, 0.88, 0.95, vis.star[1])
					s.spawnSoftBloom(sx-ox, sy-oy)
					s.blastX, s.blastY = sx-ox, sy-oy
				}
			}
			if !s.lakeRinged && s.assembleTime >= starIgnition+igniteSweepDur*0.85 {
				s.lakeRinged = true
				if s.assembleTime < starIgnition+igniteSweepDur+1.0 {
					s.musicWaves = append(s.musicWaves, musicWave{radius: 70, maxR: 2.24 * baseR, alpha: 1.1, color: vis.star[1]})
				}
			}
			fadeIn := smoothStep01((s.assembleTime - starIgnition) / 0.10)
			liveEnergy := s.musicPulse*0.32 + s.hoverGlow*0.18 + s.clickTopperPulse*0.28
			pulse := 1.0 + math.Sin(s.time*2.4)*0.10 + liveEnergy
			haloSz := float32(48 * sc * pulse)
			if !s.isWidget {
				bloom := haloSz * 2.7
				s.pushQuad(float32(sx), float32(sy), bloom, bloom, vis.ring, float32(0.47*fadeIn), spriteSoftDisc, 0, glowMode)
				s.pushQuad(float32(sx), float32(sy), haloSz*0.34, haloSz*1.7, vis.star[2], float32(0.86*fadeIn), spriteFlare, 0, glowMode)
				if s.ignitePulse > 0.02 {
					burst := haloSz * float32(3.2+5.0*s.ignitePulse)
					s.pushQuadExtra(float32(sx), float32(sy), burst, burst, vis.star[2], float32(0.34*s.ignitePulse), spriteSoftDisc, 0, glowMode, 0.7)
					s.pushQuad(float32(sx), float32(sy), haloSz*float32(4.0+6.0*s.ignitePulse), haloSz*0.62, vis.star[1], float32(0.8*s.ignitePulse), spriteAnamorphic, 0, glowMode)
				}
			}

			// 1) 柔和焦外光环衬底
			s.pushQuad(float32(sx), float32(sy), haloSz*0.74, haloSz*0.74, vis.star[2], float32(min(0.45, (0.20+liveEnergy*0.16)*fadeIn)), spriteBokeh, 0, glowMode)
			// 2) 电影级横向变形镜头光晕（随八音盒节拍 / 挂件悬停优雅延展）
			anaW := haloSz * float32(2.35+liveEnergy*0.85)
			anaH := haloSz * float32(0.48+liveEnergy*0.14)
			if s.isWidget {
				// 透明挂件中适当收敛横向宽度，确保绝不触碰窗口左右边界
				anaW = haloSz * float32(1.75+liveEnergy*0.55)
			}
			s.pushQuad(float32(sx), float32(sy), anaW, anaH, vis.star[1], float32(min(0.95, (0.58+liveEnergy*0.30)*fadeIn)), spriteAnamorphic, float32(math.Sin(s.time*0.35)*0.03), glowMode)
			// 3) 主十字钻石星芒 + 对角反旋次星芒
			s.pushQuad(float32(sx), float32(sy), haloSz, haloSz, vis.star[1], float32(min(0.95, (0.50+liveEnergy*0.24)*fadeIn)), spriteFlare, float32(math.Sin(s.time*0.45)*0.08), glowMode)
			s.pushQuad(float32(sx), float32(sy), haloSz*0.66, haloSz*0.66, vis.star[0], float32(min(0.85, (0.28+liveEnergy*0.18)*fadeIn)), spriteFlare, float32(math.Pi/4+math.Cos(s.time*0.6)*0.12), glowMode)

			prob := 0.26
			if s.isWidget {
				prob = 0.16
			}
			if !s.paused && eco < 0.7 && rand.Float64() < prob*frameScale {
				s.spiralSparkles = append(s.spiralSparkles, spiralSparkle{
					x: randRange(-16, 16), y: topY - 14 + randRange(-6, 6), z: randRange(-16, 16),
					vy: randRange(0.35, 0.95), size: randRange(2.4, 5.2), alpha: randRange(0.45, 0.78),
					color: vis.star[rand.IntN(3)],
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
			a := (0.24 + 0.60*(0.5+0.5*math.Sin(s.time*f.twinkle+f.phase))) * (1.0 + s.musicPulse*0.22)
			sz := float32(f.size * sc)
			s.pushQuad(float32(sx), float32(sy), sz, sz, vis.firefly, float32(min(1.0, a)), spriteGlow, 0, glowMode)
		}
	}

	// 漫天雪舞（含六角雪花结晶 + 散景雪斑 + 微雪尘）
	snowStep := 1
	if eco > 0.75 {
		snowStep = 3
	} else if eco > 0.35 {
		snowStep = 2
	}
	blastR, blastPush := 0.0, 0.0
	if blastT := s.assembleTime - starIgnition; !s.isWidget && !s.scattered && s.starFlashed && blastT >= 0 && blastT < 1.5 {
		blastR = 22 + 540*(1-math.Exp(-1.6*blastT))/1.6
		blastPush = 7.5 * math.Exp(-2.2*blastT)
	}
	snowFlow := frameScale
	if !s.scattered {
		snowFlow *= 1 - 0.85*shatterHang(s.assembleTime)
	}
	for i := 0; i < len(s.snowParticles); i += snowStep {
		sn := &s.snowParticles[i]
		windMul := 0.55 + sn.r*0.18
		sn.y += (sn.vy + s.hand.windY*windMul*0.45) * snowFlow
		sn.x += (sn.vx + s.hand.windX*windMul + math.Sin(s.time*sn.sway+sn.phase)*0.45) * snowFlow
		if blastPush > 0.05 {
			dx, dy := sn.x-s.blastX, sn.y-s.blastY
			if dist := math.Hypot(dx, dy); dist > 1 {
				lag := (dist - blastR) / 70
				push := blastPush * math.Exp(-lag*lag) * frameScale / dist
				sn.x += dx * push
				sn.y += dy * push
			}
		}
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
		snAlpha := sn.alpha * (0.4 + 0.6*ambient)
		if !s.isWidget {
			snAlpha *= 0.66
		}
		if s.useLightPalette() {
			col = hexRGB("#38bdf8")
			snAlpha *= 0.62
		}
		if sn.isBokeh {
			sp = spriteBokeh
			if s.useLightPalette() {
				col = hexRGB("#7dd3fc")
				snAlpha *= 0.75
			} else {
				col = iceRGB
			}
			sz = float32(sn.r * 2.4)
		} else if sn.isFlake {
			sp = spriteSnowflake
			if s.useLightPalette() {
				col = hexRGB("#0284c7")
				snAlpha = sn.alpha * 0.92
			}
			sz = float32(sn.r * 2.8)
			rot = float32(s.time*0.4 + sn.phase)
		}
		s.pushQuad(float32(ox+sn.x), float32(oy+sn.y), sz, sz, col, float32(snAlpha), sp, rot, glowMode)
	}

	// 右键魔法星轨手势实时预览
	if s.gesturing && len(s.gesturePts) >= 2 {
		nPts := len(s.gesturePts)
		for i := 0; i < nPts; i++ {
			pt := s.gesturePts[i]
			prog := float32(i+1) / float32(nPts)
			sz := float32(6.5 + prog*9.0)
			sp := spriteGlow
			if i == nPts-1 || i%5 == 0 {
				sp = spriteFlare
			}
			s.pushQuad(float32(ox+pt.x), float32(oy+pt.y), sz, sz, vis.star[0], 0.35+prog*0.58, sp, 0, glowMode)
		}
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
		if bSpd := math.Hypot(b.vx, b.vy); bSpd > 2.2 {
			bAng := math.Atan2(b.vy, b.vx)
			sr := float32(clampFloat(bSpd*4.5, b.size*1.4, 28.0))
			s.pushQuad(float32(ox+b.x-math.Cos(bAng)*float64(sr)*0.32), float32(oy+b.y-math.Sin(bAng)*float64(sr)*0.32), sr, sr, b.color, float32(b.alpha*0.58), spriteStreak, float32(-bAng), glowMode)
		}
	}

	// 冲击波光环、星云星座连线、掌心魔法光标与右下角全息星尘手 HUD
	s.pushHandVisuals(dt, ox, oy, w, h, glowMode)

	// 单次 GPU Instanced Draw 渲染全部粒子与光晕！（无 GPU 时走轻量化圆点回退）
	if !s.hasBackPhotos() {
		photoSplit = 0
	}
	s.drawInstances(p, 0, photoSplit)
	s.drawPhotoCards(p, false)
	s.drawInstances(p, photoSplit, len(s.instRects))

	// 主窗口全屏泛光：读取模糊后的画面叠加，蓄力时压暗四周，点亮瞬间在树顶星周围提亮
	if !s.isWidget && (s.forceShaders || p.Accelerated()) {
		gain, dim := 0.85*(1-eco*0.7), 0.0
		if !s.scattered {
			if s.assembleTime < starIgnition {
				dim = 0.22*shatterCharge(s.assembleTime) + 0.30*gatherCharge(s.assembleTime)
			} else {
				dim = 0.30 * math.Exp(-(s.assembleTime-starIgnition)/0.22)
			}
		}
		flash, flashY := s.ignitePulse, topY-22.0
		if 0.8*s.shatterPulse > flash {
			flash, flashY = 0.8*s.shatterPulse, -30.0
		}
		if gain > 0.02 || dim > 0.004 || flash > 0.004 {
			starX, starY := 0.5, 0.2
			if sx, sy, _, _, _, ok := s.project(0, flashY, 0, cosY, sinY, cosX, sinX, cx, cy, fov); ok {
				starX, starY = (sx-ox)/w, (sy-oy)/h
			}
			s.postVals.
				Float(s.uPostGain, float32(gain)).
				Float(s.uPostReach, float32(0.53*s.viewZoom/0.76)).
				Float(s.uPostDim, float32(dim)).
				Float(s.uPostFlash, float32(flash)).
				Vec2(s.uPostCenter, float32(starX), float32(starY)).
				Vec3(s.uPostTint, vis.star[2].r, vis.star[2].g, vis.star[2].b).
				Vec3(s.uPostSkyTop, vis.bgTop.r*float32(skyLevel), vis.bgTop.g*float32(skyLevel), vis.bgTop.b*float32(skyLevel)).
				Vec3(s.uPostSkyMid, vis.bgMid.r*float32(skyLevel), vis.bgMid.g*float32(skyLevel), vis.bgMid.b*float32(skyLevel))
			postShader.Draw(p, r, shader.Options{Values: s.postVals, BackdropBlur: 18})
		}
	}

	s.drawPhotoCards(p, true)
	s.drawPhotoFocus(p, r)
	if s.shutterFlash > 0 {
		p.Fill(r, ui.RGBA(255, 255, 255, float32(0.8*s.shutterFlash)), 0)
	}

	// 驱动下一帧渲染（挂件节能模式自动降帧到 30/36 FPS；暂停期间换色也平滑完成过渡）
	if !s.paused {
		if s.isWidget && s.ecoLevel > 0.85 {
			p.AnimationFrameRate(30)
		} else if s.isWidget && s.ecoLevel > 0.45 {
			p.AnimationFrameRate(36)
		} else {
			p.AnimationFrame()
		}
	} else if s.themeBlend < 1.0 || s.shutterFlash > 0 || s.photoAnimating() {
		p.AnimationFrame()
	}
}
