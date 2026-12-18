package main

import (
	"math"
	"math/rand/v2"
	"sync"
	"time"

	"github.com/egoist/mygo/audio"
)

const (
	audioSampleRate  = 44100
	assembleSoundDur = 8.0
)

type melodyNote struct {
	freq float64
	dur  time.Duration
	bass float64
}

type melodyTrack struct {
	key   string
	label string
	notes []melodyNote
}

// 平安夜 (Silent Night)
var silentNightMelody = []melodyNote{
	{392.0, 620 * time.Millisecond, 196.0}, {440.0, 270 * time.Millisecond, 0}, {392.0, 440 * time.Millisecond, 0}, {329.63, 1150 * time.Millisecond, 130.81},
	{392.0, 620 * time.Millisecond, 196.0}, {440.0, 270 * time.Millisecond, 0}, {392.0, 440 * time.Millisecond, 0}, {329.63, 1150 * time.Millisecond, 130.81},
	{587.33, 740 * time.Millisecond, 196.0}, {587.33, 390 * time.Millisecond, 0}, {493.88, 1080 * time.Millisecond, 246.94},
	{523.25, 740 * time.Millisecond, 130.81}, {523.25, 390 * time.Millisecond, 0}, {392.0, 1120 * time.Millisecond, 196.0},
	{440.0, 720 * time.Millisecond, 174.61}, {440.0, 360 * time.Millisecond, 0}, {523.25, 560 * time.Millisecond, 0}, {493.88, 280 * time.Millisecond, 0}, {440.0, 420 * time.Millisecond, 0},
	{392.0, 560 * time.Millisecond, 130.81}, {440.0, 280 * time.Millisecond, 0}, {392.0, 420 * time.Millisecond, 0}, {329.63, 1150 * time.Millisecond, 164.81},
	{587.33, 740 * time.Millisecond, 196.0}, {587.33, 360 * time.Millisecond, 0}, {659.25, 560 * time.Millisecond, 0}, {587.33, 280 * time.Millisecond, 0}, {493.88, 420 * time.Millisecond, 0},
	{523.25, 960 * time.Millisecond, 130.81}, {659.25, 1160 * time.Millisecond, 196.0},
	{523.25, 560 * time.Millisecond, 130.81}, {392.0, 320 * time.Millisecond, 0}, {329.63, 460 * time.Millisecond, 0}, {392.0, 560 * time.Millisecond, 196.0}, {349.23, 320 * time.Millisecond, 0}, {293.66, 460 * time.Millisecond, 0}, {261.63, 1550 * time.Millisecond, 130.81},
}

// 铃儿响叮当 (Jingle Bells - C Major, 欢快清脆八音盒编排)
var jingleBellsMelody = []melodyNote{
	// 副歌第一句: Jingle bells, jingle bells, jingle all the way
	{659.25, 290 * time.Millisecond, 130.81}, {659.25, 290 * time.Millisecond, 0}, {659.25, 560 * time.Millisecond, 196.0},
	{659.25, 290 * time.Millisecond, 130.81}, {659.25, 290 * time.Millisecond, 0}, {659.25, 560 * time.Millisecond, 196.0},
	{659.25, 290 * time.Millisecond, 130.81}, {783.99, 290 * time.Millisecond, 0}, {523.25, 410 * time.Millisecond, 130.81}, {587.33, 190 * time.Millisecond, 0},
	{659.25, 980 * time.Millisecond, 130.81},

	// 副歌第二句: Oh what fun it is to ride in a one-horse open sleigh
	{698.46, 290 * time.Millisecond, 174.61}, {698.46, 290 * time.Millisecond, 0}, {698.46, 410 * time.Millisecond, 174.61}, {698.46, 190 * time.Millisecond, 0},
	{698.46, 290 * time.Millisecond, 130.81}, {659.25, 290 * time.Millisecond, 0}, {659.25, 290 * time.Millisecond, 130.81}, {659.25, 160 * time.Millisecond, 0}, {659.25, 160 * time.Millisecond, 0},
	{659.25, 290 * time.Millisecond, 146.83}, {587.33, 290 * time.Millisecond, 0}, {587.33, 290 * time.Millisecond, 196.0}, {659.25, 290 * time.Millisecond, 0},
	{587.33, 560 * time.Millisecond, 196.0}, {783.99, 580 * time.Millisecond, 196.0},

	// 副歌第三句: Jingle bells, jingle bells, jingle all the way
	{659.25, 290 * time.Millisecond, 130.81}, {659.25, 290 * time.Millisecond, 0}, {659.25, 560 * time.Millisecond, 196.0},
	{659.25, 290 * time.Millisecond, 130.81}, {659.25, 290 * time.Millisecond, 0}, {659.25, 560 * time.Millisecond, 196.0},
	{659.25, 290 * time.Millisecond, 130.81}, {783.99, 290 * time.Millisecond, 0}, {523.25, 410 * time.Millisecond, 130.81}, {587.33, 190 * time.Millisecond, 0},
	{659.25, 980 * time.Millisecond, 130.81},

	// 副歌第四句: Oh what fun it is to ride in a one-horse open sleigh!
	{698.46, 290 * time.Millisecond, 174.61}, {698.46, 290 * time.Millisecond, 0}, {698.46, 410 * time.Millisecond, 174.61}, {698.46, 190 * time.Millisecond, 0},
	{698.46, 290 * time.Millisecond, 130.81}, {659.25, 290 * time.Millisecond, 0}, {659.25, 290 * time.Millisecond, 130.81}, {659.25, 160 * time.Millisecond, 0}, {659.25, 160 * time.Millisecond, 0},
	{783.99, 290 * time.Millisecond, 196.0}, {783.99, 290 * time.Millisecond, 0}, {698.46, 290 * time.Millisecond, 196.0}, {587.33, 290 * time.Millisecond, 0},
	{523.25, 1180 * time.Millisecond, 130.81},

	// 主歌一段: Dashing through the snow...
	{392.00, 290 * time.Millisecond, 130.81}, {659.25, 290 * time.Millisecond, 0}, {587.33, 290 * time.Millisecond, 196.0}, {523.25, 290 * time.Millisecond, 0}, {392.00, 860 * time.Millisecond, 130.81},
	{392.00, 290 * time.Millisecond, 130.81}, {659.25, 290 * time.Millisecond, 0}, {587.33, 290 * time.Millisecond, 196.0}, {523.25, 290 * time.Millisecond, 0}, {440.00, 860 * time.Millisecond, 174.61},
	{440.00, 290 * time.Millisecond, 174.61}, {698.46, 290 * time.Millisecond, 0}, {659.25, 290 * time.Millisecond, 196.0}, {587.33, 290 * time.Millisecond, 0}, {493.88, 860 * time.Millisecond, 196.0},
	{783.99, 290 * time.Millisecond, 196.0}, {783.99, 290 * time.Millisecond, 0}, {698.46, 290 * time.Millisecond, 196.0}, {587.33, 290 * time.Millisecond, 0}, {659.25, 920 * time.Millisecond, 130.81},

	// 主歌二段: Bells on bobtail ring...
	{392.00, 290 * time.Millisecond, 130.81}, {659.25, 290 * time.Millisecond, 0}, {587.33, 290 * time.Millisecond, 196.0}, {523.25, 290 * time.Millisecond, 0}, {392.00, 860 * time.Millisecond, 130.81},
	{392.00, 290 * time.Millisecond, 130.81}, {659.25, 290 * time.Millisecond, 0}, {587.33, 290 * time.Millisecond, 196.0}, {523.25, 290 * time.Millisecond, 0}, {440.00, 860 * time.Millisecond, 174.61},
	{440.00, 290 * time.Millisecond, 174.61}, {698.46, 290 * time.Millisecond, 0}, {659.25, 290 * time.Millisecond, 196.0}, {587.33, 290 * time.Millisecond, 0},
	{783.99, 290 * time.Millisecond, 196.0}, {783.99, 290 * time.Millisecond, 0}, {783.99, 290 * time.Millisecond, 196.0}, {783.99, 290 * time.Millisecond, 0},
	{880.00, 290 * time.Millisecond, 174.61}, {783.99, 290 * time.Millisecond, 0}, {698.46, 290 * time.Millisecond, 196.0}, {587.33, 290 * time.Millisecond, 0},
	{523.25, 1180 * time.Millisecond, 130.81},
}

var melodyTracks = []melodyTrack{
	{key: "silent-night", label: "平安夜", notes: silentNightMelody},
	{key: "jingle-bells", label: "铃儿响叮当", notes: jingleBellsMelody},
}

// musicBeatState 记录当前八音盒敲击音符的实时节拍与音高信息，供视觉渲染做光效联动。
type musicBeatState struct {
	active    bool
	seq       uint64
	pitchNorm float64 // 0 (低音 C4) .. 1 (高音 E5)
	hasBass   bool
	ageSec    float64
}

// C 大调两八度五声音阶（无论手指怎么划动都清脆和谐、绝不跑调）
var pentatonicWandFreqs = []float64{
	523.25,  // C5
	587.33,  // D5
	659.25,  // E5
	783.99,  // G5
	880.00,  // A5
	1046.50, // C6
	1174.66, // D6
	1318.51, // E6
	1567.98, // G6
	1760.00, // A6
}

// soundEngine 使用 mygo/audio 跨平台原生音频（Windows/macOS 通用），合成粒子汇聚音效、手势风铃与圣诞八音盒。
type soundEngine struct {
	mu             sync.Mutex
	sfxOn          bool
	musicOn        bool
	trackIdx       int
	assembleSnd    *audio.Sound
	assemblePl     *audio.Player
	scatterSnd     *audio.Sound
	themeChimeSnd  *audio.Sound
	wishChordSnd   *audio.Sound
	sleighBellsSnd *audio.Sound
	wandNotes      []*audio.Sound
	lastWandAt     time.Time
	lastWandIdx    int
	noteCache      map[uint64]*audio.Sound
	musicStopCh    chan struct{}
	musicNoteIdx   int
	noteSeq        uint64
	lastNoteAt     time.Time
	lastNotePitch  float64
	lastNoteBass   bool
}

func newSoundEngine() *soundEngine {
	audio.SetLatency(audio.LatencyInteractive)
	wand := make([]*audio.Sound, len(pentatonicWandFreqs))
	for i, f := range pentatonicWandFreqs {
		wand[i] = synthWandChimeNote(f)
	}
	se := &soundEngine{
		sfxOn:          true,
		noteCache:      make(map[uint64]*audio.Sound, 40),
		assembleSnd:    synthAssembleSound(),
		scatterSnd:     synthScatterSound(),
		themeChimeSnd:  synthThemeChimeSound(),
		wishChordSnd:   synthWishChordSound(),
		sleighBellsSnd: synthSleighBellsSound(),
		wandNotes:      wand,
		lastWandIdx:    -1,
	}
	return se
}

func (se *soundEngine) TrackIdx() int {
	se.mu.Lock()
	defer se.mu.Unlock()
	return se.trackIdx
}

func (se *soundEngine) TrackLabel() string {
	se.mu.Lock()
	idx := se.trackIdx
	se.mu.Unlock()
	if idx < 0 || idx >= len(melodyTracks) {
		idx = 0
	}
	return melodyTracks[idx].label
}

func (se *soundEngine) SetTrack(idx int) string {
	if len(melodyTracks) == 0 {
		return ""
	}
	idx = ((idx % len(melodyTracks)) + len(melodyTracks)) % len(melodyTracks)

	se.mu.Lock()
	se.trackIdx = idx
	se.musicNoteIdx = 0
	wasPlaying := se.musicOn
	if wasPlaying {
		if se.musicStopCh != nil {
			close(se.musicStopCh)
		}
		ch := make(chan struct{})
		se.musicStopCh = ch
		se.mu.Unlock()
		go se.runMusicLoop(ch)
		return melodyTracks[idx].label
	}
	se.mu.Unlock()
	return melodyTracks[idx].label
}

// NextTrack 切换到下一首八音盒曲目；若当前未播放则自动开启播放。
func (se *soundEngine) NextTrack() (string, bool) {
	if len(melodyTracks) == 0 {
		return "", false
	}
	se.mu.Lock()
	nextIdx := (se.trackIdx + 1) % len(melodyTracks)
	se.trackIdx = nextIdx
	se.musicNoteIdx = 0
	if se.musicStopCh != nil {
		close(se.musicStopCh)
	}
	se.musicOn = true
	ch := make(chan struct{})
	se.musicStopCh = ch
	se.mu.Unlock()

	go se.runMusicLoop(ch)
	return melodyTracks[nextIdx].label, true
}

func (se *soundEngine) SfxEnabled() bool {
	se.mu.Lock()
	defer se.mu.Unlock()
	return se.sfxOn
}

func (se *soundEngine) MusicEnabled() bool {
	se.mu.Lock()
	defer se.mu.Unlock()
	return se.musicOn
}

func (se *soundEngine) MusicBeat() musicBeatState {
	se.mu.Lock()
	defer se.mu.Unlock()
	if !se.musicOn || se.noteSeq == 0 {
		return musicBeatState{}
	}
	return musicBeatState{
		active:    true,
		seq:       se.noteSeq,
		pitchNorm: se.lastNotePitch,
		hasBass:   se.lastNoteBass,
		ageSec:    time.Since(se.lastNoteAt).Seconds(),
	}
}

func (se *soundEngine) ToggleSfx() bool {
	se.mu.Lock()
	se.sfxOn = !se.sfxOn
	on := se.sfxOn
	pl := se.assemblePl
	if !on {
		se.assemblePl = nil
	}
	se.mu.Unlock()

	if !on && pl != nil {
		pl.Close()
	}
	return on
}

func (se *soundEngine) PlayAssemble(widgetMode bool) {
	se.mu.Lock()
	if !se.sfxOn || se.assembleSnd == nil {
		se.mu.Unlock()
		return
	}
	old := se.assemblePl
	snd := se.assembleSnd
	se.mu.Unlock()

	if old != nil {
		old.Close()
	}
	vol := 0.88
	if widgetMode {
		vol = 0.60
	}
	pl := snd.Play()
	pl.SetVolume(vol)

	se.mu.Lock()
	se.assemblePl = pl
	se.mu.Unlock()
}

// PlayScatter 播放张掌散开为银河星云时的空灵气浪与星尘风铃音效。
func (se *soundEngine) PlayScatter(widgetMode bool) {
	se.mu.Lock()
	if !se.sfxOn || se.scatterSnd == nil {
		se.mu.Unlock()
		return
	}
	snd := se.scatterSnd
	old := se.assemblePl
	se.assemblePl = nil
	se.mu.Unlock()
	if old != nil {
		old.Close()
	}

	vol := 0.80
	if widgetMode {
		vol = 0.55
	}
	pl := snd.Play()
	pl.SetVolume(vol)
}

// PlayThemeChime 播放切换梦境配色/波浪染色时的清脆玻璃风铃扫弦。
func (se *soundEngine) PlayThemeChime() {
	se.mu.Lock()
	if !se.sfxOn || se.themeChimeSnd == nil {
		se.mu.Unlock()
		return
	}
	snd := se.themeChimeSnd
	se.mu.Unlock()

	pl := snd.Play()
	pl.SetVolume(0.72)
}

// PlayWishChord 播放双手合十许愿星雨时的天籁璀璨和弦。
func (se *soundEngine) PlayWishChord() {
	se.mu.Lock()
	if !se.sfxOn || se.wishChordSnd == nil {
		se.mu.Unlock()
		return
	}
	snd := se.wishChordSnd
	se.mu.Unlock()

	pl := snd.Play()
	pl.SetVolume(0.84)
}

// PlaySleighBells 播放极光月夜驯鹿雪橇掠过夜空时的清脆远处银铃声。
func (se *soundEngine) PlaySleighBells() {
	se.mu.Lock()
	if !se.sfxOn || se.sleighBellsSnd == nil {
		se.mu.Unlock()
		return
	}
	snd := se.sleighBellsSnd
	se.mu.Unlock()

	pl := snd.Play()
	pl.SetVolume(0.62)
}

// PlayWandNote 隔空单指星尘竖琴：按高度 (0=底部低音 .. 1=顶部高音) 触发五声音阶水晶风铃。
func (se *soundEngine) PlayWandNote(heightNorm float64) {
	se.mu.Lock()
	if !se.sfxOn || len(se.wandNotes) == 0 {
		se.mu.Unlock()
		return
	}
	u := clampFloat(heightNorm, 0, 0.999)
	idx := int(u * float64(len(se.wandNotes)))
	if idx < 0 {
		idx = 0
	}
	if idx >= len(se.wandNotes) {
		idx = len(se.wandNotes) - 1
	}
	now := time.Now()
	minGap := 82 * time.Millisecond
	if idx == se.lastWandIdx {
		minGap = 210 * time.Millisecond
	}
	if now.Sub(se.lastWandAt) < minGap {
		se.mu.Unlock()
		return
	}
	se.lastWandAt = now
	se.lastWandIdx = idx
	snd := se.wandNotes[idx]
	se.mu.Unlock()

	pl := snd.Play()
	pl.SetVolume(0.56)
}

func (se *soundEngine) ToggleMusic() bool {
	se.mu.Lock()
	se.musicOn = !se.musicOn
	on := se.musicOn
	if on {
		ch := make(chan struct{})
		se.musicStopCh = ch
		se.mu.Unlock()
		go se.runMusicLoop(ch)
		return true
	}
	if se.musicStopCh != nil {
		close(se.musicStopCh)
		se.musicStopCh = nil
	}
	se.mu.Unlock()
	return false
}

func (se *soundEngine) StopAll() {
	se.mu.Lock()
	pl := se.assemblePl
	se.assemblePl = nil
	se.musicOn = false
	if se.musicStopCh != nil {
		close(se.musicStopCh)
		se.musicStopCh = nil
	}
	se.mu.Unlock()
	if pl != nil {
		pl.Close()
	}
}

func (se *soundEngine) runMusicLoop(stopCh <-chan struct{}) {
	var next time.Time
	for {
		se.mu.Lock()
		if se.musicStopCh != stopCh {
			se.mu.Unlock()
			return
		}
		track := melodyTracks[se.trackIdx%len(melodyTracks)]
		n := track.notes[se.musicNoteIdx%len(track.notes)]
		se.mu.Unlock()

		snd := se.getMelodyNoteSound(n.freq, n.bass)
		se.mu.Lock()
		// A switch during synthesis must not start a stale note or publish a false beat.
		if se.musicStopCh != stopCh {
			se.mu.Unlock()
			return
		}
		pl := snd.NewPlayer()
		pl.SetVolume(0.75)
		pl.Play()
		se.musicNoteIdx++
		se.noteSeq++
		se.lastNoteAt = time.Now()
		se.lastNotePitch = clampFloat((n.freq-260.0)/620.0, 0, 1)
		se.lastNoteBass = n.bass > 0
		// Schedule against the score, excluding synth time. Don't catch up after sleep.
		if next.IsZero() || se.lastNoteAt.Sub(next) > n.dur/2 {
			next = se.lastNoteAt
		}
		se.mu.Unlock()

		next = next.Add(n.dur)
		timer := time.NewTimer(time.Until(next))
		select {
		case <-stopCh:
			timer.Stop()
			return
		case <-timer.C:
		}
	}
}

func (se *soundEngine) getMelodyNoteSound(freq, bass float64) *audio.Sound {
	key := (uint64(math.Round(freq*100)) << 32) | uint64(math.Round(bass*100))
	se.mu.Lock()
	if s, ok := se.noteCache[key]; ok {
		se.mu.Unlock()
		return s
	}
	se.mu.Unlock()

	snd := synthMusicBoxNote(freq, bass)
	se.mu.Lock()
	se.noteCache[key] = snd
	se.mu.Unlock()
	return snd
}

// Early reflections have different path lengths in each ear. The dry signal
// stays centred at the climax and folds down to mono without phase inversion.
func stereoRoom(mono []float32, pan float64, orbit bool) []float32 {
	pcm := make([]float32, len(mono)*2)
	const fade = audioSampleRate / 40
	for i, v := range mono {
		if orbit {
			t := float64(i) / audioSampleRate
			u := gatherWaveAt(t)
			pan = 0.48 * math.Cos(2*math.Pi*stairTurns*u) * (1 - u*u) * min(1.0, t/gatherPrelude)
		}
		pcm[i*2] = v * float32(1-pan)
		pcm[i*2+1] = v * float32(1+pan)
	}
	for _, tap := range [...]struct {
		ms          int
		left, right float32
	}{
		{31, 0.12, 0.03}, {47, 0.03, 0.12}, {83, 0.08, 0.02},
		{113, 0.02, 0.07}, {173, 0.05, 0.01}, {227, 0.01, 0.04},
	} {
		delay := tap.ms * audioSampleRate / 1000
		for i := delay; i < len(mono); i++ {
			pcm[i*2] += mono[i-delay] * tap.left
			pcm[i*2+1] += mono[i-delay] * tap.right
		}
	}
	for i, v := range pcm {
		release := min(1.0, float64(len(mono)-1-i/2)/fade)
		pcm[i] = float32(math.Tanh(float64(v)*0.86) * release)
	}
	return pcm
}

func synthAssembleSound() *audio.Sound {
	return audio.NewSound(audioSampleRate, 2, assemblePCM())
}

// Rising filtered wind, accelerating harp, a shatter and its inrush, then a bell chord on the star flash.
func assemblePCM() []float32 {
	totalSamples := int(audioSampleRate * assembleSoundDur)
	buf := make([]float32, totalSamples)
	dt := 1.0 / audioSampleRate

	// 1) 粉红噪声经二阶共振带通滤波器扫频（260Hz -> 2700Hz），模拟星尘盘旋上升气流
	var b0, b1, b2 float64
	var bpLow, bpBand, air float64
	swirlEnd := int((shatterAt + 0.05) * audioSampleRate)
	for i := 0; i < swirlEnd && i < totalSamples; i++ {
		t := float64(i) * dt
		white := rand.Float64()*2.0 - 1.0
		b0 = 0.997*b0 + white*0.029
		b1 = 0.985*b1 + white*0.032
		b2 = 0.950*b2 + white*0.048
		pink := (b0 + b1 + b2 + white*0.055) * 0.55

		// 频率指数上升
		u := gatherWaveAt(t)
		fc := 260.0 * math.Pow(2700.0/260.0, u)
		f := 2.0 * math.Sin(math.Pi*fc*dt)
		q := 0.24 // 1/Q ≈ 0.24 (Q ≈ 4.1)
		bpHigh := pink - bpLow - q*bpBand
		bpBand += f * bpHigh
		bpLow += f * bpBand

		// 柔和起承转合包络
		var env float64
		switch {
		case t < gatherPrelude:
			env = (t / gatherPrelude) * 0.09
		case t < waveEndAt:
			env = 0.09 + u*0.12
		default:
			env = 0.21 + 0.05*(t-waveEndAt)/(shatterAt-waveEndAt)
		}
		buf[i] += float32(bpBand * env)

		air += (white - air) * 0.35
		if lead := shatterAt - t; lead > 0 && lead < 1.1 {
			buf[i] += float32((white - air) * 0.085 * math.Exp(-lead*4.2))
		}
	}

	droneEnd := min(totalSamples, int(shatterAt*audioSampleRate))
	for i := 0; i < droneEnd; i++ {
		t := float64(i) * dt
		env := min(1.0, t/0.7) * min(1.0, (shatterAt-t)/0.05) * (0.035 + 0.075*gatherWaveAt(t) + 0.05*shatterCharge(t))
		phase := 2 * math.Pi * 65.406 * t
		buf[i] += float32(env * (math.Sin(phase) + 0.7*math.Sin(phase*1.5+0.4*math.Sin(t*2.1)) + 0.45*math.Sin(phase*2)))
	}

	// 2) 随螺旋加速攀升的梦境竖琴 / 钢片琴星光琶音
	arpNotes := []float64{
		261.63, 329.63, 392.00, 493.88,
		523.25, 587.33, 659.25, 739.99,
		783.99, 987.77, 1046.50, 1174.66,
		1318.51, 1479.98, 1567.98, 1975.53,
		2093.00,
	}
	for idx, freq := range arpNotes {
		u := float64(idx) / float64(len(arpNotes)-1)
		tStart := gatherTimeAt(0.02 + u*0.95)
		startSample := int(tStart * audioSampleRate)
		noteDur := 0.92
		peak := 0.085 + u*0.04
		nLen := int(noteDur * audioSampleRate)
		for k := 0; k < nLen; k++ {
			pos := startSample + k
			if pos >= totalSamples {
				break
			}
			lt := float64(k) * dt
			attack := min(1.0, lt/0.016)
			decay1 := math.Exp(-lt * 4.4)
			decay2 := math.Exp(-lt * 9.5)
			w1 := math.Sin(2.0 * math.Pi * freq * lt)
			// 轻盈三角泛音增加星光清脆质感
			ph2 := math.Mod(freq*2.0*lt, 1.0)
			tri := 4.0*math.Abs(ph2-0.5) - 1.0
			sample := (w1*decay1 + tri*0.28*decay2) * attack * peak
			buf[pos] += float32(sample)
		}
	}

	for i := int((shatterAt - 0.01) * audioSampleRate); i < totalSamples; i++ {
		held := float64(i)*dt - (shatterAt - 0.01)
		buf[i] *= float32(0.10 + 0.90*math.Exp(-held*60))
	}

	// 炸开：低频闷响 + 高频碎裂声，悬停时零星碎响，吸回时一道越来越急的气流
	var shard, rush, rushBand, rushLow float64
	for i := int(shatterAt * audioSampleRate); i < int(starIgnition*audioSampleRate) && i < totalSamples; i++ {
		t := float64(i)*dt - shatterAt
		white := rand.Float64()*2.0 - 1.0
		shard += (white - shard) * 0.3
		thud := math.Sin(2*math.Pi*(38*t+1.4*(1-math.Exp(-12*t)))) * min(1.0, t/0.006) * math.Exp(-6.5*t)
		buf[i] += float32(0.30*thud + 0.17*(white-shard)*math.Exp(-13*t))

		if v := (float64(i)*dt - implodeAt) / (starIgnition - implodeAt); v > 0 {
			f := 2.0 * math.Sin(math.Pi*(320+2400*v*v)*dt)
			high := white - rushLow - 0.3*rushBand
			rushBand += f * high
			rushLow += f * rushBand
			rush = rushBand * 0.11 * math.Pow(v, 2.2)
			sweep := math.Sin(2*math.Pi*(170*v+250*v*v*v)*(starIgnition-implodeAt)) * 0.05 * v * v
			buf[i] += float32((rush + sweep) * min(1.0, (1-v)/0.03))
		}
	}
	for n := 0; n < 22; n++ {
		late := math.Pow(rand.Float64(), 2.2) * (implodeAt - shatterAt)
		startSample := int((shatterAt + late) * audioSampleRate)
		freq, amp := randRange(2300, 7200), randRange(0.012, 0.045)*(1-0.7*late/(implodeAt-shatterAt))
		for k := 0; k < int(0.22*audioSampleRate) && startSample+k < totalSamples; k++ {
			lt := float64(k) * dt
			buf[startSample+k] += float32(amp * math.Sin(2*math.Pi*freq*lt) * math.Exp(-lt*19) * min(1.0, lt/0.002))
		}
	}

	// 3) 树顶伯利恒之星点亮瞬间的璀璨风铃和弦收尾
	chord := []float64{523.25, 783.99, 987.77, 1318.51, 1567.98, 2093.0}
	for idx, freq := range chord {
		tStart := starIgnition + float64(idx)*0.028
		startSample := int(tStart * audioSampleRate)
		amp := 0.125 / (1.0 + float64(idx)*0.18)
		nLen := int(2.20 * audioSampleRate)
		for k := 0; k < nLen; k++ {
			pos := startSample + k
			if pos >= totalSamples {
				break
			}
			lt := float64(k) * dt
			attack := min(1.0, lt/0.028)
			env := attack * math.Exp(-lt*1.75) * amp
			w := math.Sin(2.0 * math.Pi * freq * lt)
			if idx%2 == 1 {
				w = 0.72*w + 0.28*math.Sin(4.0*math.Pi*freq*lt)*math.Exp(-lt*3.5)
			}
			buf[pos] += float32(w * env)
		}
	}

	cascade := []float64{1567.98, 1318.51, 1174.66, 987.77, 783.99, 659.25, 587.33, 523.25}
	for idx, freq := range cascade {
		startSample := int((starIgnition + 0.07 + float64(idx)*igniteSweepDur/float64(len(cascade))) * audioSampleRate)
		for k := 0; k < int(0.9*audioSampleRate) && startSample+k < totalSamples; k++ {
			lt := float64(k) * dt
			env := min(1.0, lt/0.01) * math.Exp(-lt*5.2) * 0.052
			w := math.Sin(2*math.Pi*freq*lt) + 0.3*math.Sin(4*math.Pi*freq*lt)*math.Exp(-lt*9)
			buf[startSample+k] += float32(w * env)
		}
	}
	for n := 0; n < 26; n++ {
		startSample := int((starIgnition + math.Pow(rand.Float64(), 1.6)*1.5) * audioSampleRate)
		freq, amp := randRange(2600, 6200), randRange(0.008, 0.02)
		for k := 0; k < int(0.18*audioSampleRate) && startSample+k < totalSamples; k++ {
			lt := float64(k) * dt
			buf[startSample+k] += float32(amp * math.Sin(2*math.Pi*freq*lt) * math.Exp(-lt*26) * min(1.0, lt/0.003))
		}
	}

	// The short pitch drop resolves to C2 under a sustained C3/G3.
	for i := int(math.Round(starIgnition * audioSampleRate)); i < len(buf); i++ {
		t := max(0.0, float64(i)*dt-starIgnition)
		phase := 2 * math.Pi * 65.406 * t
		strike := math.Sin(phase+8*(1-math.Exp(-22*t))) * min(1.0, t/0.012) * math.Exp(-4.3*t)
		thump := math.Sin(phase*2+5*(1-math.Exp(-30*t))) * min(1.0, t/0.008) * math.Exp(-9*t)
		pad := (math.Sin(phase*2) + 0.53*math.Sin(phase*3)) * min(1.0, t/0.22) * math.Exp(-1.55*t)
		buf[i] += float32(0.34*strike + 0.16*thump + 0.15*pad)
	}
	return stereoRoom(buf, 0, true)
}

func synthMusicBoxNote(freq, bassFreq float64) *audio.Sound {
	return audio.NewSound(audioSampleRate, 2, musicBoxPCM(freq, bassFreq))
}

// A wooden body under the tuned tine, with short inharmonic attack partials.
func musicBoxPCM(freq, bassFreq float64) []float32 {
	buf := make([]float32, int(audioSampleRate*2.85))
	for i := range buf {
		t := float64(i) / audioSampleRate
		phase := 2 * math.Pi * freq * t
		body := 0.059 * math.Sin(phase) * math.Exp(-2.9*t)
		tine := (0.098*math.Sin(phase*2) + 0.024*math.Sin(phase*2.003)) * math.Exp(-2.2*t)
		attack := 0.029*math.Sin(phase*4.012)*math.Exp(-9*t) + 0.012*math.Sin(phase*5.41)*math.Exp(-21*t)
		sample := (body + tine + attack) * min(1.0, t/0.007)
		if bassFreq > 0 {
			bass := 2 * math.Pi * bassFreq * t
			sample += (0.090*math.Sin(bass) + 0.032*math.Sin(2*bass)) * min(1.0, t/0.09) * math.Exp(-1.65*t)
		}
		buf[i] = float32(sample)
	}
	return stereoRoom(buf, clampFloat(math.Log2(freq/440)*0.24, -0.22, 0.22), false)
}

// synthScatterSound 合成张开手掌星云爆散音效：轻盈下行带通星尘气浪 + 梦境五声散射风铃。
func synthScatterSound() *audio.Sound {
	const totalDur = 2.25
	n := int(audioSampleRate * totalDur)
	buf := make([]float32, n)
	dt := 1.0 / audioSampleRate

	// 1) 柔和气浪（从高频 2200Hz 丝滑落向 320Hz，像星尘在宇宙中铺开）
	var b0, b1, b2 float64
	var bpLow, bpBand float64
	whooshEnd := int(1.45 * audioSampleRate)
	for i := 0; i < whooshEnd && i < n; i++ {
		t := float64(i) * dt
		white := rand.Float64()*2.0 - 1.0
		b0 = 0.996*b0 + white*0.032
		b1 = 0.982*b1 + white*0.036
		b2 = 0.945*b2 + white*0.052
		pink := (b0 + b1 + b2 + white*0.05) * 0.55

		u := clampFloat(t/1.35, 0, 1)
		fc := 2150.0 * math.Pow(320.0/2150.0, math.Pow(u, 0.72))
		f := 2.0 * math.Sin(math.Pi*fc*dt)
		q := 0.28
		bpHigh := pink - bpLow - q*bpBand
		bpBand += f * bpHigh
		bpLow += f * bpBand

		att := min(1.0, t/0.06)
		env := att * math.Exp(-t*2.4) * 0.22
		buf[i] += float32(bpBand * env)
	}

	// 2) 空灵散射星铃琶音（高位向低位优雅撒落）
	shimmer := []float64{1567.98, 1318.51, 1046.50, 880.00, 783.99, 659.25}
	for idx, freq := range shimmer {
		start := int((0.03 + float64(idx)*0.055) * audioSampleRate)
		amp := 0.088 / (1.0 + float64(idx)*0.12)
		dur := int(1.35 * audioSampleRate)
		for k := 0; k < dur && start+k < n; k++ {
			lt := float64(k) * dt
			att := min(1.0, lt/0.012)
			env := att * math.Exp(-lt*3.1) * amp
			w := math.Sin(2.0*math.Pi*freq*lt) + 0.26*math.Sin(4.0*math.Pi*freq*lt)*math.Exp(-lt*5.5)
			buf[start+k] += float32(w * env)
		}
	}

	// 3) 温润星云低音扩散共鸣 (G3 + C4)
	for i := 0; i < n; i++ {
		t := float64(i) * dt
		att := min(1.0, t/0.09)
		env := att * math.Exp(-t*1.85) * 0.08
		buf[i] += float32((math.Sin(2.0*math.Pi*196.0*t)*0.55 + math.Sin(2.0*math.Pi*261.63*t)*0.45) * env)
	}

	return audio.NewSound(audioSampleRate, 2, stereoRoom(buf, 0, false))
}

// synthThemeChimeSound 合成切换主题/彩色光浪扫过时的清脆星光和弦。
func synthThemeChimeSound() *audio.Sound {
	const totalDur = 1.45
	n := int(audioSampleRate * totalDur)
	buf := make([]float32, n)
	dt := 1.0 / audioSampleRate

	notes := []float64{587.33, 880.00, 1174.66, 1567.98}
	for idx, freq := range notes {
		start := int(float64(idx) * 0.042 * audioSampleRate)
		amp := 0.095 / (1.0 + float64(idx)*0.15)
		dur := int(1.10 * audioSampleRate)
		for k := 0; k < dur && start+k < n; k++ {
			lt := float64(k) * dt
			att := min(1.0, lt/0.010)
			env := att * math.Exp(-lt*4.0) * amp
			w := math.Sin(2.0*math.Pi*freq*lt) + 0.30*math.Sin(6.0*math.Pi*freq*lt)*math.Exp(-lt*7.5)
			buf[start+k] += float32(w * env)
		}
	}
	for i, v := range buf {
		buf[i] = float32(math.Tanh(float64(v)))
	}
	return audio.NewSound(audioSampleRate, 1, buf)
}

// synthWishChordSound 合成双手合十许愿星雨时的灿烂 Lydian 风铃大三和弦。
func synthWishChordSound() *audio.Sound {
	const totalDur = 2.65
	n := int(audioSampleRate * totalDur)
	buf := make([]float32, n)
	dt := 1.0 / audioSampleRate

	notes := []float64{523.25, 659.25, 783.99, 987.77, 1174.66, 1479.98, 2093.00}
	for idx, freq := range notes {
		start := int(float64(idx) * 0.036 * audioSampleRate)
		amp := 0.086 / (1.0 + float64(idx)*0.13)
		dur := int(2.15 * audioSampleRate)
		for k := 0; k < dur && start+k < n; k++ {
			lt := float64(k) * dt
			att := min(1.0, lt/0.016)
			env := att * math.Exp(-lt*1.85) * amp
			shimmer := 0.22 * math.Sin(2.0*math.Pi*freq*2.0*lt) * math.Exp(-lt*4.2)
			buf[start+k] += float32((math.Sin(2.0*math.Pi*freq*lt) + shimmer) * env)
		}
	}
	for i, v := range buf {
		buf[i] = float32(math.Tanh(float64(v)))
	}
	return audio.NewSound(audioSampleRate, 1, buf)
}

// synthWandChimeNote 合成单个隔空星尘竖琴水晶风铃音符。
func synthWandChimeNote(freq float64) *audio.Sound {
	const dur = 0.95
	n := int(audioSampleRate * dur)
	buf := make([]float32, n)
	dt := 1.0 / audioSampleRate

	for i := 0; i < n; i++ {
		t := float64(i) * dt
		att := min(1.0, t/0.008)
		env1 := att * math.Exp(-t*5.4) * 0.14
		env2 := att * math.Exp(-t*11.0) * 0.045
		s := math.Sin(2.0*math.Pi*freq*t)*env1 + math.Sin(2.0*math.Pi*freq*2.756*t)*env2
		buf[i] = float32(s)
	}
	return audio.NewSound(audioSampleRate, 1, buf)
}

// synthSleighBellsSound 合成极光月夜驯鹿雪橇掠过时的空灵清脆银铃（由远及近再远去的立体感包络）。
func synthSleighBellsSound() *audio.Sound {
	const totalDur = 3.2
	n := int(audioSampleRate * totalDur)
	buf := make([]float32, n)
	dt := 1.0 / audioSampleRate

	// 规律轻快的 8 组雪橇铜铃抖动 + 清澈高音星光泛音
	bellModes := []float64{2637.0, 3136.0, 3520.0, 4186.0, 5274.0}
	shakes := []float64{0.15, 0.42, 0.68, 0.96, 1.24, 1.54, 1.88, 2.24}
	for sIdx, t0 := range shakes {
		// 钟形距离包络：中间段最清晰，首尾渐弱
		distEnv := math.Sin(clampFloat((t0+0.15)/2.7, 0.08, 0.96) * math.Pi)
		baseStart := int(t0 * audioSampleRate)
		for b := 0; b < 4; b++ {
			jitter := float64(b) * 0.022
			start := baseStart + int(jitter*audioSampleRate)
			dur := int(0.36 * audioSampleRate)
			f1 := bellModes[(sIdx+b)%len(bellModes)]
			f2 := f1 * 1.498
			amp := (0.042 - float64(b)*0.005) * distEnv
			for k := 0; k < dur && start+k < n; k++ {
				lt := float64(k) * dt
				att := min(1.0, lt/0.004)
				env := att * math.Exp(-lt*14.5) * amp
				sample := (math.Sin(2.0*math.Pi*f1*lt)*0.65 + math.Sin(2.0*math.Pi*f2*lt)*0.35) * env
				buf[start+k] += float32(sample)
			}
		}
	}

	// 叠加柔和的月夜高音星铃滑音 (E6 -> G6 -> C7)
	gleam := []float64{1318.51, 1567.98, 2093.0}
	for i, freq := range gleam {
		start := int((0.55 + float64(i)*0.22) * audioSampleRate)
		dur := int(1.65 * audioSampleRate)
		for k := 0; k < dur && start+k < n; k++ {
			lt := float64(k) * dt
			att := min(1.0, lt/0.02)
			env := att * math.Exp(-lt*2.3) * 0.042
			buf[start+k] += float32(math.Sin(2.0*math.Pi*freq*lt) * env)
		}
	}

	for i, v := range buf {
		buf[i] = float32(math.Tanh(float64(v)))
	}
	return audio.NewSound(audioSampleRate, 1, buf)
}
