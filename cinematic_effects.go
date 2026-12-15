package main

import (
	"math"
	"math/rand/v2"
	"slices"
)

type sleighSpark struct {
	x, y, vx, vy, size, alpha, decay float64
	color                            rgb3
	sprite                           float32
}

type reindeerSleighState struct {
	active    bool
	progress  float64 // 0..1 穿越夜空进度
	dir       float64 // +1 左->右, -1 右->左
	baseYFrac float64 // 基础高度比例 (0.12..0.21)
	ampY      float64 // 飞行正弦起伏幅度
	speed     float64 // 进度/秒
	cooldown  float64 // 每趟飞出画面后的短暂衔接停顿（秒）
	trail     []sleighSpark
}

func newReindeerSleighState() reindeerSleighState {
	return reindeerSleighState{
		active:    true,
		progress:  0.04,
		dir:       1.0,
		baseYFrac: 0.16,
		ampY:      24.0,
		speed:     1.0 / 12.0,
		cooldown:  1.4,
		trail:     make([]sleighSpark, 0, 140),
	}
}

func smoothStep01(u float64) float64 {
	c := clampFloat(u, 0, 1)
	return c * c * (3.0 - 2.0*c)
}

// launchSleighPass 启动新一趟驯鹿雪橇飞越极光弯月。
func (s *treeScene) launchSleighPass(withSound bool) {
	if s.isWidget {
		return
	}
	sl := &s.sleigh
	sl.active = true
	sl.progress = 0
	// 交替或偏好左 -> 右飞越右上角弯月
	if sl.dir >= 0 && rand.Float64() < 0.35 {
		sl.dir = -1.0
	} else {
		sl.dir = 1.0
	}
	sl.baseYFrac = randRange(0.13, 0.21)
	sl.ampY = randRange(18, 30)
	sl.speed = 1.0 / randRange(11.0, 13.5)
	sl.cooldown = randRange(1.2, 2.4)

	if withSound && s.audio != nil {
		s.audio.PlaySleighBells()
	}
}

// summonReindeerSleigh 立即从头启动一趟伴随银铃音效的驯鹿雪橇（供双手合十许愿联动）。
func (s *treeScene) summonReindeerSleigh(withToast bool) {
	if s.isWidget {
		return
	}
	s.launchSleighPass(true)
	if withToast && s.onToast != nil {
		s.onToast("🦌 星尘驯鹿雪橇掠过极光弯月", true)
	}
}

// updateAndPushReindeerSleigh 更新并绘制极光夜空中由发光星尘勾勒的圣诞驯鹿雪橇与璀璨尾迹。
func (s *treeScene) updateAndPushReindeerSleigh(dt, ox, oy, w, h, eco float64, glowMode float32) {
	if s.isWidget {
		return
	}
	sl := &s.sleigh
	frameScale := dt * 60.0
	if s.paused {
		frameScale = 0
	}

	if !sl.active {
		if !s.paused {
			sl.cooldown -= dt
			if sl.cooldown <= 0 {
				// 持续循环巡航时静默衔接，避免反复打扰八音盒旋律
				s.launchSleighPass(false)
			}
		}
	} else if !s.paused {
		sl.progress += sl.speed * dt
		if sl.progress >= 1.06 {
			sl.active = false
			sl.cooldown = randRange(1.2, 2.2)
		}
	}

	vis := &s.curVis
	goldCol := vis.star[1]
	brightCol := vis.star[0]
	rubyCol := hexRGB("#fb7185")

	// 1. 先更新并绘制雪橇遗留的漫天金色星尘尾迹
	for i := len(sl.trail) - 1; i >= 0; i-- {
		sp := &sl.trail[i]
		sp.x += sp.vx * frameScale
		sp.y += sp.vy * frameScale
		sp.vy += 0.008 * frameScale
		sp.alpha -= sp.decay * frameScale
		if sp.alpha <= 0 {
			sl.trail = slices.Delete(sl.trail, i, i+1)
			continue
		}
		rot := float32(0)
		if sp.sprite == spriteStreak {
			rot = float32(-math.Atan2(sp.vy, sp.vx))
		}
		s.pushQuad(float32(ox+sp.x), float32(oy+sp.y), float32(sp.size), float32(sp.size), sp.color, float32(sp.alpha), sp.sprite, rot, glowMode)
	}

	if !sl.active {
		return
	}

	// 2. 计算雪橇在夜空中的弧线轨迹
	u := sl.progress
	fade := smoothStep01(u/0.10) * (1.0 - smoothStep01((u-0.90)/0.14))
	if fade <= 0.01 {
		return
	}

	margin := 180.0
	var x float64
	if sl.dir > 0 {
		x = -margin + u*(w+margin*2)
	} else {
		x = w + margin - u*(w+margin*2)
	}
	archY := -math.Sin(clampFloat(u, 0, 1)*math.Pi) * h * 0.045
	waveY := math.Sin(u*math.Pi*3.0) * sl.ampY
	y := h*sl.baseYFrac + archY + waveY

	scale := clampFloat(min(w, h)/820.0, 0.72, 1.25)
	dir := sl.dir
	pt := func(lx, ly float64) (float64, float64) {
		return ox + x + lx*dir*scale, oy + y + ly*scale
	}

	// 雪橇整体柔和背景星雾光带
	gx, gy := pt(18, -2)
	s.pushQuad(float32(gx), float32(gy), float32(95*scale), float32(28*scale), vis.ring, float32(0.18*fade), spriteSoftDisc, 0, glowMode)

	// 3. 绘制星尘雪橇（弧形橇板 + 车厢 + 发光礼物堆 + 圣诞老人剪影）
	runnerPts := [][2]float64{
		{-74, 14}, {-62, 15}, {-48, 15}, {-34, 15}, {-22, 13}, {-13, 8}, {-11, 2},
	}
	for i, rp := range runnerPts {
		px, py := pt(rp[0], rp[1])
		sz := float32((3.6 + float64(i%2)*0.8) * scale)
		s.pushQuad(float32(px), float32(py), sz, sz, brightCol, float32(0.86*fade), spriteGlow, 0, glowMode)
	}
	sleighHull := [][2]float64{
		{-72, 3}, {-68, -6}, {-60, -10}, {-52, -4}, {-42, -2}, {-30, -3}, {-20, -6},
		{-62, 5}, {-48, 6}, {-34, 6}, {-23, 4},
		{-58, -14}, {-50, -16}, {-44, -12}, {-35, -15}, {-33, -21},
	}
	for i, hp := range sleighHull {
		px, py := pt(hp[0], hp[1])
		col := goldCol
		sp := spriteGlow
		sz := float32(4.2 * scale)
		if i == len(sleighHull)-1 {
			col = rubyCol // 圣诞帽微红星芒点缀
			sp = spriteFlare
			sz = float32(5.4 * scale)
		} else if i >= len(sleighHull)-4 {
			col = brightCol
		}
		s.pushQuad(float32(px), float32(py), sz, sz, col, float32(0.88*fade), sp, 0, glowMode)
	}

	// 4. 绘制 3 只奔腾的星尘驯鹿（领头鲁道夫带发光红鼻头！）+ 鎏金缰绳
	reindeerOffsets := []float64{26, 68, 112}
	prevReinX, prevReinY := pt(-22, -4)
	for rIdx, rx := range reindeerOffsets {
		gallop := math.Sin(s.time*8.5 + float64(rIdx)*1.15)
		bobY := gallop * 3.8
		frontLeg := gallop * 7.0
		backLeg := -gallop * 6.5

		neckX, neckY := pt(rx+8, -8+bobY)
		s.pushStarLine(prevReinX, prevReinY, neckX, neckY, vis.ring, float32(0.42*fade), float32(2.1*scale), glowMode)
		prevReinX, prevReinY = neckX, neckY

		body := [][2]float64{
			{rx - 11, 2 + bobY}, {rx - 4, 1 + bobY}, {rx + 3, 0 + bobY}, {rx + 9, -2 + bobY},
			{rx + 12, -9 + bobY}, {rx + 15, -14 + bobY}, {rx + 20, -14 + bobY},
		}
		for bIdx, bp := range body {
			px, py := pt(bp[0], bp[1])
			sz := float32(4.1 * scale)
			if bIdx >= 4 {
				sz = float32(3.6 * scale)
			}
			s.pushQuad(float32(px), float32(py), sz, sz, brightCol, float32(0.90*fade), spriteGlow, 0, glowMode)
		}

		antlers := [][2]float64{
			{rx + 13, -19 + bobY}, {rx + 10, -24 + bobY}, {rx + 16, -24 + bobY},
		}
		for _, ap := range antlers {
			px, py := pt(ap[0], ap[1])
			s.pushQuad(float32(px), float32(py), float32(2.8*scale), float32(2.8*scale), goldCol, float32(0.80*fade), spriteGlow, 0, glowMode)
		}

		legs := [][2]float64{
			{rx - 10 + backLeg*0.5, 9 + bobY}, {rx - 13 + backLeg, 15 + bobY},
			{rx + 7 + frontLeg*0.5, 8 + bobY}, {rx + 11 + frontLeg, 14 + bobY},
		}
		for _, lp := range legs {
			px, py := pt(lp[0], lp[1])
			s.pushQuad(float32(px), float32(py), float32(3.0*scale), float32(3.0*scale), goldCol, float32(0.76*fade), spriteGlow, 0, glowMode)
		}

		if rIdx == len(reindeerOffsets)-1 {
			nx, ny := pt(rx+23, -13+bobY)
			s.pushQuad(float32(nx), float32(ny), float32(10.5*scale), float32(10.5*scale), rubyCol, float32(0.98*fade), spriteFlare, 0, glowMode)
			s.pushQuad(float32(nx), float32(ny), float32(22*scale), float32(5.5*scale), rubyCol, float32(0.55*fade), spriteAnamorphic, 0, glowMode)
		}
	}

	// 5. 持续向后撒落璀璨金色星尘尾迹（含微光丝与星芒）
	if !s.paused && len(sl.trail) < 140 {
		for k := 0; k < 2; k++ {
			sx, sy := pt(randRange(-76, -54), randRange(-6, 15))
			sp := spriteGlow
			sz := randRange(4.0, 9.5) * scale
			if rand.Float64() < 0.28 {
				sp = spriteFlare
				sz *= 1.15
			} else if rand.Float64() < 0.30 {
				sp = spriteStreak
				sz *= 1.5
			}
			col := goldCol
			if k == 1 {
				col = brightCol
			}
			sl.trail = append(sl.trail, sleighSpark{
				x:      sx - ox,
				y:      sy - oy,
				vx:     -dir*randRange(0.8, 2.2) + randRange(-0.25, 0.25),
				vy:     randRange(0.15, 0.75),
				size:   sz,
				alpha:  0.88 * fade,
				decay:  randRange(0.011, 0.022),
				color:  col,
				sprite: sp,
			})
		}
	}
}
