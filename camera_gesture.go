package main

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
)

// handFrame 是摄像头手势识别侧车进程输出的每一帧手部状态。
type handFrame struct {
	OK       bool         `json:"ok"`
	Hand     bool         `json:"hand"`
	Hands    int          `json:"hands"`    // 识别到的手掌数量 (0 / 1 / 2)
	Gesture  string       `json:"gesture"`  // open, fist, point, pinch, peace, prayer, spread2, neutral
	Openness float64      `json:"openness"` // 连续五指张开度 (0=紧握拳 .. 1=舒展张掌)
	X        float64      `json:"x"`        // 主手掌中心归一化 X (0..1, 已镜像)
	Y        float64      `json:"y"`        // 主手掌中心归一化 Y (0..1)
	VX       float64      `json:"vx"`       // 主手掌归一化水平速度 (用于吹雪风场)
	VY       float64      `json:"vy"`       // 主手掌归一化垂直速度
	IndexX   float64      `json:"ix"`       // 食指尖归一化 X (0..1)
	IndexY   float64      `json:"iy"`       // 食指尖归一化 Y (0..1)
	Pinch    float64      `json:"pinch"`    // 拇指与食指归一化距离（相对掌长）
	Span2    float64      `json:"span2"`    // 双手掌心归一化间距
	LM       [][2]float64 `json:"lm"`       // 主手 21 个关键点归一化坐标
	LM2      [][2]float64 `json:"lm2"`      // 副手 21 个关键点归一化坐标
	Status   string       `json:"status"`
	Error    string       `json:"error"`
	At       time.Time    `json:"-"`
}

// cameraGestureController 管理摄像头 MediaPipe 手势识别侧车进程生命周期。
type cameraGestureController struct {
	mu         sync.Mutex
	enabled    bool
	ready      bool
	statusText string
	lastFrame  handFrame
	cmd        *exec.Cmd
	cancel     context.CancelFunc
	runSeq     uint64

	onStateChange func()
	onToast       func(text string, cyan bool)
}

func newCameraGestureController() *cameraGestureController {
	return &cameraGestureController{}
}

func (g *cameraGestureController) SetCallbacks(onStateChange func(), onToast func(string, bool)) {
	g.mu.Lock()
	g.onStateChange = onStateChange
	g.onToast = onToast
	g.mu.Unlock()
}

func (g *cameraGestureController) Enabled() bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.enabled
}

func (g *cameraGestureController) Snapshot() (enabled bool, ready bool, status string, frame handFrame) {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.enabled, g.ready, g.statusText, g.lastFrame
}

func (g *cameraGestureController) Toggle() bool {
	if g.Enabled() {
		g.Stop()
		return false
	}
	return g.Start()
}

func (g *cameraGestureController) notifyState() {
	g.mu.Lock()
	cb := g.onStateChange
	g.mu.Unlock()
	if cb != nil {
		cb()
	}
}

func (g *cameraGestureController) notifyToast(text string, cyan bool) {
	g.mu.Lock()
	cb := g.onToast
	g.mu.Unlock()
	if cb != nil {
		cb(text, cyan)
	}
}

// resolveHandTrackerCmd 查找项目内的 hand_tracker.py 与 .venv-gesture Python 解释器。
func resolveHandTrackerCmd() (bin string, args []string, workDir string, err error) {
	var roots []string
	if wd, e := os.Getwd(); e == nil && wd != "" {
		roots = append(roots, wd)
	}
	if exe, e := os.Executable(); e == nil && exe != "" {
		dir := filepath.Dir(exe)
		for i := 0; i < 4; i++ {
			roots = append(roots, dir)
			parent := filepath.Dir(dir)
			if parent == dir {
				break
			}
			dir = parent
		}
	}

	seen := make(map[string]bool, len(roots))
	var scriptPath string
	var repoRoot string
	for _, r := range roots {
		clean := filepath.Clean(r)
		if seen[clean] {
			continue
		}
		seen[clean] = true
		cand := filepath.Join(clean, "scripts", "hand_tracker.py")
		if info, e := os.Stat(cand); e == nil && !info.IsDir() {
			scriptPath = cand
			repoRoot = clean
			break
		}
	}
	if scriptPath == "" {
		return "", nil, "", fmt.Errorf("未找到 scripts/hand_tracker.py")
	}

	venvPy := filepath.Join(repoRoot, ".venv-gesture", "bin", "python")
	if runtime.GOOS == "windows" {
		venvPy = filepath.Join(repoRoot, ".venv-gesture", "Scripts", "python.exe")
	}
	if info, e := os.Stat(venvPy); e == nil && !info.IsDir() {
		return venvPy, []string{"-u", scriptPath}, repoRoot, nil
	}

	if uvPath, e := exec.LookPath("uv"); e == nil {
		return uvPath, []string{"run", "--with", "mediapipe", "--with", "opencv-python-headless", "python", "-u", scriptPath}, repoRoot, nil
	}
	return "", nil, "", fmt.Errorf("未找到 .venv-gesture 或 uv 环境")
}

func (g *cameraGestureController) Start() bool {
	bin, args, workDir, err := resolveHandTrackerCmd()
	if err != nil {
		g.mu.Lock()
		g.enabled = false
		g.ready = false
		g.statusText = err.Error()
		g.mu.Unlock()
		g.notifyState()
		g.notifyToast("摄像头手势启动失败："+err.Error(), false)
		return false
	}

	g.Stop()

	ctx, cancel := context.WithCancel(context.Background())
	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.Dir = workDir
	cmd.Env = append(os.Environ(), "PYTHONUNBUFFERED=1", "GLOG_minloglevel=2", "TF_CPP_MIN_LOG_LEVEL=2")
	configureTrackerCmd(cmd)

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		cancel()
		g.notifyToast("摄像头手势初始化管道失败", false)
		return false
	}
	stderr, _ := cmd.StderrPipe()

	if err := cmd.Start(); err != nil {
		cancel()
		g.notifyToast("无法启动摄像头手势进程", false)
		log.Printf("启动手势跟踪进程失败: %v", err)
		return false
	}

	g.mu.Lock()
	g.runSeq++
	seq := g.runSeq
	g.enabled = true
	g.ready = false
	g.statusText = "正在启动摄像头..."
	g.lastFrame = handFrame{}
	g.cmd = cmd
	g.cancel = cancel
	g.mu.Unlock()

	g.notifyState()
	g.notifyToast("正在启动摄像头隔空手势...", true)

	// 异步消费 stderr 防止缓冲区阻塞
	if stderr != nil {
		go func() {
			sc := bufio.NewScanner(stderr)
			for sc.Scan() {
				line := strings.TrimSpace(sc.Text())
				if line != "" && (strings.Contains(line, "Error") || strings.Contains(line, "Traceback")) {
					log.Printf("[hand_tracker] %s", line)
				}
			}
		}()
	}

	go func() {
		sc := bufio.NewScanner(stdout)
		sc.Buffer(make([]byte, 0, 16*1024), 128*1024)
		for sc.Scan() {
			line := strings.TrimSpace(sc.Text())
			if line == "" || line[0] != '{' {
				continue
			}
			var fr handFrame
			if err := json.Unmarshal([]byte(line), &fr); err != nil {
				continue
			}
			fr.At = time.Now()

			var toastMsg string
			var toastCyan bool
			needNotify := false

			g.mu.Lock()
			if g.runSeq != seq || !g.enabled {
				g.mu.Unlock()
				break
			}
			if fr.Error != "" {
				g.ready = false
				g.statusText = fr.Error
				toastMsg = "摄像头手势异常：" + fr.Error
				toastCyan = false
				needNotify = true
			} else if fr.Status == "ready" {
				g.ready = true
				g.statusText = "请将手放入镜头画面"
				toastMsg = "✋ 隔空手势已就绪 · 张掌星云 / 握拳成树 / 单指竖琴 / 捏合缩放"
				toastCyan = true
				needNotify = true
			} else if fr.Status != "" {
				g.statusText = fr.Status
				needNotify = true
			} else if fr.OK {
				wasReady := g.ready
				g.ready = true
				g.lastFrame = fr
				if fr.Hand {
					g.statusText = gestureLabelCN(fr.Gesture)
				} else {
					g.statusText = "请将手放入镜头画面"
				}
				if !wasReady {
					needNotify = true
				}
			}
			g.mu.Unlock()

			if needNotify {
				g.notifyState()
			}
			if toastMsg != "" {
				g.notifyToast(toastMsg, toastCyan)
			}
		}

		_ = cmd.Wait()

		g.mu.Lock()
		stillSame := g.runSeq == seq
		wasEnabled := g.enabled
		if stillSame {
			g.enabled = false
			g.ready = false
			g.cmd = nil
			g.cancel = nil
			if g.statusText == "正在启动摄像头..." {
				g.statusText = "摄像头进程已退出"
			}
		}
		g.mu.Unlock()

		if stillSame && wasEnabled {
			g.notifyState()
		}
	}()

	return true
}

func (g *cameraGestureController) Stop() {
	g.mu.Lock()
	wasEnabled := g.enabled
	g.runSeq++
	g.enabled = false
	g.ready = false
	g.statusText = ""
	g.lastFrame = handFrame{}
	cancel := g.cancel
	cmd := g.cmd
	g.cancel = nil
	g.cmd = nil
	g.mu.Unlock()

	if cancel != nil {
		cancel()
	}
	if cmd != nil && cmd.Process != nil {
		_ = cmd.Process.Kill()
	}
	if wasEnabled {
		g.notifyState()
	}
}

func gestureLabelCN(gesture string) string {
	switch gesture {
	case "open":
		return "张开五指 · 银河星云"
	case "fist":
		return "握拳 · 螺旋复原"
	case "point":
		return "单指 · 星尘竖琴"
	case "pinch":
		return "双指捏合 · 缩放树体"
	case "peace":
		return "比耶 · 光浪换色"
	case "prayer":
		return "双手合十 · 许愿星雨"
	case "spread2":
		return "双手展开 · 星云缩放"
	case "neutral":
		return "手掌移动 · 旋转与风场"
	default:
		return "检测手势中..."
	}
}
