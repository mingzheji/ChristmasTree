package main

import (
	"math"
	"math/rand/v2"
	"slices"
	"time"
)

// MediaPipe 21 手部关键点骨骼连线表。
var handBonePairs = [][2]int{
	{0, 1}, {1, 2}, {2, 3}, {3, 4}, // 拇指
	{0, 5}, {5, 6}, {6, 7}, {7, 8}, // 食指
	{0, 9}, {9, 10}, {10, 11}, {11, 12}, // 中指
	{0, 13}, {13, 14}, {14, 15}, {15, 16}, // 无名指
	{0, 17}, {17, 18}, {18, 19}, {19, 20}, // 小指
	{5, 9}, {9, 13}, {13, 17}, // 掌骨横连
}

var fingertipSet = map[int]bool{
	4: true, 8: true, 12: true, 16: true, 20: true,
}

// shockWave 表示手势触发瞬间的扩散能量光环、过程式魔法阵与变形镜头耀斑。
type shockWave struct {
	x, y       float64
	radius     float64
	maxR       float64
	speed      float64
	alpha      float64
	anamorphic float64 // >0 时中心叠一层电影级横向光刃
	mandala    float64 // >0 时中心展开旋转金色星芒法阵
	color      rgb3
}

// handInteractState 保存摄像头隔空手势的平滑状态、防抖计时与风场参数。
type handInteractState struct {
	camEnabled bool
	camReady   bool
	active     bool
	hands      int
	energy     float64 // 0..1 极光与光环平滑能量
	x, y       float64 // 归一化平滑掌心坐标 (0..1)
	ix, iy     float64 // 归一化平滑食指尖坐标 (0..1)
	vx, vy     float64 // 归一化掌心速度
	openness   float64 // 0..1 连续五指张开度
	gesture    string
	statusText string

	holdGesture   string
	holdTime      float64
	holdProgress  float64 // 0..1 当前蓄力进度（绘制在魔法光环上）
	openLatched   bool
	fistLatched   bool
	peaceCooldown float64
	wishCooldown  float64

	prevRotValid   bool
	prevRotX       float64
	prevRotY       float64
	prevPinchValid bool
	prevPinch      float64
	prevSpan2Valid bool
	prevSpan2      float64
	prevWandValid  bool
	prevWandX      float64
	prevWandY      float64

	windX, windY float64 // 挥手吹动漫天雪花的瞬时风场

	lm  [][2]float64
	lm2 [][2]float64

	nebulaNearIdx []int
}

func (s *treeScene) triggerScatterByGesture(originX, originY float64) {
	s.markInteraction()
	s.scattered = true
	s.clickTopperPulse = 1.0

	// 冲击波光环 + 电影级横向耀斑
	s.spawnShockWave(originX, originY, 36, max(s.width, s.height)*0.58, 720, 0.92, 1.0, s.curVis.star[1])
	s.spawnShockWave(originX, originY, 18, max(s.width, s.height)*0.40, 520, 0.68, 0.0, s.curVis.ring)
	s.spawnSoftBloom(originX, originY)

	// 给所有粒子一个短暂的向外爆散初速，爆发感十足
	for i := range s.treeParticles {
		p := &s.treeParticles[i]
		ang := math.Atan2(p.z, p.x) + randRange(-0.25, 0.25)
		push := randRange(180, 420)
		p.fvx += math.Cos(ang) * push
		p.fvz += math.Sin(ang) * push
		p.fvy += randRange(-140, 140)
	}

	if s.audio != nil {
		s.audio.PlayScatter(s.isWidget)
	}
	if s.onToast != nil {
		s.onToast("✋ 张掌爆散 · 化作银河星云", true)
	}
}

func (s *treeScene) triggerGatherByGesture(originX, originY float64) {
	s.markInteraction()
	fromNebula := s.scattered
	s.replay(fromNebula)
	s.clickTopperPulse = 1.0
	s.spawnShockWave(originX, originY, 24, max(s.width, s.height)*0.44, 560, 0.85, 0.85, s.curVis.ring)
	if s.onToast != nil {
		if fromNebula {
			s.onToast("✊ 握拳凝聚 · 星尘螺旋成树", true)
		} else {
			s.onToast("✊ 握拳重播 · 螺旋星尘汇聚", true)
		}
	}
}

func (s *treeScene) triggerWishRain(ox, oy, w, h float64) {
	s.markInteraction()
	s.clickTopperPulse = 1.35
	cx := ox + w*0.5
	cy := oy + h*0.36
	s.spawnShockWave(cx, cy, 30, max(w, h)*0.65, 680, 0.95, 1.0, s.curVis.star[0])
	s.spawnShockWave(cx, cy, 18, max(w, h)*0.42, 460, 0.72, 0.0, s.curVis.firefly)

	// 爆发满屏金色许愿星雨
	t := s.theme()
	for i := 0; i < 64 && len(s.burstList) < 220; i++ {
		ang := randRange(0, math.Pi*2)
		spd := randRange(1.4, 7.2)
		sp := spriteFlare
		if i%3 == 0 {
			sp = spriteSnowflake
		} else if i%2 == 0 {
			sp = spriteGlow
		}
		col := pickRGB(t.star)
		if i%4 == 0 {
			col = pickRGB(t.ornaments)
		}
		s.burstList = append(s.burstList, burstDust{
			x:      w*0.5 + randRange(-80, 80),
			y:      h*0.34 + randRange(-60, 60),
			vx:     math.Cos(ang) * spd,
			vy:     math.Sin(ang)*spd - randRange(0.8, 2.4),
			size:   randRange(8, 20),
			alpha:  1.0,
			decay:  randRange(0.008, 0.016),
			color:  col,
			sprite: sp,
		})
	}
	// 许愿联动彩蛋：同时召唤星尘驯鹿雪橇飞越极光弯月！
	if !s.sleigh.active {
		s.summonReindeerSleigh(false)
	}
	if s.audio != nil {
		s.audio.PlayWishChord()
	}
	if s.onToast != nil {
		s.onToast("🙏 双手合十 · 许愿星雨与驯鹿雪橇降临", true)
	}
}

func (s *treeScene) spawnShockWave(x, y, startR, maxR, speed, alpha, anamorphic float64, col rgb3) {
	if len(s.shockWaves) >= 8 {
		s.shockWaves = s.shockWaves[1:]
	}
	mandala := 0.0
	if anamorphic > 0.5 {
		mandala = 0.95
	}
	s.shockWaves = append(s.shockWaves, shockWave{
		x:          x,
		y:          y,
		radius:     startR,
		maxR:       maxR,
		speed:      speed,
		alpha:      alpha,
		anamorphic: anamorphic,
		mandala:    mandala,
		color:      col,
	})
}

// updateCameraGesture 消费最新摄像头手势帧，更新旋转、缩放、开合、风场与五声音阶竖琴。
func (s *treeScene) updateCameraGesture(dt, ox, oy, w, h float64) {
	hs := &s.hand
	if hs.peaceCooldown > 0 {
		hs.peaceCooldown = max(0, hs.peaceCooldown-dt)
	}
	if hs.wishCooldown > 0 {
		hs.wishCooldown = max(0, hs.wishCooldown-dt)
	}

	// 雪花风场自然衰减
	windDecay := math.Exp(-3.2 * dt)
	hs.windX *= windDecay
	hs.windY *= windDecay

	if s.isWidget || s.camGesture == nil {
		hs.camEnabled = false
		hs.active = false
		hs.energy *= math.Exp(-6.0 * dt)
		return
	}

	enabled, ready, statusText, fr := s.camGesture.Snapshot()
	hs.camEnabled = enabled
	hs.camReady = ready
	hs.statusText = statusText

	frameFresh := enabled && ready && fr.OK && fr.Hand && !fr.At.IsZero() && time.Since(fr.At) < 420*time.Millisecond
	if !frameFresh {
		hs.active = false
		hs.hands = 0
		hs.gesture = ""
		hs.holdGesture = ""
		hs.holdTime = 0
		hs.holdProgress = 0
		hs.prevRotValid = false
		hs.prevPinchValid = false
		hs.prevSpan2Valid = false
		hs.prevWandValid = false
		hs.openLatched = false
		hs.fistLatched = false
		hs.energy += (0 - hs.energy) * (1.0 - math.Exp(-6.5*dt))
		hs.openness += (0.5 - hs.openness) * (1.0 - math.Exp(-4.0*dt))
		if !enabled {
			hs.lm = nil
			hs.lm2 = nil
		}
		return
	}

	// 手部在画面中：平滑插值位置与能量
	wasActive := hs.active
	hs.active = true
	hs.hands = fr.Hands
	hs.gesture = fr.Gesture
	hs.lm = fr.LM
	hs.lm2 = fr.LM2
	s.markInteraction()

	posLerp := 1.0 - math.Exp(-18.0*dt)
	if !wasActive {
		hs.x, hs.y = fr.X, fr.Y
		hs.ix, hs.iy = fr.IndexX, fr.IndexY
		hs.openness = fr.Openness
	} else {
		hs.x += (fr.X - hs.x) * posLerp
		hs.y += (fr.Y - hs.y) * posLerp
		hs.ix += (fr.IndexX - hs.ix) * posLerp
		hs.iy += (fr.IndexY - hs.iy) * posLerp
		hs.openness += (fr.Openness - hs.openness) * (1.0 - math.Exp(-12.0*dt))
	}
	hs.vx += (fr.VX - hs.vx) * (1.0 - math.Exp(-12.0*dt))
	hs.vy += (fr.VY - hs.vy) * (1.0 - math.Exp(-12.0*dt))
	hs.energy += (1.0 - hs.energy) * (1.0 - math.Exp(-9.5*dt))

	// 挥手驱动漫天雪花风场
	if math.Hypot(hs.vx, hs.vy) > 0.28 {
		hs.windX = clampFloat(hs.windX+hs.vx*dt*14.0, -7.5, 7.5)
		hs.windY = clampFloat(hs.windY+hs.vy*dt*5.5, -2.8, 3.6)
	}

	// 手掌或指尖在画布中的像素坐标
	palmPxX := ox + hs.x*w
	palmPxY := oy + hs.y*h
	wandPxX := ox + hs.ix*w
	wandPxY := oy + hs.iy*h

	// 解除反向滞回锁
	if fr.Gesture != "open" && hs.openness < 0.56 {
		hs.openLatched = false
	}
	if fr.Gesture != "fist" && hs.openness > 0.44 {
		hs.fistLatched = false
	}

	// 连续手势蓄力计时（防误触）
	switch fr.Gesture {
	case "open", "fist", "peace", "prayer":
		if hs.holdGesture == fr.Gesture {
			hs.holdTime += dt
		} else {
			hs.holdGesture = fr.Gesture
			hs.holdTime = dt
		}
	default:
		hs.holdGesture = ""
		hs.holdTime = 0
		hs.holdProgress = 0
	}

	// 1. 张开手掌 -> 圣诞树爆散为银河星云
	if fr.Gesture == "open" && !s.scattered && !hs.openLatched {
		const openHoldReq = 0.22
		hs.holdProgress = clampFloat(hs.holdTime/openHoldReq, 0, 1)
		if hs.holdTime >= openHoldReq {
			hs.openLatched = true
			hs.fistLatched = false
			hs.holdProgress = 0
			s.triggerScatterByGesture(palmPxX, palmPxY)
		}
	} else if fr.Gesture == "fist" && !hs.fistLatched {
		// 2. 合上手掌/握拳 -> 星尘螺旋聚合成圣诞树
		const fistHoldReq = 0.20
		if s.scattered || s.assembleTime > stairClimbDur+0.9 {
			hs.holdProgress = clampFloat(hs.holdTime/fistHoldReq, 0, 1)
			if hs.holdTime >= fistHoldReq {
				hs.fistLatched = true
				hs.openLatched = false
				hs.holdProgress = 0
				s.triggerGatherByGesture(palmPxX, palmPxY)
			}
		} else {
			hs.holdProgress = 0
		}
	} else if fr.Gesture == "peace" && hs.peaceCooldown <= 0 {
		// 3. 比耶 ✌️ -> 从手部高度向外波浪染色切换主题
		const peaceHoldReq = 0.28
		hs.holdProgress = clampFloat(hs.holdTime/peaceHoldReq, 0, 1)
		if hs.holdTime >= peaceHoldReq {
			hs.peaceCooldown = 1.35
			hs.holdTime = 0
			hs.holdProgress = 0
			s.themeWaveOriginY = clampFloat(hs.y, 0.05, 0.95)
			s.cycleTheme(false)
			s.spawnShockWave(palmPxX, palmPxY, 26, max(w, h)*0.52, 640, 0.84, 0.75, s.curVis.star[0])
			if s.audio != nil {
				s.audio.PlayThemeChime()
			}
			if s.onToast != nil {
				s.onToast("✌️ 光浪换色 · "+s.theme().label, true)
			}
		}
	} else if fr.Gesture == "prayer" && hs.wishCooldown <= 0 {
		// 4. 双手合十 🙏 -> 许愿星雨爆发
		const wishHoldReq = 0.26
		hs.holdProgress = clampFloat(hs.holdTime/wishHoldReq, 0, 1)
		if hs.holdTime >= wishHoldReq {
			hs.wishCooldown = 2.2
			hs.holdTime = 0
			hs.holdProgress = 0
			s.triggerWishRain(ox, oy, w, h)
		}
	} else {
		hs.holdProgress = 0
	}

	// 5. 连续交互：双指捏合 / 双手展开缩放
	if fr.Gesture == "pinch" {
		if hs.prevPinchValid {
			dp := fr.Pinch - hs.prevPinch
			if math.Abs(dp) > 0.006 {
				s.applyZoomFactor(math.Exp(dp * 2.4))
			}
		}
		hs.prevPinch = fr.Pinch
		hs.prevPinchValid = true
	} else {
		hs.prevPinchValid = false
	}

	if fr.Gesture == "spread2" && fr.Span2 > 0.05 {
		if hs.prevSpan2Valid {
			ds := fr.Span2 - hs.prevSpan2
			if math.Abs(ds) > 0.005 {
				s.applyZoomFactor(math.Exp(ds * 2.6))
			}
		}
		hs.prevSpan2 = fr.Span2
		hs.prevSpan2Valid = true
	} else {
		hs.prevSpan2Valid = false
	}

	// 6. 单指仙女棒 ☝️ -> 星尘拖尾 + 五声音阶水晶风铃
	if fr.Gesture == "point" {
		if len(s.wandTrail) < 190 {
			for k := 0; k < 2; k++ {
				sp := spriteGlow
				if rand.Float64() < 0.42 {
					sp = spriteFlare
				}
				s.wandTrail = append(s.wandTrail, wandDust{
					x:      wandPxX - ox + randRange(-4, 4),
					y:      wandPxY - oy + randRange(-4, 4),
					vx:     hs.vx*0.8 + randRange(-0.45, 0.45),
					vy:     hs.vy*0.6 + randRange(-0.7, 0.2),
					size:   randRange(6.0, 14.5),
					alpha:  0.90,
					color:  s.curVis.star[k%3],
					sprite: sp,
				})
			}
		}
		if hs.prevWandValid {
			moved := math.Hypot(hs.ix-hs.prevWandX, hs.iy-hs.prevWandY)
			if moved > 0.016 && s.audio != nil {
				// 屏幕越上方音调越清脆 (1.0 - iy)
				s.audio.PlayWandNote(1.0 - hs.iy)
			}
		}
		hs.prevWandX, hs.prevWandY = hs.ix, hs.iy
		hs.prevWandValid = true
	} else {
		hs.prevWandValid = false
	}

	// 7. 手掌平移/升降 -> 隔空 360° 惯性旋转与俯仰（排除捏合/单指/合十防干扰）
	if fr.Gesture == "neutral" || fr.Gesture == "open" || fr.Gesture == "fist" {
		if hs.prevRotValid {
			dx := hs.x - hs.prevRotX
			dy := hs.y - hs.prevRotY
			if math.Abs(dx) > 0.002 || math.Abs(dy) > 0.002 {
				s.rotY += dx * 4.4
				s.dragVelY = clampFloat(s.dragVelY*0.65+dx*1.15*0.35, -0.095, 0.095)
				s.applySoftTiltDelta(dy * h * 0.55)
			}
		}
		hs.prevRotX, hs.prevRotY = hs.x, hs.y
		hs.prevRotValid = true
	} else {
		hs.prevRotValid = false
	}
}

// applyHandForceToParticle 为单个 3D 粒子施加隔空手势斥力/涡流场（树态拨动回弹，星云态掌心星系旋涡）。
func (s *treeScene) applyHandForceToParticle(p *treeParticle, dt, ox, oy, w, h, cosY, sinY float64) {
	// 1. 弹簧回位与空气阻尼（帧率无关）
	springK := 15.5
	damp := math.Exp(-5.2 * dt)
	if s.scattered {
		springK = 5.5
		damp = math.Exp(-3.4 * dt)
	}
	p.fvx = (p.fvx - p.fx*springK*dt) * damp
	p.fvy = (p.fvy - p.fy*springK*dt) * damp
	p.fvz = (p.fvz - p.fz*springK*dt) * damp

	// 2. 活跃手部物理场
	hs := &s.hand
	if hs.active && hs.energy > 0.06 && p.pscale > 0.05 {
		hx := ox + hs.x*w
		hy := oy + hs.y*h
		if hs.gesture == "point" {
			hx = ox + hs.ix*w
			hy = oy + hs.iy*h
		}
		sdx := p.psx - hx
		sdy := p.psy - hy
		distSq := sdx*sdx + sdy*sdy

		if !s.scattered {
			// 树态：手掌/指尖拨动附近星尘并卷起细腻旋涡
			radius := 138.0
			if hs.gesture == "point" {
				radius = 115.0
			}
			if distSq < radius*radius && distSq > 1.0 {
				dist := math.Sqrt(distSq)
				falloff := 1.0 - dist/radius
				falloff *= falloff
				nx := sdx / dist
				ny := sdy / dist

				// 径向拨开 + 轻微旋涡 + 随手掌速度拖曳
				strength := 560.0 * falloff * hs.energy
				if hs.gesture == "point" {
					strength *= 1.25
				}
				screenFx := (nx*strength - ny*strength*0.38 + hs.vx*240.0*falloff) * dt
				screenFy := (ny*strength + nx*strength*0.38 + hs.vy*200.0*falloff) * dt

				// 将屏幕 X 推力反旋转回 3D 局部 XZ 平面，保证各个视角都精准贴手
				p.fvx += screenFx * cosY
				p.fvz += -screenFx * sinY
				p.fvy += screenFy
			}
		} else if hs.gesture != "fist" {
			// 星云态：掌心形成引力微星系旋涡，星尘绕手公转
			radius := 270.0
			if distSq < radius*radius && distSq > 16.0 {
				dist := math.Sqrt(distSq)
				falloff := 1.0 - dist/radius
				nx := sdx / dist
				ny := sdy / dist
				// 切向公转 + 轻柔向心吸引（留出 48px 亮核空洞）
				radial := -165.0 * falloff
				if dist < 56.0 {
					radial = 240.0 * (1.0 - dist/56.0)
				}
				tangential := 320.0 * falloff
				screenFx := (nx*radial - ny*tangential) * hs.energy * dt
				screenFy := (ny*radial + nx*tangential) * hs.energy * dt

				p.fvx += screenFx * cosY
				p.fvz += -screenFx * sinY
				p.fvy += screenFy
			}
		}
	}

	p.fx = clampFloat(p.fx+p.fvx*dt, -170, 170)
	p.fy = clampFloat(p.fy+p.fvy*dt, -170, 170)
	p.fz = clampFloat(p.fz+p.fvz*dt, -170, 170)
	if math.Abs(p.fx) < 0.02 && math.Abs(p.fvx) < 0.05 {
		p.fx, p.fvx = 0, 0
	}
	if math.Abs(p.fy) < 0.02 && math.Abs(p.fvy) < 0.05 {
		p.fy, p.fvy = 0, 0
	}
	if math.Abs(p.fz) < 0.02 && math.Abs(p.fvz) < 0.05 {
		p.fz, p.fvz = 0, 0
	}
}

// pushShockWavesAndConstellations 渲染冲击波光环、星云星座连线与全息星尘手 HUD。
func (s *treeScene) pushHandVisuals(dt, ox, oy, w, h float64, glowMode float32) {
	vis := &s.curVis

	// 1. 冲击波扩散光环 + 双层旋转星芒法阵 + 电影变形镜头耀斑
	for i := len(s.shockWaves) - 1; i >= 0; i-- {
		sw := &s.shockWaves[i]
		if !s.paused {
			sw.radius += sw.speed * dt
			sw.speed *= math.Exp(-1.6 * dt)
			sw.alpha *= math.Exp(-2.35 * dt)
			sw.anamorphic *= math.Exp(-4.2 * dt)
			sw.mandala *= math.Exp(-3.1 * dt)
		}
		if sw.radius > sw.maxR || sw.alpha < 0.012 {
			s.shockWaves = slices.Delete(s.shockWaves, i, i+1)
			continue
		}
		s.pushQuad(float32(sw.x), float32(sw.y), float32(sw.radius), float32(sw.radius), sw.color, float32(sw.alpha), spriteRing, 0, glowMode)
		if sw.mandala > 0.02 {
			mR := float32(min(sw.radius*0.82, 230.0))
			s.pushQuad(float32(sw.x), float32(sw.y), mR, mR, vis.star[1], float32(sw.mandala*0.82), spriteMandala, float32(s.time*1.1), glowMode)
			s.pushQuad(float32(sw.x), float32(sw.y), mR*0.66, mR*0.66, vis.ring, float32(sw.mandala*0.68), spriteMandala, float32(-s.time*1.65), glowMode)
		}
		if sw.anamorphic > 0.02 {
			bw := float32(180 + sw.radius*1.45)
			bh := float32(28 + sw.anamorphic*26)
			s.pushQuad(float32(sw.x), float32(sw.y), bw, bh, vis.star[0], float32(sw.anamorphic*0.88), spriteAnamorphic, 0, glowMode)
		}
	}

	if s.isWidget {
		return
	}

	hs := &s.hand
	if !hs.camEnabled {
		return
	}

	// 2. 星云态：手掌附近亮星之间的星座连线
	if s.scattered && hs.active && hs.energy > 0.25 && len(s.renderIdx) > 0 {
		hx := ox + hs.x*w
		hy := oy + hs.y*h
		hs.nebulaNearIdx = hs.nebulaNearIdx[:0]
		for _, idx := range s.renderIdx {
			p := &s.treeParticles[idx]
			if p.kind == kindLeaf && idx%3 != 0 {
				continue
			}
			if math.Hypot(p.psx-hx, p.psy-hy) < 220 {
				hs.nebulaNearIdx = append(hs.nebulaNearIdx, idx)
				if len(hs.nebulaNearIdx) >= 18 {
					break
				}
			}
		}
		lineCol := lerpRGB(vis.ring, vis.star[0], 0.45)
		for i := 0; i < len(hs.nebulaNearIdx); i++ {
			pa := &s.treeParticles[hs.nebulaNearIdx[i]]
			links := 0
			for j := i + 1; j < len(hs.nebulaNearIdx) && links < 2; j++ {
				pb := &s.treeParticles[hs.nebulaNearIdx[j]]
				d := math.Hypot(pa.psx-pb.psx, pa.psy-pb.psy)
				if d > 28 && d < 125 {
					links++
					s.pushStarLine(pa.psx, pa.psy, pb.psx, pb.psy, lineCol, float32((1.0-d/125.0)*0.34*hs.energy), 2.4, glowMode)
				}
			}
		}
	}

	// 3. 画面内全息魔法光标 / 掌心光环
	if hs.active && hs.energy > 0.04 {
		cx := ox + hs.x*w
		cy := oy + hs.y*h
		if hs.gesture == "point" {
			cx = ox + hs.ix*w
			cy = oy + hs.iy*h
		}

		ringCol := vis.ring
		coreCol := vis.star[0]
		ringR := 28.0 + hs.openness*26.0
		switch hs.gesture {
		case "open":
			ringCol = vis.star[1]
			ringR = 46.0 + hs.openness*24.0
		case "fist":
			ringCol = vis.firefly
			ringR = 20.0 + (1.0-hs.holdProgress)*12.0
		case "point":
			ringCol = vis.star[0]
			ringR = 20.0
		case "pinch":
			ringCol = vis.mist
			ringR = 24.0 + clampFloat(hs.openness*20.0, 0, 20)
		case "peace":
			ringCol = vis.star[2]
			ringR = 36.0
		case "prayer":
			ringCol = vis.star[0]
			ringR = 52.0
		}

		e := float32(hs.energy)
		// 奇异博士式双层反旋金色星芒法阵（随手势蓄力或张掌/合十动态盛放！）
		mandalaBoost := 0.34 + hs.holdProgress*0.66
		if hs.gesture == "open" || hs.gesture == "prayer" || hs.gesture == "peace" {
			mandalaBoost = max(mandalaBoost, 0.72)
		}
		outerMR := float32(ringR * (1.28 + hs.holdProgress*0.42))
		innerMR := float32(ringR * (0.82 + hs.holdProgress*0.24))
		s.pushQuad(float32(cx), float32(cy), outerMR, outerMR, ringCol, float32(0.76*mandalaBoost)*e, spriteMandala, float32(s.time*0.95), glowMode)
		s.pushQuad(float32(cx), float32(cy), innerMR, innerMR, coreCol, float32(0.68*mandalaBoost)*e, spriteMandala, float32(-s.time*1.55), glowMode)
		s.pushQuad(float32(cx), float32(cy), float32(ringR*0.62), float32(ringR*0.62), coreCol, 0.32*e, spriteBokeh, 0, glowMode)
		s.pushQuad(float32(cx), float32(cy), 18*e, 18*e, coreCol, 0.90*e, spriteFlare, float32(s.time*0.9), glowMode)
		if hs.gesture == "open" || hs.gesture == "point" || hs.gesture == "prayer" {
			s.pushQuad(float32(cx), float32(cy), float32(ringR*1.65), 14*e, ringCol, 0.45*e, spriteAnamorphic, 0, glowMode)
		}

		// 手势蓄力进度弧（外沿逐颗点亮星轨宝石）
		if hs.holdProgress > 0.02 {
			dots := 14
			lit := int(math.Ceil(hs.holdProgress * float64(dots)))
			for k := 0; k < lit; k++ {
				ang := -math.Pi/2 + float64(k)/float64(dots)*math.Pi*2
				px := cx + math.Cos(ang)*(float64(outerMR)+6)
				py := cy + math.Sin(ang)*(float64(outerMR)+6)
				s.pushQuad(float32(px), float32(py), 5.8, 5.8, vis.star[0], 0.94*e, spriteGlow, 0, glowMode)
			}
		}
	}

	// 4. 右下角全息星尘手骨架 HUD（零隐私暴露、纯 GPU 发光粒子绘制）
	hudW := 184.0
	hudH := 138.0
	hudX := ox + w - hudW - 22.0
	hudY := oy + h - hudH - 22.0
	hudCX := hudX + hudW*0.5
	hudCY := hudY + hudH*0.5

	// 柔光全息底座光环
	s.pushQuad(float32(hudCX), float32(hudCY), float32(hudW*0.52), float32(hudH*0.52), vis.ring, 0.14, spriteSoftDisc, 0, glowMode)
	s.pushQuad(float32(hudCX), float32(hudCY), float32(hudH*0.47), float32(hudH*0.47), vis.mist, 0.22, spriteRing, float32(s.time*0.4), glowMode)

	if hs.active && len(hs.lm) >= 21 {
		s.pushHologramHand(hs.lm, hudX, hudY, hudW, hudH, vis.star[0], vis.ring, float32(hs.energy), glowMode)
		if len(hs.lm2) >= 21 {
			s.pushHologramHand(hs.lm2, hudX, hudY, hudW, hudH, vis.star[1], vis.mist, float32(hs.energy*0.88), glowMode)
		}
	} else {
		// 等待手掌入镜时的呼吸扫描光环
		scanR := float32(18.0 + 18.0*(0.5+0.5*math.Sin(s.time*2.6)))
		s.pushQuad(float32(hudCX), float32(hudCY), scanR, scanR, vis.ring, 0.36, spriteRing, 0, glowMode)
		s.pushQuad(float32(hudCX), float32(hudCY), 9, 9, vis.star[0], 0.55, spriteFlare, float32(s.time*0.6), glowMode)
	}
}

func (s *treeScene) pushHologramHand(lm [][2]float64, boxX, boxY, boxW, boxH float64, tipCol, boneCol rgb3, alpha float32, glowMode float32) {
	padX := boxW * 0.10
	padY := boxH * 0.10
	innerW := boxW - padX*2
	innerH := boxH - padY*2

	// 绘制星尘能量骨骼连线
	for _, pair := range handBonePairs {
		a := lm[pair[0]]
		b := lm[pair[1]]
		x1 := boxX + padX + a[0]*innerW
		y1 := boxY + padY + a[1]*innerH
		x2 := boxX + padX + b[0]*innerW
		y2 := boxY + padY + b[1]*innerH
		s.pushStarLine(x1, y1, x2, y2, boneCol, 0.52*alpha, 3.0, glowMode)
	}

	// 绘制 21 个发光关节与璀璨指尖星芒
	for i := 0; i < 21; i++ {
		px := boxX + padX + lm[i][0]*innerW
		py := boxY + padY + lm[i][1]*innerH
		if fingertipSet[i] {
			s.pushQuad(float32(px), float32(py), 7.8, 7.8, tipCol, 0.95*alpha, spriteFlare, 0, glowMode)
		} else if i == 0 {
			s.pushQuad(float32(px), float32(py), 6.4, 6.4, tipCol, 0.80*alpha, spriteGlow, 0, glowMode)
		} else {
			s.pushQuad(float32(px), float32(py), 4.2, 4.2, boneCol, 0.72*alpha, spriteGlow, 0, glowMode)
		}
	}
}

// pushStarLine 用单次 Instanced 批处理的发光微粒绘制两点之间的轻盈全息光轨线。
func (s *treeScene) pushStarLine(x1, y1, x2, y2 float64, col rgb3, alpha, dotSize, glowMode float32) {
	dist := math.Hypot(x2-x1, y2-y1)
	if dist < 2.0 {
		return
	}
	steps := int(clampFloat(dist/7.5, 2, 16))
	for k := 1; k < steps; k++ {
		t := float64(k) / float64(steps)
		px := x1 + (x2-x1)*t
		py := y1 + (y2-y1)*t
		s.pushQuad(float32(px), float32(py), dotSize, dotSize, col, alpha, spriteGlow, 0, glowMode)
	}
}
