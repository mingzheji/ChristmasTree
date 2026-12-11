export type ThemeKey = "champagne" | "midnight" | "aurora" | "sakura" | "emerald";

export interface TreeSceneOptions {
  canvas: HTMLCanvasElement;
  isWidget: boolean;
  initialZoom?: number;
  onToast?: (text: string) => void;
  onZoomChange?: (zoom: number) => void;
  onFpsUpdate?: (label: string) => void;
  onThemeChange?: (theme: ThemeKey) => void;
  onPauseChange?: (paused: boolean) => void;
  onMusicChange?: (on: boolean) => void;
  onSfxChange?: (on: boolean) => void;
  onScatterChange?: (scattered: boolean) => void;
}

export interface TreeSceneController {
  setTheme(theme: ThemeKey, notify?: boolean): void;
  cycleTheme(notify?: boolean): void;
  replay(fromCurrent?: boolean): void;
  setScattered(scattered: boolean): void;
  setRotSpeed(speed: number): void;
  setSnowCount(count: number): void;
  togglePause(): boolean;
  toggleMusic(): boolean;
  toggleSfx(): boolean;
  resetView(silent?: boolean): void;
  setClickThrough(enabled: boolean): void;
  setZoom(zoom: number, immediate?: boolean): void;
  destroy(): void;
}

type SpriteType = "glow" | "flare" | "bokeh" | "snowflake" | "softdisc" | "ring";

interface ThemeConfig {
  label: string;
  bgTop: string;
  bgMid: string;
  bgBot: string;
  aurora1: string;
  aurora1A: number;
  aurora2: string;
  aurora2A: number;
  aurora3: string;
  aurora3A: number;
  moon: string;
  leaves: string[];
  ribbon: string[];
  ornaments: string[];
  snowCluster: string[];
  gifts: string[];
  giftRibbon: string;
  halo: string[];
  star: string[];
  firefly: string;
  ring: string;
  mist: string;
  bokeh: string[];
  widgetShade: string;
  widgetShadeA: number;
}

interface TreeParticle {
  kind: "leaf" | "ribbon" | "ornament" | "snowcluster" | "gift" | "giftRibbon" | "star";
  nonCore?: boolean;
  strand?: number;
  ribbonT?: number;
  giftColorIdx?: number;
  tx: number;
  ty: number;
  tz: number;
  sx: number;
  sy: number;
  sz: number;
  x: number;
  y: number;
  z: number;
  hNorm: number;
  size: number;
  color: string;
  phase: number;
  twinkle: number;
  flare: boolean;
  reflect: boolean;
  ease: number;
  targetS: number;
  stairOffA: number;
  stairOffR: number;
  stairOffY: number;
  climbSpan: number;
  settleDur: number;
  flightSpeed: number;
  visAlpha: number;
  gStartX: number;
  gStartY: number;
  gStartZ: number;
  _sx: number;
  _sy: number;
  _scale: number;
  _depth: number;
  _camZ: number;
  _rsx: number;
  _rsy: number;
  _rscale: number;
}

const THEMES: Record<ThemeKey, ThemeConfig> = {
  champagne: {
    label: "流金梦境",
    bgTop: "#040716",
    bgMid: "#0d1633",
    bgBot: "#040712",
    aurora1: "#5eead4",
    aurora1A: 0.09,
    aurora2: "#fbd38d",
    aurora2A: 0.08,
    aurora3: "#a78bfa",
    aurora3A: 0.06,
    moon: "#fff8e7",
    leaves: ["#fef3c7", "#f6d38b", "#e6fffa", "#6ee7b7", "#99f6e4", "#fffbeb"],
    ribbon: ["#ffffff", "#fff9e6", "#fde08d", "#f6c162"],
    ornaments: ["#ffffff", "#fda4af", "#fde047", "#bae6fd", "#f9a8d4"],
    snowCluster: ["#ffffff", "#fef9e7", "#e0f2fe", "#fde68a"],
    gifts: ["#f59e0b", "#fb7185", "#38bdf8", "#fde68a"],
    giftRibbon: "#fffbeb",
    halo: ["#fffbeb", "#fde68a", "#bae6fd"],
    star: ["#ffffff", "#fffbe6", "#fde08d"],
    firefly: "#fde68a",
    ring: "#f6d38b",
    mist: "#fde68a",
    bokeh: ["#fde68a", "#93c5fd", "#fbcfe8", "#5eead4"],
    widgetShade: "#060a1a",
    widgetShadeA: 0.44,
  },
  midnight: {
    label: "午夜蓝星",
    bgTop: "#020512",
    bgMid: "#071535",
    bgBot: "#02040d",
    aurora1: "#38bdf8",
    aurora1A: 0.14,
    aurora2: "#6366f1",
    aurora2A: 0.11,
    aurora3: "#fde094",
    aurora3A: 0.07,
    moon: "#f0f7ff",
    leaves: ["#ffffff", "#e0f2fe", "#93c5fd", "#60a5fa", "#38bdf8", "#dbeafe"],
    ribbon: ["#ffffff", "#e0f2fe", "#bae6fd", "#fef3c7"],
    ornaments: ["#ffffff", "#fde68a", "#7dd3fc", "#c4b5fd", "#f0f9ff"],
    snowCluster: ["#ffffff", "#e0f2fe", "#bae6fd", "#fef3c7"],
    gifts: ["#60a5fa", "#a78bfa", "#fde68a", "#38bdf8"],
    giftRibbon: "#ffffff",
    halo: ["#e0f2fe", "#93c5fd", "#fef3c7"],
    star: ["#ffffff", "#e0f2fe", "#fde68a"],
    firefly: "#bae6fd",
    ring: "#60a5fa",
    mist: "#38bdf8",
    bokeh: ["#60a5fa", "#93c5fd", "#fde68a", "#a5b4fc"],
    widgetShade: "#03091c",
    widgetShadeA: 0.48,
  },
  aurora: {
    label: "极光幻境",
    bgTop: "#020614",
    bgMid: "#0a1738",
    bgBot: "#030610",
    aurora1: "#2dd4bf",
    aurora1A: 0.13,
    aurora2: "#c084fc",
    aurora2A: 0.1,
    aurora3: "#38bdf8",
    aurora3A: 0.08,
    moon: "#eef8ff",
    leaves: ["#f0f9ff", "#7dd3fc", "#67e8f9", "#a5b4fc", "#d8b4fe", "#ffffff"],
    ribbon: ["#ffffff", "#e0f2fe", "#a5f3fc", "#e9d5ff"],
    ornaments: ["#ffffff", "#d8b4fe", "#67e8f9", "#fbcfe8", "#fef08a"],
    snowCluster: ["#ffffff", "#cffafe", "#e9d5ff", "#e0f2fe"],
    gifts: ["#2dd4bf", "#c084fc", "#67e8f9", "#fbcfe8"],
    giftRibbon: "#f0f9ff",
    halo: ["#e0f2fe", "#a5f3fc", "#ddd6fe"],
    star: ["#ffffff", "#e0f2fe", "#a5f3fc"],
    firefly: "#a5f3fc",
    ring: "#7dd3fc",
    mist: "#7dd3fc",
    bokeh: ["#67e8f9", "#d8b4fe", "#e0f2fe", "#818cf8"],
    widgetShade: "#040a1d",
    widgetShadeA: 0.44,
  },
  sakura: {
    label: "玫瑰星海",
    bgTop: "#0e051a",
    bgMid: "#221036",
    bgBot: "#080310",
    aurora1: "#f472b6",
    aurora1A: 0.11,
    aurora2: "#fde094",
    aurora2A: 0.08,
    aurora3: "#c084fc",
    aurora3A: 0.08,
    moon: "#fff2f6",
    leaves: ["#fff1f2", "#fecdd3", "#fda4af", "#f9a8d4", "#e9d5ff", "#fef3c7"],
    ribbon: ["#ffffff", "#fffbeb", "#fde68a", "#fbcfe8"],
    ornaments: ["#ffffff", "#fde68a", "#f472b6", "#c4b5fd", "#fed7aa"],
    snowCluster: ["#ffffff", "#fff1f2", "#fbcfe8", "#fef3c7"],
    gifts: ["#f472b6", "#fde68a", "#c084fc", "#fda4af"],
    giftRibbon: "#fffbeb",
    halo: ["#fff1f2", "#fbcfe8", "#fde68a"],
    star: ["#ffffff", "#fffbeb", "#fbcfe8"],
    firefly: "#fbcfe8",
    ring: "#fda4af",
    mist: "#fbcfe8",
    bokeh: ["#fbcfe8", "#fde68a", "#e9d5ff", "#fda4af"],
    widgetShade: "#120620",
    widgetShadeA: 0.44,
  },
  emerald: {
    label: "月光森境",
    bgTop: "#020c12",
    bgMid: "#08242b",
    bgBot: "#02080b",
    aurora1: "#34d399",
    aurora1A: 0.12,
    aurora2: "#fbbf24",
    aurora2A: 0.08,
    aurora3: "#38bdf8",
    aurora3A: 0.07,
    moon: "#f2fff9",
    leaves: ["#d1fae5", "#6ee7b7", "#34d399", "#10b981", "#fef3c7", "#a7f3d0"],
    ribbon: ["#ffffff", "#fef9c3", "#fde047", "#fbbf24"],
    ornaments: ["#fffbeb", "#fde047", "#fb7185", "#93c5fd", "#ffffff"],
    snowCluster: ["#ffffff", "#ecfdf5", "#d1fae5", "#fef9c3"],
    gifts: ["#34d399", "#fb7185", "#fbbf24", "#93c5fd"],
    giftRibbon: "#fef9c3",
    halo: ["#d1fae5", "#fef08a", "#a7f3d0"],
    star: ["#ffffff", "#fef9c3", "#fde047"],
    firefly: "#fef08a",
    ring: "#6ee7b7",
    mist: "#6ee7b7",
    bokeh: ["#6ee7b7", "#fde047", "#a7f3d0", "#fda4af"],
    widgetShade: "#041218",
    widgetShadeA: 0.45,
  },
};

const THEME_ORDER: ThemeKey[] = ["champagne", "midnight", "aurora", "sakura", "emerald"];

const MELODY: [number, number, number][] = [
  [392.0, 620, 196.0], [440.0, 270, 0], [392.0, 440, 0], [329.63, 1150, 130.81],
  [392.0, 620, 196.0], [440.0, 270, 0], [392.0, 440, 0], [329.63, 1150, 130.81],
  [587.33, 740, 196.0], [587.33, 390, 0], [493.88, 1080, 246.94],
  [523.25, 740, 130.81], [523.25, 390, 0], [392.0, 1120, 196.0],
  [440.0, 720, 174.61], [440.0, 360, 0], [523.25, 560, 0], [493.88, 280, 0], [440.0, 420, 0],
  [392.0, 560, 130.81], [440.0, 280, 0], [392.0, 420, 0], [329.63, 1150, 164.81],
  [587.33, 740, 196.0], [587.33, 360, 0], [659.25, 560, 0], [587.33, 280, 0], [493.88, 420, 0],
  [523.25, 960, 130.81], [659.25, 1160, 196.0],
  [523.25, 560, 130.81], [392.0, 320, 0], [329.63, 460, 0], [392.0, 560, 196.0], [349.23, 320, 0], [293.66, 460, 0], [261.63, 1550, 130.81],
];

function hexToRgba(hex: string, alpha: number): string {
  if (!hex.startsWith("#")) return hex;
  let c = hex.slice(1);
  if (c.length === 3) c = c.split("").map((x) => x + x).join("");
  const num = parseInt(c, 16);
  return `rgba(${(num >> 16) & 255}, ${(num >> 8) & 255}, ${num & 255}, ${alpha})`;
}

function rand(min: number, max: number): number {
  return min + Math.random() * (max - min);
}

function pick<T>(arr: T[]): T {
  return arr[Math.floor(Math.random() * arr.length)];
}

function clamp(v: number, minV: number, maxV: number): number {
  return Math.max(minV, Math.min(maxV, v));
}

export function mountChristmasTree(opts: TreeSceneOptions): TreeSceneController {
  const { canvas, isWidget } = opts;
  const ctx = canvas.getContext("2d", { alpha: isWidget })!;

  // 单一 Sprite 图集（1024x512 = 128 个 64x64 槽位，仅占用 1 张 2MB GPU 纹理，彻底取代数十张离屏 Canvas）
  const ATLAS_CELL = 64;
  const ATLAS_COLS = 16;
  const ATLAS_ROWS = 8;
  const ATLAS_MAX = ATLAS_COLS * ATLAS_ROWS;
  const atlasCanvas = document.createElement("canvas");
  atlasCanvas.width = ATLAS_CELL * ATLAS_COLS;
  atlasCanvas.height = ATLAS_CELL * ATLAS_ROWS;
  const atlasCtx = atlasCanvas.getContext("2d")!;
  const atlasSlots = new Map<string, { x: number; y: number }>();
  let nextSlot = 0;

  let skyGradCache: { key: string; grad: CanvasGradient | null } = { key: "", grad: null };

  function resetAtlas() {
    atlasSlots.clear();
    nextSlot = 0;
    atlasCtx.clearRect(0, 0, atlasCanvas.width, atlasCanvas.height);
  }

  function paintAtlasCell(cx: number, cy: number, color: string, type: SpriteType) {
    const pad = 2;
    const half = ATLAS_CELL / 2;
    const rad = half - pad;
    const ox = cx + half;
    const oy = cy + half;

    atlasCtx.save();
    atlasCtx.beginPath();
    atlasCtx.rect(cx, cy, ATLAS_CELL, ATLAS_CELL);
    atlasCtx.clip();

    if (type === "bokeh") {
      const grad = atlasCtx.createRadialGradient(ox, oy, 0, ox, oy, rad);
      grad.addColorStop(0, hexToRgba(color, 0.34));
      grad.addColorStop(0.55, hexToRgba(color, 0.22));
      grad.addColorStop(0.78, hexToRgba(color, 0.32));
      grad.addColorStop(0.92, hexToRgba(color, 0.08));
      grad.addColorStop(1, "rgba(0,0,0,0)");
      atlasCtx.fillStyle = grad;
      atlasCtx.fillRect(cx, cy, ATLAS_CELL, ATLAS_CELL);
    } else if (type === "softdisc") {
      const grad = atlasCtx.createRadialGradient(ox, oy, 0, ox, oy, rad);
      grad.addColorStop(0, hexToRgba(color, 1));
      grad.addColorStop(0.32, hexToRgba(color, 0.56));
      grad.addColorStop(0.68, hexToRgba(color, 0.16));
      grad.addColorStop(1, "rgba(0,0,0,0)");
      atlasCtx.fillStyle = grad;
      atlasCtx.fillRect(cx, cy, ATLAS_CELL, ATLAS_CELL);
    } else if (type === "ring") {
      const grad = atlasCtx.createRadialGradient(ox, oy, rad * 0.62, ox, oy, rad);
      grad.addColorStop(0, "rgba(0,0,0,0)");
      grad.addColorStop(0.38, hexToRgba(color, 0.14));
      grad.addColorStop(0.62, hexToRgba(color, 0.78));
      grad.addColorStop(0.72, "rgba(255,255,255,0.92)");
      grad.addColorStop(0.82, hexToRgba(color, 0.42));
      grad.addColorStop(1, "rgba(0,0,0,0)");
      atlasCtx.fillStyle = grad;
      atlasCtx.fillRect(cx, cy, ATLAS_CELL, ATLAS_CELL);
    } else if (type === "snowflake") {
      const halo = atlasCtx.createRadialGradient(ox, oy, 0, ox, oy, rad);
      halo.addColorStop(0, "rgba(255,255,255,0.95)");
      halo.addColorStop(0.18, hexToRgba(color, 0.68));
      halo.addColorStop(0.48, hexToRgba(color, 0.22));
      halo.addColorStop(0.82, hexToRgba(color, 0.05));
      halo.addColorStop(1, "rgba(0,0,0,0)");
      atlasCtx.fillStyle = halo;
      atlasCtx.fillRect(cx, cy, ATLAS_CELL, ATLAS_CELL);

      atlasCtx.translate(ox, oy);
      atlasCtx.strokeStyle = "rgba(255,255,255,0.88)";
      atlasCtx.lineCap = "round";
      const armLen = rad * 0.62;
      for (let k = 0; k < 6; k++) {
        atlasCtx.save();
        atlasCtx.rotate((Math.PI / 3) * k);
        atlasCtx.lineWidth = 1.25;
        atlasCtx.beginPath();
        atlasCtx.moveTo(0, 0);
        atlasCtx.lineTo(armLen, 0);
        atlasCtx.stroke();

        atlasCtx.lineWidth = 0.9;
        const b1 = armLen * 0.56;
        const bLen = armLen * 0.26;
        atlasCtx.beginPath();
        atlasCtx.moveTo(b1, 0);
        atlasCtx.lineTo(b1 + bLen * 0.68, -bLen * 0.72);
        atlasCtx.moveTo(b1, 0);
        atlasCtx.lineTo(b1 + bLen * 0.68, bLen * 0.72);
        atlasCtx.stroke();
        atlasCtx.restore();
      }
    } else {
      const grad = atlasCtx.createRadialGradient(ox, oy, 0, ox, oy, rad);
      grad.addColorStop(0, "rgba(255, 255, 255, 1)");
      grad.addColorStop(0.14, color);
      grad.addColorStop(0.38, hexToRgba(color, 0.38));
      grad.addColorStop(0.72, hexToRgba(color, 0.09));
      grad.addColorStop(1, "rgba(0, 0, 0, 0)");
      atlasCtx.fillStyle = grad;
      atlasCtx.fillRect(cx, cy, ATLAS_CELL, ATLAS_CELL);

      if (type === "flare") {
        atlasCtx.translate(ox, oy);
        for (let r = 0; r < 2; r++) {
          atlasCtx.rotate((Math.PI / 2) * r);
          const ray = atlasCtx.createLinearGradient(-rad, 0, rad, 0);
          ray.addColorStop(0, "rgba(255,255,255,0)");
          ray.addColorStop(0.42, hexToRgba(color, 0.32));
          ray.addColorStop(0.5, "rgba(255,255,255,0.96)");
          ray.addColorStop(0.58, hexToRgba(color, 0.32));
          ray.addColorStop(1, "rgba(255,255,255,0)");
          atlasCtx.fillStyle = ray;
          atlasCtx.beginPath();
          atlasCtx.ellipse(0, 0, rad * 0.96, 1.15, 0, 0, Math.PI * 2);
          atlasCtx.fill();
        }
      }
    }

    atlasCtx.restore();
  }

  function getAtlasSlot(color: string, type: SpriteType = "glow"): { x: number; y: number } {
    const key = `${color}_${type}`;
    const existing = atlasSlots.get(key);
    if (existing) return existing;

    if (nextSlot >= ATLAS_MAX) {
      // 兜底复用到最后一个槽位（单主题约 50 个组合，远小于 128 上限）
      const fallback = atlasSlots.get(`#ffffff_${type}`) || atlasSlots.values().next().value;
      if (fallback) return fallback;
    }

    const idx = nextSlot++;
    const col = idx % ATLAS_COLS;
    const row = Math.floor(idx / ATLAS_COLS);
    const slot = { x: col * ATLAS_CELL, y: row * ATLAS_CELL };
    paintAtlasCell(slot.x, slot.y, color, type);
    atlasSlots.set(key, slot);
    return slot;
  }

  function drawSprite(color: string, type: SpriteType, dx: number, dy: number, dw: number, dh: number) {
    const slot = getAtlasSlot(color, type);
    ctx.drawImage(atlasCanvas, slot.x, slot.y, ATLAS_CELL, ATLAS_CELL, dx, dy, dw, dh);
  }

  function getSkyGradient(h: number, t: ThemeConfig): CanvasGradient {
    const key = `${state.theme}_${h}`;
    if (skyGradCache.key === key && skyGradCache.grad) return skyGradCache.grad;
    const bg = ctx.createLinearGradient(0, 0, 0, h);
    bg.addColorStop(0, t.bgTop);
    bg.addColorStop(0.56, t.bgMid);
    bg.addColorStop(1, t.bgBot);
    skyGradCache = { key, grad: bg };
    return bg;
  }

  const ZOOM_MIN = isWidget ? 0.8 : 0.72;
  const ZOOM_MAX = isWidget ? 1.34 : 1.48;
  const DEFAULT_ZOOM = isWidget ? 1.06 : 1.0;
  const DEFAULT_TILT_X = 0.12;
  const TILT_SOFT_MIN = -0.22;
  const TILT_SOFT_MAX = 0.42;
  const TILT_HARD_MIN = -0.36;
  const TILT_HARD_MAX = 0.56;

  const initZoom = opts.initialZoom && opts.initialZoom > 0 ? clamp(opts.initialZoom, ZOOM_MIN, ZOOM_MAX) : DEFAULT_ZOOM;

  const state = {
    width: window.innerWidth,
    height: window.innerHeight,
    dpr: Math.min(window.devicePixelRatio || 1, 1.25),
    theme: "champagne" as ThemeKey,
    rotSpeed: 1.0,
    snowCount: isWidget ? 44 : 150,
    paused: false,
    scattered: false,
    gatherFromNebula: false,
    time: 0,
    assembleTime: 0,
    rotY: 0,
    tiltX: DEFAULT_TILT_X,
    targetTiltX: DEFAULT_TILT_X,
    zoom: initZoom,
    targetZoom: initZoom,
    dragging: false,
    lastX: 0,
    lastY: 0,
    dragVelY: 0,
    dragVelX: 0,
    clickThrough: false,
    budgetScale: 1.0,
    ecoLevel: 0,
    lastInteractAt: performance.now(),
    zoomNotifyTimer: null as number | null,
    lastLimitToastAt: 0,
  };

  const TREE_H = 590;
  const BASE_R = 250;
  const TOP_Y = -TREE_H * 0.55;
  const BOT_Y = TREE_H * 0.45;
  const FLOOR_Y = BOT_Y + 34;

  let treeParticles: TreeParticle[] = [];
  let haloParticles: {
    angle: number; r: number; y: number; speed: number; bobAmp: number;
    size: number; color: string; phase: number; twinkle: number;
  }[] = [];
  let fireflies: {
    angle: number; radius: number; y: number; vy: number; vr: number;
    size: number; phase: number; twinkle: number;
  }[] = [];
  let bgStars: {
    x: number; y: number; r: number; phase: number; speed: number; flare: boolean;
  }[] = [];
  let bokehOrbs: {
    x: number; y: number; r: number; vx: number; vy: number; alpha: number; phase: number; color: string;
  }[] = [];
  let snowParticles: {
    x: number; y: number; r: number; isBokeh: boolean; isFlake: boolean;
    vy: number; vx: number; sway: number; phase: number; alpha: number;
  }[] = [];
  let wandTrail: {
    x: number; y: number; vx: number; vy: number; size: number; alpha: number; color: string; type: SpriteType;
  }[] = [];
  let burstDust: {
    x: number; y: number; vx: number; vy: number; size: number; alpha: number; decay: number; color: string; type: SpriteType;
  }[] = [];
  let spiralSparkles: {
    x: number; y: number; z: number; vy: number; size: number; alpha: number; color: string;
  }[] = [];
  let comets: {
    x: number; y: number; vx: number; vy: number; life: number; color: string;
  }[] = [];
  let groundRipples: {
    radius: number; angle: number; speed: number; size: number; phase: number;
  }[] = [];
  let baseRunes: {
    radius: number; angle: number; speed: number; size: number; layer: number; phase: number;
  }[] = [];
  let giftAnchors: {
    x: number; y: number; z: number; r: number; color: string; colorIdx: number;
  }[] = [];
  let lakeMist: {
    angle: number; radius: number; y: number; speed: number; size: number; alpha: number; phase: number;
  }[] = [];
  let activeBudgetScale = 1.0;

  // 预分配渲染容器，彻底消除每帧临时对象 GC
  const renderList: TreeParticle[] = [];
  const reflectionList: TreeParticle[] = [];
  const _proj = { sx: 0, sy: 0, scale: 0, depth: 0, camZ: 0 };

  function markInteraction() {
    state.lastInteractAt = performance.now();
  }

  function computeBudgetScale(): number {
    const area = Math.max(1, state.width * state.height);
    if (isWidget) {
      const refArea = 360 * 460;
      const ratio = Math.sqrt(area / refArea);
      return clamp(0.62 * ratio, 0.46, 0.80);
    }
    const refArea = 1280 * 780;
    const ratio = Math.sqrt(area / refArea);
    return clamp(ratio, 0.6, 1.02);
  }

  function resize() {
    state.width = window.innerWidth;
    state.height = window.innerHeight;
    // 软发光粒子在 1.25x DPR 下即可保持清晰细腻，大幅降低显存与 GPU 填充压力
    state.dpr = Math.min(window.devicePixelRatio || 1, isWidget ? 1.25 : 1.35);
    canvas.width = Math.floor(state.width * state.dpr);
    canvas.height = Math.floor(state.height * state.dpr);
    ctx.setTransform(state.dpr, 0, 0, state.dpr, 0, 0);
    state.budgetScale = computeBudgetScale();
    skyGradCache = { key: "", grad: null };
  }

  function initBackground() {
    bgStars = [];
    if (!isWidget) {
      const starCount = Math.round(170 * clamp(state.budgetScale, 0.65, 1.0));
      for (let i = 0; i < starCount; i++) {
        bgStars.push({
          x: rand(0, state.width),
          y: rand(0, state.height * 0.78),
          r: rand(0.6, 2.2),
          phase: rand(0, Math.PI * 2),
          speed: rand(0.7, 2.5),
          flare: Math.random() < 0.08,
        });
      }
    }

    bokehOrbs = [];
    if (!isWidget) {
      const bColors = THEMES[state.theme].bokeh;
      const bokehCount = Math.round(24 * clamp(state.budgetScale, 0.6, 1.0));
      for (let i = 0; i < bokehCount; i++) {
        bokehOrbs.push({
          x: rand(0, state.width),
          y: rand(0, state.height),
          r: rand(24, 90),
          vx: rand(-0.16, 0.16),
          vy: rand(-0.24, -0.04),
          alpha: rand(0.04, 0.11),
          phase: rand(0, Math.PI * 2),
          color: pick(bColors),
        });
      }
    }
  }

  function makeParticle(base: Omit<
    TreeParticle,
    "sx" | "sy" | "sz" | "x" | "y" | "z" | "targetS" | "stairOffA" | "stairOffR" | "stairOffY" |
    "climbSpan" | "settleDur" | "flightSpeed" | "visAlpha" | "gStartX" | "gStartY" | "gStartZ" |
    "_sx" | "_sy" | "_scale" | "_depth" | "_camZ" | "_rsx" | "_rsy" | "_rscale"
  >): TreeParticle {
    return {
      ...base,
      sx: 0, sy: 0, sz: 0,
      x: 0, y: 0, z: 0,
      targetS: 0, stairOffA: 0, stairOffR: 0, stairOffY: 0,
      climbSpan: 0.25, settleDur: 0.5, flightSpeed: 0, visAlpha: 0,
      gStartX: 0, gStartY: 0, gStartZ: 0,
      _sx: 0, _sy: 0, _scale: 0, _depth: 0, _camZ: 0,
      _rsx: 0, _rsy: 0, _rscale: 0,
    };
  }

  function createTree(withSound = true) {
    treeParticles = [];
    haloParticles = [];
    fireflies = [];
    groundRipples = [];
    baseRunes = [];
    giftAnchors = [];
    lakeMist = [];
    state.assembleTime = 0;
    activeBudgetScale = state.budgetScale;
    const t = THEMES[state.theme];
    const bScale = activeBudgetScale;

    // 1. 树叶星尘主层
    const leafCount = Math.round((isWidget ? 1420 : 2150) * bScale);
    for (let i = 0; i < leafCount; i++) {
      const hNorm = Math.pow(Math.random(), 0.82);
      const yBase = TOP_Y + hNorm * (BOT_Y - TOP_Y);
      const tierPhase = (hNorm * 8) % 1;
      const tierProfile = 0.72 + 0.34 * Math.pow(tierPhase, 0.65);
      const maxR = hNorm * BASE_R * tierProfile;
      const radial = Math.pow(Math.random(), 0.34);
      const r = maxR * radial;
      const angle = Math.random() * Math.PI * 2;
      const droop = Math.pow(radial, 1.8) * (10 + hNorm * 16);

      treeParticles.push(makeParticle({
        kind: "leaf",
        tx: Math.cos(angle) * r,
        ty: yBase + droop,
        tz: Math.sin(angle) * r,
        hNorm,
        size: radial > 0.86 ? rand(3.6, 6.8) : rand(2.4, 4.9),
        color: pick(t.leaves),
        phase: rand(0, Math.PI * 2),
        twinkle: rand(1.5, 3.6),
        flare: radial > 0.94 && Math.random() < 0.14,
        reflect: !isWidget && radial > 0.76 && hNorm > 0.42 && Math.random() < 0.25,
        ease: rand(0.032, 0.062),
      }));
    }

    // 2. 螺旋丝带光流层
    const ribbonStrands = 3;
    const perStrand = Math.round((isWidget ? 200 : 275) * bScale);
    for (let s = 0; s < ribbonStrands; s++) {
      for (let i = 0; i < perStrand; i++) {
        const hNorm = i / Math.max(1, perStrand - 1);
        const turns = 4.6;
        const angle = hNorm * Math.PI * 2 * turns + (s * Math.PI * 2) / ribbonStrands;
        const r = (hNorm * BASE_R * 1.07 + 8) + Math.sin(hNorm * 18) * 4;
        const y = TOP_Y + 8 + hNorm * (BOT_Y - TOP_Y - 6);
        const jitter = rand(-2.8, 2.8);

        treeParticles.push(makeParticle({
          kind: "ribbon",
          strand: s,
          ribbonT: 1 - hNorm,
          tx: Math.cos(angle) * r + jitter,
          ty: y + rand(-2.0, 2.0),
          tz: Math.sin(angle) * r + jitter,
          hNorm,
          size: rand(4.6, 8.6),
          color: pick(t.ribbon),
          phase: hNorm * 14 + s * 2.1,
          twinkle: 2.4,
          flare: false,
          reflect: !isWidget && i % 3 === 0,
          ease: rand(0.035, 0.065),
        }));
      }
    }

    // 3. 树身宝石装饰球
    const ornamentCount = Math.round((isWidget ? 110 : 155) * bScale);
    for (let i = 0; i < ornamentCount; i++) {
      const hNorm = rand(0.1, 0.96);
      const y = TOP_Y + hNorm * (BOT_Y - TOP_Y);
      const r = hNorm * BASE_R * rand(0.86, 1.06);
      const angle = rand(0, Math.PI * 2);

      treeParticles.push(makeParticle({
        kind: "ornament",
        tx: Math.cos(angle) * r,
        ty: y + 6,
        tz: Math.sin(angle) * r,
        hNorm,
        size: rand(8.8, 15.5),
        color: pick(t.ornaments),
        phase: rand(0, Math.PI * 2),
        twinkle: rand(2.2, 4.4),
        flare: Math.random() < 0.48,
        reflect: !isWidget && hNorm > 0.34,
        ease: rand(0.03, 0.055),
      }));
    }

    // 4. 外层轻盈雪花星簇
    const clusterCount = Math.round((isWidget ? 44 : 74) * bScale);
    for (let i = 0; i < clusterCount; i++) {
      const hNorm = rand(0.12, 0.95);
      const y = TOP_Y + hNorm * (BOT_Y - TOP_Y) + rand(-10, 10);
      const outerR = hNorm * BASE_R * rand(1.1, 1.28) + rand(12, 34);
      const angle = rand(0, Math.PI * 2);

      treeParticles.push(makeParticle({
        kind: "snowcluster",
        nonCore: true,
        tx: Math.cos(angle) * outerR,
        ty: y,
        tz: Math.sin(angle) * outerR,
        hNorm,
        size: rand(12.0, 22.0),
        color: pick(t.snowCluster),
        phase: rand(0, Math.PI * 2),
        twinkle: rand(0.65, 1.35),
        flare: false,
        reflect: false,
        ease: rand(0.028, 0.05),
      }));
    }

    // 5. 树冠下方 3D 粒子礼盒簇
    const giftBoxCount = isWidget ? 6 : 8;
    for (let g = 0; g < giftBoxCount; g++) {
      const baseAngle = (g / giftBoxCount) * Math.PI * 2 + rand(-0.22, 0.22);
      const dist = rand(92, 188);
      const cxBox = Math.cos(baseAngle) * dist;
      const czBox = Math.sin(baseAngle) * dist;
      const bw = rand(26, 44);
      const bh = rand(22, 38);
      const bd = rand(26, 42);
      const yaw = rand(0, Math.PI * 2);
      const cosG = Math.cos(yaw);
      const sinG = Math.sin(yaw);
      const boxColor = t.gifts[g % t.gifts.length];
      const baseY = FLOOR_Y - 2;

      giftAnchors.push({
        x: cxBox,
        y: baseY,
        z: czBox,
        r: Math.max(bw, bd) * 0.92,
        color: boxColor,
        colorIdx: g % t.gifts.length,
      });

      const addGiftPt = (lx: number, ly: number, lz: number, isRibbon: boolean, ptSize: number) => {
        const rx = lx * cosG - lz * sinG;
        const rz = lx * sinG + lz * cosG;
        treeParticles.push(makeParticle({
          kind: isRibbon ? "giftRibbon" : "gift",
          giftColorIdx: g % t.gifts.length,
          nonCore: !isRibbon && Math.random() < 0.35,
          tx: cxBox + rx,
          ty: baseY - ly,
          tz: czBox + rz,
          hNorm: 0.98,
          size: ptSize,
          color: isRibbon ? t.giftRibbon : boxColor,
          phase: rand(0, Math.PI * 2),
          twinkle: isRibbon ? rand(1.8, 3.0) : rand(0.9, 1.9),
          flare: false,
          reflect: !isWidget && ly < bh * 0.45 && Math.random() < 0.25,
          ease: rand(0.035, 0.06),
        }));
      };

      const hw = bw * 0.5;
      const hd = bd * 0.5;
      const edgeSamples = isWidget ? 4 : 5;
      const edges: [[number, number, number], [number, number, number]][] = [
        [[-hw, 0, -hd], [hw, 0, -hd]], [[hw, 0, -hd], [hw, 0, hd]],
        [[hw, 0, hd], [-hw, 0, hd]], [[-hw, 0, hd], [-hw, 0, -hd]],
        [[-hw, bh, -hd], [hw, bh, -hd]], [[hw, bh, -hd], [hw, bh, hd]],
        [[hw, bh, hd], [-hw, bh, hd]], [[-hw, bh, hd], [-hw, bh, -hd]],
        [[-hw, 0, -hd], [-hw, bh, -hd]], [[hw, 0, -hd], [hw, bh, -hd]],
        [[hw, 0, hd], [hw, bh, hd]], [[-hw, 0, hd], [-hw, bh, hd]],
      ];
      for (const [a, b] of edges) {
        for (let k = 0; k <= edgeSamples; k++) {
          const u = k / edgeSamples;
          addGiftPt(
            a[0] + (b[0] - a[0]) * u + rand(-0.8, 0.8),
            a[1] + (b[1] - a[1]) * u + rand(-0.6, 0.6),
            a[2] + (b[2] - a[2]) * u + rand(-0.8, 0.8),
            false,
            rand(3.0, 4.8),
          );
        }
      }
      const ribSamples = isWidget ? 4 : 6;
      for (let k = 0; k <= ribSamples; k++) {
        const u = k / ribSamples;
        addGiftPt(-hw + bw * u, bh + 0.8, 0, true, rand(3.8, 5.4));
        addGiftPt(0, bh + 0.8, -hd + bd * u, true, rand(3.8, 5.4));
        addGiftPt(0, bh * u, hd + 0.6, true, rand(3.4, 4.8));
        addGiftPt(hw + 0.6, bh * u, 0, true, rand(3.4, 4.8));
      }
      for (let k = 0; k < 6; k++) {
        const ba = (k / 6) * Math.PI * 2;
        addGiftPt(Math.cos(ba) * 6.5, bh + 4.5 + Math.abs(Math.sin(ba)) * 3.5, Math.sin(ba) * 4.5, true, rand(4.5, 6.4));
      }
    }

    // 6. 树顶伯利恒之星
    const starY = TOP_Y - 22;
    for (let i = 0; i < 68; i++) {
      let tx: number;
      let ty: number;
      let tz: number;
      let isTip = false;
      if (i < 44) {
        const idx = i % 8;
        const a0 = (idx * Math.PI) / 4 - Math.PI / 2;
        const a1 = ((idx + 1) * Math.PI) / 4 - Math.PI / 2;
        const r0 = idx % 2 === 0 ? 24 : 7;
        const r1 = (idx + 1) % 2 === 0 ? 24 : 7;
        const f = Math.random();
        tx = Math.cos(a0) * r0 * (1 - f) + Math.cos(a1) * r1 * f + rand(-0.8, 0.8);
        ty = starY + Math.sin(a0) * r0 * (1 - f) + Math.sin(a1) * r1 * f + rand(-0.8, 0.8);
        tz = rand(-2.5, 2.5);
        isTip = i < 4;
      } else if (i < 60) {
        const a = ((i - 44) / 16) * Math.PI * 2;
        tx = Math.cos(a) * 30;
        tz = Math.sin(a) * 30;
        ty = starY + Math.sin(a * 2) * 4;
      } else {
        const rad = rand(0, 7);
        const th = rand(0, Math.PI * 2);
        const ph = rand(0, Math.PI);
        tx = rad * Math.sin(ph) * Math.cos(th);
        ty = starY + rad * Math.cos(ph);
        tz = rad * Math.sin(ph) * Math.sin(th);
      }

      treeParticles.push(makeParticle({
        kind: "star",
        tx, ty, tz,
        hNorm: 0,
        size: isTip ? rand(4.2, 5.8) : rand(2.0, 4.0),
        color: pick(t.star),
        phase: rand(0, Math.PI * 2),
        twinkle: rand(2.6, 5.0),
        flare: isTip,
        reflect: false,
        ease: 0.045,
      }));
    }

    // 7. 树身环绕星尘纱幔
    const haloCount = Math.round((isWidget ? 130 : 320) * bScale);
    for (let i = 0; i < haloCount; i++) {
      const hNorm = Math.pow(Math.random(), 0.78);
      const y = TOP_Y - 14 + hNorm * (BOT_Y - TOP_Y + 34);
      const r = hNorm * BASE_R * rand(1.08, 1.48) + rand(18, 45);
      haloParticles.push({
        angle: rand(0, Math.PI * 2),
        r,
        y,
        speed: rand(0.002, 0.007) * (Math.random() < 0.7 ? 1 : -1),
        bobAmp: rand(4, 15),
        size: rand(2.5, 6.2),
        color: pick(t.halo),
        phase: rand(0, Math.PI * 2),
        twinkle: rand(1.1, 2.8),
      });
    }

    // 8. 上升萤火流光
    const ffCount = Math.round((isWidget ? 36 : 85) * bScale);
    for (let i = 0; i < ffCount; i++) {
      fireflies.push({
        angle: rand(0, Math.PI * 2),
        radius: rand(95, BASE_R + 180),
        y: rand(TOP_Y - 70, FLOOR_Y),
        vy: rand(-0.35, -1.0),
        vr: rand(0.003, 0.011) * (Math.random() < 0.5 ? 1 : -1),
        size: rand(5.5, 13.0),
        phase: rand(0, Math.PI * 2),
        twinkle: rand(1.5, 3.6),
      });
    }

    // 9. 底座多层次全息光环粒子
    const runeCount = Math.round((isWidget ? 60 : 102) * bScale);
    for (let i = 0; i < runeCount; i++) {
      const layer = i % 2;
      baseRunes.push({
        radius: layer === 0 ? 158 : 246,
        angle: (i / runeCount) * Math.PI * 2,
        speed: layer === 0 ? 0.0032 : -0.0021,
        size: layer === 0 ? 4.4 : 5.2,
        layer,
        phase: (i / runeCount) * Math.PI * 8,
      });
    }

    const rippleCount = Math.round((isWidget ? 120 : 260) * bScale);
    for (let i = 0; i < rippleCount; i++) {
      const ring = i % 4;
      const radius = 128 + ring * 74 + rand(-12, 12);
      groundRipples.push({
        radius,
        angle: rand(0, Math.PI * 2),
        speed: (ring % 2 === 0 ? 1 : -1) * rand(0.0014, 0.0042),
        size: rand(2.8, 6.2),
        phase: rand(0, Math.PI * 2),
      });
    }

    if (!isWidget) {
      const mistCount = Math.round(24 * bScale);
      for (let i = 0; i < mistCount; i++) {
        const a = (i / Math.max(1, mistCount)) * Math.PI * 2 + rand(-0.2, 0.2);
        lakeMist.push({
          angle: a,
          radius: rand(80, 360),
          y: FLOOR_Y - rand(-10, 26),
          speed: rand(0.0008, 0.0024) * (i % 2 === 0 ? 1 : -1),
          size: rand(85, 175),
          alpha: rand(0.028, 0.065),
          phase: rand(0, Math.PI * 2),
        });
      }
    }

    prepareSpiralGather(false, withSound);
  }

  function applyTheme() {
    const t = THEMES[state.theme];
    resetAtlas();
    skyGradCache = { key: "", grad: null };
    for (const p of treeParticles) {
      if (p.kind === "leaf") p.color = pick(t.leaves);
      else if (p.kind === "ribbon") p.color = pick(t.ribbon);
      else if (p.kind === "ornament") p.color = pick(t.ornaments);
      else if (p.kind === "snowcluster") p.color = pick(t.snowCluster);
      else if (p.kind === "gift") p.color = t.gifts[(p.giftColorIdx ?? 0) % t.gifts.length];
      else if (p.kind === "giftRibbon") p.color = t.giftRibbon;
      else if (p.kind === "star") p.color = pick(t.star);
    }
    for (const g of giftAnchors) {
      g.color = t.gifts[g.colorIdx % t.gifts.length];
    }
    for (const h of haloParticles) {
      h.color = pick(t.halo);
    }
    for (const b of bokehOrbs) {
      b.color = pick(t.bokeh);
    }
  }

  function initSnow() {
    snowParticles = [];
    const targetCount = Math.round(state.snowCount * (isWidget ? clamp(state.budgetScale * 1.15, 0.65, 1.0) : 1.0));
    for (let i = 0; i < targetCount; i++) {
      const depthLayer = Math.random();
      snowParticles.push({
        x: rand(0, state.width),
        y: rand(0, state.height),
        r: depthLayer > 0.85 ? rand(6.5, 13.5) : rand(1.4, 4.2),
        isBokeh: depthLayer > 0.85,
        isFlake: depthLayer <= 0.85 && depthLayer > 0.7,
        vy: depthLayer > 0.85 ? rand(0.55, 1.3) : rand(0.28, 0.95),
        vx: rand(-0.25, 0.25),
        sway: rand(0.45, 1.5),
        phase: rand(0, Math.PI * 2),
        alpha: depthLayer > 0.85 ? rand(0.08, 0.22) : rand(0.22, 0.72),
      });
    }
  }

  function spawnComet() {
    const dir = Math.random() < 0.5 ? 1 : -1;
    comets.push({
      x: dir > 0 ? rand(state.width * 0.08, state.width * 0.55) : rand(state.width * 0.45, state.width * 0.92),
      y: rand(state.height * 0.05, state.height * 0.28),
      vx: dir * rand(5.5, 9.0),
      vy: rand(1.6, 3.6),
      life: 1.0,
      color: pick(THEMES[state.theme].ribbon),
    });
  }

  function spawnSoftBloom(x: number, y: number) {
    const t = THEMES[state.theme];
    const palette = [...t.ribbon, ...t.ornaments];
    const count = isWidget ? 26 : 38;
    for (let i = 0; i < count && burstDust.length < 160; i++) {
      const a = rand(0, Math.PI * 2);
      const spd = rand(0.5, 3.8);
      burstDust.push({
        x, y,
        vx: Math.cos(a) * spd,
        vy: Math.sin(a) * spd - 0.5,
        size: rand(6, 17),
        alpha: 1,
        decay: rand(0.01, 0.022),
        color: pick(palette),
        type: Math.random() < 0.32 ? "flare" : Math.random() < 0.24 ? "snowflake" : "glow",
      });
    }
  }

  const STAIR_TURNS = 5.5;
  const STAIR_CLIMB_DUR = 2.85;
  const _stairOut = { x: 0, y: 0, z: 0 };

  function getStairPos(s: number, offsetA = 0, offsetR = 0, offsetY = 0) {
    const clamped = Math.max(0, Math.min(1, s));
    const ang = clamped * STAIR_TURNS * Math.PI * 2 + offsetA;
    const r = Math.max(12, (1 - clamped) * BASE_R * 1.68 + 34 + offsetR);
    const y = BOT_Y + 26 - clamped * (BOT_Y + 26 - (TOP_Y - 24)) + offsetY;
    _stairOut.x = Math.cos(ang) * r;
    _stairOut.y = y;
    _stairOut.z = Math.sin(ang) * r;
    return _stairOut;
  }

  // ---- Web Audio: 粒子化作圣诞树汇聚音效 & 八音盒 ----
  let audioCtx: AudioContext | null = null;
  let musicOn = false;
  let musicTimer: number | null = null;
  let noteIndex = 0;
  let sfxOn = true;
  let swirlNoiseBuffer: AudioBuffer | null = null;
  let activeSfxNodes: AudioNode[] = [];
  let pendingAssembleSfx = false;

  function ensureAudioCtx(): AudioContext | null {
    if (!audioCtx) {
      const Ctor = window.AudioContext || (window as unknown as { webkitAudioContext?: typeof AudioContext }).webkitAudioContext;
      if (!Ctor) return null;
      audioCtx = new Ctor();
    }
    return audioCtx;
  }

  function stopAssembleSfx() {
    if (!activeSfxNodes.length) return;
    for (const n of activeSfxNodes) {
      try {
        if ("stop" in n && typeof (n as OscillatorNode).stop === "function") {
          (n as OscillatorNode).stop();
        }
      } catch {
        // ignore already stopped
      }
      try {
        n.disconnect();
      } catch {
        // ignore
      }
    }
    activeSfxNodes = [];
  }

  function getSwirlNoiseBuffer(ctxAudio: AudioContext): AudioBuffer {
    if (swirlNoiseBuffer) return swirlNoiseBuffer;
    const dur = 2.8;
    const len = Math.floor(ctxAudio.sampleRate * dur);
    const buf = ctxAudio.createBuffer(1, len, ctxAudio.sampleRate);
    const data = buf.getChannelData(0);
    let b0 = 0;
    let b1 = 0;
    let b2 = 0;
    for (let i = 0; i < len; i++) {
      const white = Math.random() * 2 - 1;
      b0 = 0.997 * b0 + white * 0.029;
      b1 = 0.985 * b1 + white * 0.032;
      b2 = 0.95 * b2 + white * 0.048;
      data[i] = (b0 + b1 + b2 + white * 0.06) * 0.5;
    }
    swirlNoiseBuffer = buf;
    return buf;
  }

  function playAssembleSfx(fromNebula = false) {
    if (!sfxOn) return;
    const ctxAudio = ensureAudioCtx();
    if (!ctxAudio) return;

    const trigger = () => {
      stopAssembleSfx();
      const now = ctxAudio.currentTime + 0.02;
      const master = ctxAudio.createGain();
      const vol = isWidget ? 0.58 : 0.85;
      master.gain.setValueAtTime(vol, now);
      master.connect(ctxAudio.destination);
      activeSfxNodes.push(master);

      // 1) 星尘螺旋上升气流
      const noise = ctxAudio.createBufferSource();
      noise.buffer = getSwirlNoiseBuffer(ctxAudio);
      const filter = ctxAudio.createBiquadFilter();
      filter.type = "bandpass";
      filter.Q.setValueAtTime(3.4, now);
      filter.frequency.setValueAtTime(fromNebula ? 220 : 280, now);
      filter.frequency.exponentialRampToValueAtTime(1450, now + 1.85);
      filter.frequency.exponentialRampToValueAtTime(2800, now + 2.65);

      const nGain = ctxAudio.createGain();
      nGain.gain.setValueAtTime(0.0001, now);
      nGain.gain.linearRampToValueAtTime(0.085, now + 0.55);
      nGain.gain.linearRampToValueAtTime(0.11, now + 2.05);
      nGain.gain.exponentialRampToValueAtTime(0.0001, now + 2.75);

      noise.connect(filter);
      filter.connect(nGain);
      nGain.connect(master);
      noise.start(now);
      noise.stop(now + 2.78);
      activeSfxNodes.push(noise, filter, nGain);

      // 2) 随螺旋攀升加速的梦境竖琴 / 钢片琴琶音
      const arpNotes = [
        261.63, 329.63, 392.0, 493.88,
        523.25, 587.33, 659.25, 739.99,
        783.99, 987.77, 1046.5, 1174.66,
        1318.51, 1567.98,
      ];
      const totalClimb = 2.55;
      for (let i = 0; i < arpNotes.length; i++) {
        const u = i / (arpNotes.length - 1);
        const tNote = now + 0.1 + Math.pow(u, 0.88) * totalClimb;
        const freq = arpNotes[i];

        const osc = ctxAudio.createOscillator();
        const bell = ctxAudio.createOscillator();
        const g = ctxAudio.createGain();
        const bg = ctxAudio.createGain();

        osc.type = "sine";
        osc.frequency.setValueAtTime(freq, tNote);
        bell.type = "triangle";
        bell.frequency.setValueAtTime(freq * 2.0, tNote);

        const peak = 0.042 + u * 0.022;
        g.gain.setValueAtTime(0.0001, tNote);
        g.gain.exponentialRampToValueAtTime(peak, tNote + 0.018);
        g.gain.exponentialRampToValueAtTime(0.0001, tNote + 0.85);

        bg.gain.setValueAtTime(0.0001, tNote);
        bg.gain.exponentialRampToValueAtTime(peak * 0.28, tNote + 0.012);
        bg.gain.exponentialRampToValueAtTime(0.0001, tNote + 0.36);

        osc.connect(g);
        bell.connect(bg);
        g.connect(master);
        bg.connect(master);

        osc.start(tNote);
        bell.start(tNote);
        osc.stop(tNote + 0.9);
        bell.stop(tNote + 0.4);
        activeSfxNodes.push(osc, bell, g, bg);
      }

      // 3) 树顶主星点亮瞬间风铃和弦收尾
      const tStar = now + 2.68;
      const chord = [523.25, 783.99, 987.77, 1318.51, 1567.98, 2093.0];
      chord.forEach((f, idx) => {
        const t0 = tStar + idx * 0.028;
        const osc = ctxAudio.createOscillator();
        const g = ctxAudio.createGain();
        osc.type = idx % 2 === 0 ? "sine" : "triangle";
        osc.frequency.setValueAtTime(f, t0);
        const amp = idx === 0 ? 0.055 : 0.042 / (1 + idx * 0.16);
        g.gain.setValueAtTime(0.0001, t0);
        g.gain.exponentialRampToValueAtTime(amp, t0 + 0.03);
        g.gain.exponentialRampToValueAtTime(0.0001, t0 + 2.15);
        osc.connect(g);
        g.connect(master);
        osc.start(t0);
        osc.stop(t0 + 2.2);
        activeSfxNodes.push(osc, g);
      });

      const pad = ctxAudio.createOscillator();
      const padG = ctxAudio.createGain();
      pad.type = "sine";
      pad.frequency.setValueAtTime(261.63, tStar - 0.05);
      padG.gain.setValueAtTime(0.0001, tStar - 0.05);
      padG.gain.exponentialRampToValueAtTime(0.048, tStar + 0.25);
      padG.gain.exponentialRampToValueAtTime(0.0001, tStar + 2.25);
      pad.connect(padG);
      padG.connect(master);
      pad.start(tStar - 0.05);
      pad.stop(tStar + 2.3);
      activeSfxNodes.push(pad, padG);
    };

    if (ctxAudio.state === "running") {
      pendingAssembleSfx = false;
      trigger();
    } else {
      pendingAssembleSfx = true;
      ctxAudio.resume().then(() => {
        if (pendingAssembleSfx && !state.scattered && state.assembleTime < STAIR_CLIMB_DUR + 0.6) {
          pendingAssembleSfx = false;
          trigger();
        }
      }).catch(() => {});
    }
  }

  function playDreamyNote(freq: number, bassFreq: number) {
    if (!audioCtx) return;
    const now = audioCtx.currentTime;
    const osc = audioCtx.createOscillator();
    const overtone = audioCtx.createOscillator();
    const gain = audioCtx.createGain();
    const overGain = audioCtx.createGain();

    osc.type = "sine";
    osc.frequency.setValueAtTime(freq * 2, now);
    overtone.type = "triangle";
    overtone.frequency.setValueAtTime(freq * 4, now);

    gain.gain.setValueAtTime(0.0001, now);
    gain.gain.exponentialRampToValueAtTime(0.06, now + 0.025);
    gain.gain.exponentialRampToValueAtTime(0.0001, now + 2.8);

    overGain.gain.setValueAtTime(0.0001, now);
    overGain.gain.exponentialRampToValueAtTime(0.012, now + 0.018);
    overGain.gain.exponentialRampToValueAtTime(0.0001, now + 0.9);

    osc.connect(gain);
    overtone.connect(overGain);
    gain.connect(audioCtx.destination);
    overGain.connect(audioCtx.destination);

    osc.start(now);
    overtone.start(now);
    osc.stop(now + 2.9);
    overtone.stop(now + 1.0);

    if (bassFreq > 0) {
      const pad = audioCtx.createOscillator();
      const padGain = audioCtx.createGain();
      pad.type = "sine";
      pad.frequency.setValueAtTime(bassFreq, now);
      padGain.gain.setValueAtTime(0.0001, now);
      padGain.gain.exponentialRampToValueAtTime(0.032, now + 0.25);
      padGain.gain.exponentialRampToValueAtTime(0.0001, now + 3.2);
      pad.connect(padGain);
      padGain.connect(audioCtx.destination);
      pad.start(now);
      pad.stop(now + 3.3);
    }
  }

  function scheduleNextNote() {
    if (!musicOn) return;
    const [freq, dur, bass] = MELODY[noteIndex % MELODY.length];
    playDreamyNote(freq, bass);
    noteIndex++;
    musicTimer = window.setTimeout(scheduleNextNote, dur);
  }

  function unlockAudioOnGesture() {
    if (!audioCtx || audioCtx.state === "running") return;
    audioCtx.resume().then(() => {
      if (pendingAssembleSfx && !state.scattered && state.assembleTime < STAIR_CLIMB_DUR) {
        pendingAssembleSfx = false;
        playAssembleSfx(state.gatherFromNebula);
      }
    }).catch(() => {});
  }

  function prepareSpiralGather(fromCurrent: boolean, withSound = true) {
    state.scattered = false;
    state.assembleTime = 0;
    state.gatherFromNebula = fromCurrent;
    spiralSparkles = [];
    opts.onScatterChange?.(false);

    for (const p of treeParticles) {
      p.targetS =
        p.kind === "star" ? 1.0 :
        p.kind === "gift" || p.kind === "giftRibbon" ? rand(0.02, 0.14) :
        Math.max(0, Math.min(0.99, 1 - p.hNorm));
      p.stairOffA = rand(-0.34, 0.34);
      p.stairOffR = rand(-28, 38);
      p.stairOffY = rand(-10, 10);
      p.climbSpan = p.kind === "ribbon" ? 0.28 : p.kind === "star" ? 0.26 : rand(0.22, 0.34);
      p.settleDur = rand(0.42, 0.62);
      p.flightSpeed = 0;

      if (!fromCurrent) {
        const sEntry = Math.max(0, p.targetS - p.climbSpan);
        const pos = getStairPos(sEntry, p.stairOffA, p.stairOffR, p.stairOffY);
        p.x = pos.x;
        p.y = pos.y;
        p.z = pos.z;
        p.visAlpha = 0;
        const sa = rand(0, Math.PI * 2);
        const sr = rand(320, 820);
        p.sx = Math.cos(sa) * sr;
        p.sz = Math.sin(sa) * sr;
        p.sy = rand(-420, 420);
      } else {
        p.gStartX = p.x;
        p.gStartY = p.y;
        p.gStartZ = p.z;
        p.visAlpha = 1;
      }
    }

    if (withSound) {
      playAssembleSfx(fromCurrent);
    }
  }

  function scheduleZoomSync() {
    if (state.zoomNotifyTimer !== null) window.clearTimeout(state.zoomNotifyTimer);
    state.zoomNotifyTimer = window.setTimeout(() => {
      opts.onZoomChange?.(Number(state.targetZoom.toFixed(3)));
    }, 260);
  }

  function projectInto(
    x: number, y: number, z: number,
    cosY: number, sinY: number, cosX: number, sinX: number,
    cx: number, cy: number, fov: number,
    out: typeof _proj,
  ): boolean {
    const x1 = x * cosY - z * sinY;
    const z1 = x * sinY + z * cosY;
    const y2 = y * cosX - z1 * sinX;
    const z2 = y * sinX + z1 * cosX;

    const camZ = 780 / state.zoom;
    const depth = camZ + z2;
    if (depth <= 55) return false;

    const scale = fov / depth;
    out.sx = cx + x1 * scale;
    out.sy = cy + y2 * scale;
    out.scale = scale;
    out.depth = depth;
    out.camZ = camZ;
    return true;
  }

  function project(
    x: number, y: number, z: number,
    cosY: number, sinY: number, cosX: number, sinX: number,
    cx: number, cy: number, fov: number,
  ) {
    return projectInto(x, y, z, cosY, sinY, cosX, sinX, cx, cy, fov, _proj) ? _proj : null;
  }

  function drawDreamySky(w: number, h: number, t: ThemeConfig, eco: number) {
    if (isWidget) {
      ctx.globalCompositeOperation = "source-over";
      ctx.globalAlpha = 1;
      ctx.clearRect(0, 0, w, h);
      return;
    }

    ctx.globalCompositeOperation = "source-over";
    ctx.globalAlpha = 1;
    ctx.fillStyle = getSkyGradient(h, t);
    ctx.fillRect(0, 0, w, h);

    ctx.globalCompositeOperation = "screen";
    const auroraFade = 1 - eco * 0.22;

    const w1x = w * 0.48 + Math.sin(state.time * 0.21) * w * 0.18;
    const w1y = h * 0.2 + Math.cos(state.time * 0.16) * 35;
    const r1 = w * 0.56;
    ctx.globalAlpha = t.aurora1A * auroraFade;
    drawSprite(t.aurora1, "softdisc", w1x - r1, w1y - r1 * 0.72, r1 * 2, r1 * 1.44);

    const w2x = w * 0.55 + Math.cos(state.time * 0.16) * w * 0.22;
    const w2y = h * 0.34 + Math.sin(state.time * 0.24) * 32;
    const r2 = w * 0.5;
    ctx.globalAlpha = t.aurora2A * auroraFade;
    drawSprite(t.aurora2, "softdisc", w2x - r2, w2y - r2 * 0.72, r2 * 2, r2 * 1.44);

    if (eco < 0.75) {
      const w3x = w * 0.32 + Math.sin(state.time * 0.14 + 2) * w * 0.15;
      const w3y = h * 0.28 + Math.cos(state.time * 0.2 + 1) * 28;
      const r3 = w * 0.42;
      ctx.globalAlpha = t.aurora3A * auroraFade;
      drawSprite(t.aurora3, "softdisc", w3x - r3, w3y - r3 * 0.72, r3 * 2, r3 * 1.44);
    }

    const mx = w * 0.82;
    const my = h * 0.16;
    ctx.globalAlpha = 0.32;
    drawSprite(t.moon, "softdisc", mx - 125, my - 125, 250, 250);

    ctx.save();
    ctx.globalCompositeOperation = "source-over";
    ctx.globalAlpha = 1;
    ctx.fillStyle = hexToRgba(t.moon, 0.85);
    ctx.beginPath();
    ctx.arc(mx, my, 18, 0, Math.PI * 2);
    ctx.fill();
    ctx.fillStyle = t.bgTop;
    ctx.beginPath();
    ctx.arc(mx - 7, my - 4, 16, 0, Math.PI * 2);
    ctx.fill();
    ctx.restore();
  }

  let rafId = 0;
  let destroyed = false;
  let frames = 0;
  let lastFpsTime = performance.now();
  let lastRenderTime = performance.now();

  function animate(now: number) {
    if (destroyed) return;
    rafId = requestAnimationFrame(animate);

    if (document.hidden || state.paused) {
      lastRenderTime = now;
      return;
    }

    const idleSec = (now - state.lastInteractAt) / 1000;
    let ecoTarget = 0;
    if (isWidget && state.clickThrough) {
      ecoTarget = 1.0;
    } else if (isWidget && idleSec > 25) {
      ecoTarget = 0.72;
    } else if (!isWidget && idleSec > 60) {
      ecoTarget = 0.42;
    }
    state.ecoLevel += (ecoTarget - state.ecoLevel) * 0.04;

    const minFrameInterval = isWidget
      ? (state.ecoLevel > 0.85 ? 32 : state.ecoLevel > 0.45 ? 25 : 0)
      : 0;
    if (minFrameInterval > 0 && now - lastRenderTime < minFrameInterval) {
      return;
    }

    const dt = Math.min(0.05, Math.max(0.004, (now - lastRenderTime) / 1000));
    const frameScale = dt * 60;
    lastRenderTime = now;

    frames++;
    if (now - lastFpsTime >= 500) {
      const fps = Math.round((frames * 1000) / (now - lastFpsTime));
      opts.onFpsUpdate?.(state.ecoLevel > 0.55 ? `${fps} FPS · 节能` : `${fps} FPS`);
      frames = 0;
      lastFpsTime = now;
    }

    state.time += dt;
    state.assembleTime += dt;

    if (!state.dragging) {
      state.rotY += (0.0056 * state.rotSpeed + state.dragVelY) * frameScale;
      state.dragVelY *= Math.pow(0.045, dt);
      if (Math.abs(state.dragVelY) < 0.00005) state.dragVelY = 0;

      if (Math.abs(state.dragVelX) > 0.00005) {
        state.targetTiltX = clamp(state.targetTiltX + state.dragVelX * frameScale, TILT_HARD_MIN, TILT_HARD_MAX);
        state.dragVelX *= Math.pow(0.025, dt);
      } else {
        state.dragVelX = 0;
      }

      const springLerp = 1 - Math.exp(-5.2 * dt);
      if (state.targetTiltX < TILT_SOFT_MIN) {
        state.targetTiltX += (TILT_SOFT_MIN - state.targetTiltX) * springLerp;
      } else if (state.targetTiltX > TILT_SOFT_MAX) {
        state.targetTiltX += (TILT_SOFT_MAX - state.targetTiltX) * springLerp;
      }
    }

    const tiltLerp = 1 - Math.exp(-7.5 * dt);
    const zoomLerp = 1 - Math.exp(-9.0 * dt);
    state.tiltX += (state.targetTiltX - state.tiltX) * tiltLerp;
    state.zoom += (state.targetZoom - state.zoom) * zoomLerp;

    const w = state.width;
    const h = state.height;
    const cx = w * 0.5;
    const cy = isWidget ? h * 0.52 : h * 0.5;
    const fov = Math.min(w, h) * (isWidget ? 1.15 : 1.04);
    const t = THEMES[state.theme];
    const eco = state.ecoLevel;

    drawDreamySky(w, h, t, eco);

    ctx.globalCompositeOperation = "lighter";
    if (!isWidget) {
      const starStep = eco > 0.35 ? 2 : 1;
      for (let i = 0; i < bgStars.length; i += starStep) {
        const s = bgStars[i];
        const a = 0.2 + 0.65 * (0.5 + 0.5 * Math.sin(state.time * s.speed + s.phase));
        ctx.globalAlpha = a;
        const sz = s.flare ? s.r * 5.2 : s.r * 2.2;
        drawSprite(s.flare ? "#ffffff" : "#eef6ff", s.flare ? "flare" : "glow", s.x - sz, s.y - sz, sz * 2, sz * 2);
      }

      if (eco < 0.35 && Math.random() < 0.0055 * frameScale) spawnComet();
      for (let i = comets.length - 1; i >= 0; i--) {
        const c = comets[i];
        c.x += c.vx * frameScale;
        c.y += c.vy * frameScale;
        c.life -= 0.015 * frameScale;
        if (c.life <= 0) {
          comets.splice(i, 1);
          continue;
        }
        for (let k = 0; k < 2 && wandTrail.length < 130; k++) {
          wandTrail.push({
            x: c.x + rand(-2, 2),
            y: c.y + rand(-2, 2),
            vx: -c.vx * 0.08 + rand(-0.25, 0.25),
            vy: -c.vy * 0.08 + rand(-0.25, 0.25),
            size: rand(3.5, 8.5),
            alpha: c.life * 0.7,
            color: c.color,
            type: "glow",
          });
        }
        ctx.globalAlpha = c.life;
        drawSprite("#ffffff", "flare", c.x - 14, c.y - 14, 28, 28);
      }

      const bokehStep = eco > 0.35 ? 2 : 1;
      for (let i = 0; i < bokehOrbs.length; i += bokehStep) {
        const b = bokehOrbs[i];
        b.x += b.vx * frameScale;
        b.y += b.vy * frameScale;
        if (b.y < -b.r) { b.y = h + b.r; b.x = rand(0, w); }
        if (b.x < -b.r) b.x = w + b.r;
        if (b.x > w + b.r) b.x = -b.r;
        ctx.globalAlpha = b.alpha * (0.72 + 0.28 * Math.sin(state.time * 0.85 + b.phase));
        drawSprite(b.color, "bokeh", b.x - b.r, b.y - b.r, b.r * 2, b.r * 2);
      }
    }

    const cosY = Math.cos(state.rotY);
    const sinY = Math.sin(state.rotY);
    const cosX = Math.cos(state.tiltX);
    const sinX = Math.sin(state.tiltX);

    if (!state.scattered) {
      if (isWidget) {
        const midProj = project(0, 32, 0, cosY, sinY, cosX, sinX, cx, cy, fov);
        if (midProj) {
          const shadeRx = 265 * midProj.scale;
          const shadeRy = 358 * midProj.scale;
          ctx.globalCompositeOperation = "source-over";
          ctx.globalAlpha = t.widgetShadeA || 0.44;
          drawSprite(t.widgetShade || "#060a1a", "softdisc", midProj.sx - shadeRx, midProj.sy - shadeRy, shadeRx * 2, shadeRy * 2);
          ctx.globalCompositeOperation = "lighter";
        }
      }

      const breathe = 1 + Math.sin(state.time * 1.1) * 0.06;
      const spineLayers = [
        { y: TOP_Y + 90, r: 105, a: 0.11 },
        { y: 10, r: 195, a: 0.14 },
        { y: BOT_Y - 75, r: 255, a: 0.13 },
      ];
      const widgetBoost = isWidget ? 1.3 : 1.0;
      for (let i = 0; i < spineLayers.length; i++) {
        if (eco > 0.8 && i === 0) continue;
        const layer = spineLayers[i];
        const pCore = project(0, layer.y, 0, cosY, sinY, cosX, sinX, cx, cy, fov);
        if (!pCore) continue;
        const r = layer.r * pCore.scale * breathe;
        ctx.globalAlpha = layer.a * widgetBoost * (1 - eco * 0.18);
        drawSprite(t.ring, "softdisc", pCore.sx - r, pCore.sy - r, r * 2, r * 2);
        ctx.globalAlpha = layer.a * 0.42 * (1 - eco * 0.25);
        drawSprite(t.mist, "softdisc", pCore.sx - r * 1.12, pCore.sy - r * 1.12, r * 2.24, r * 2.24);
      }

      const floorProj = project(0, FLOOR_Y, 0, cosY, sinY, cosX, sinX, cx, cy, fov);
      if (floorProj) {
        const perspY = clamp(0.16 + Math.abs(sinX) * 0.56, 0.16, 0.56);
        const basePulse = 0.96 + 0.04 * Math.sin(state.time * 1.4);
        const baseR = 305 * floorProj.scale * basePulse;
        ctx.globalAlpha = (isWidget ? 0.26 : 0.18) * (1 - eco * 0.2);
        drawSprite(t.ring, "softdisc", floorProj.sx - baseR, floorProj.sy - baseR * perspY, baseR * 2, baseR * 2 * perspY);

        const innerRingR = 162 * floorProj.scale * (0.98 + 0.02 * Math.sin(state.time * 1.8));
        ctx.globalAlpha = (isWidget ? 0.24 : 0.2) * (1 - eco * 0.25);
        drawSprite(t.ring, "ring", floorProj.sx - innerRingR, floorProj.sy - innerRingR * perspY, innerRingR * 2, innerRingR * 2 * perspY);

        if (eco < 0.85) {
          const outerRingR = 250 * floorProj.scale * (0.98 + 0.02 * Math.cos(state.time * 1.2));
          ctx.globalAlpha = (isWidget ? 0.17 : 0.14) * (1 - eco * 0.3);
          drawSprite(t.mist, "ring", floorProj.sx - outerRingR, floorProj.sy - outerRingR * perspY, outerRingR * 2, outerRingR * 2 * perspY);
        }

        const giftFade = Math.min(1, Math.max(0, (state.assembleTime - 0.35) * 0.9));
        if (giftFade > 0.01) {
          for (let g = 0; g < giftAnchors.length; g++) {
            if (eco > 0.85 && g % 2 === 1) continue;
            const ga = giftAnchors[g];
            const gProj = project(ga.x, ga.y, ga.z, cosY, sinY, cosX, sinX, cx, cy, fov);
            if (!gProj) continue;
            const gr = ga.r * gProj.scale;
            ctx.globalAlpha = 0.22 * giftFade * (1 - eco * 0.25);
            drawSprite(ga.color, "softdisc", gProj.sx - gr, gProj.sy - gr * perspY * 1.2, gr * 2, gr * 2 * perspY * 1.2);
          }
        }
      }
    }

    if (!isWidget && eco < 0.75) {
      const mistStep = eco > 0.3 ? 2 : 1;
      for (let i = 0; i < lakeMist.length; i += mistStep) {
        const m = lakeMist[i];
        m.angle += m.speed * frameScale;
        const proj = project(Math.cos(m.angle) * m.radius, m.y, Math.sin(m.angle) * m.radius, cosY, sinY, cosX, sinX, cx, cy, fov);
        if (!proj) continue;
        const sz = m.size * proj.scale;
        ctx.globalAlpha = m.alpha * (0.75 + 0.25 * Math.sin(state.time * 0.7 + m.phase)) * (state.scattered ? 0.35 : 1);
        drawSprite(t.mist, "bokeh", proj.sx - sz, proj.sy - sz * 0.42, sz * 2, sz * 0.84);
      }
    }

    const runeStep = eco > 0.7 ? 2 : 1;
    for (let i = 0; i < baseRunes.length; i += runeStep) {
      const rn = baseRunes[i];
      rn.angle += rn.speed * Math.max(0.35, state.rotSpeed) * frameScale;
      const proj = project(Math.cos(rn.angle) * rn.radius, FLOOR_Y - (rn.layer === 0 ? 3 : 0), Math.sin(rn.angle) * rn.radius, cosY, sinY, cosX, sinX, cx, cy, fov);
      if (!proj) continue;
      const pulse = 0.24 + 0.36 * (0.5 + 0.5 * Math.sin(state.time * 1.6 + rn.phase));
      const depthFade = clamp(1.18 - (proj.depth - proj.camZ) / 620, 0.38, 1.15);
      ctx.globalAlpha = (state.scattered ? pulse * 0.18 : pulse * depthFade) * (1 - eco * 0.25);
      const sz = rn.size * proj.scale;
      drawSprite(t.ring, "glow", proj.sx - sz, proj.sy - sz, sz * 2, sz * 2);
    }

    const rippleStep = eco > 0.65 ? 2 : 1;
    for (let i = 0; i < groundRipples.length; i += rippleStep) {
      const gp = groundRipples[i];
      gp.angle += gp.speed * Math.max(0.35, state.rotSpeed) * frameScale;
      const proj = project(Math.cos(gp.angle) * gp.radius, FLOOR_Y, Math.sin(gp.angle) * gp.radius, cosY, sinY, cosX, sinX, cx, cy, fov);
      if (!proj) continue;
      const a = (0.14 + 0.2 * Math.sin(state.time * 1.8 + gp.phase)) * Math.min(1, proj.scale);
      ctx.globalAlpha = (state.scattered ? a * 0.2 : a) * (1 - eco * 0.2);
      const sz = gp.size * proj.scale;
      drawSprite(t.ring, "glow", proj.sx - sz, proj.sy - sz, sz * 2, sz * 2);
    }

    renderList.length = 0;
    reflectionList.length = 0;
    const breathWaveY = 1 - ((state.time * 0.24) % 1.4);
    const waveS = state.assembleTime / STAIR_CLIMB_DUR;

    if (!state.scattered && waveS >= 0 && waveS <= 1.03) {
      const headS = Math.min(1, waveS);
      const emitCount = eco > 0.6 ? 4 : 8;
      for (let k = 0; k < emitCount; k++) {
        const stepPos = getStairPos(Math.max(0, headS - rand(0, 0.045)), rand(-0.26, 0.26), rand(-26, 26), rand(-8, 8));
        spiralSparkles.push({
          x: stepPos.x,
          y: stepPos.y,
          z: stepPos.z,
          vy: rand(-0.2, 0.15),
          size: rand(3.5, 7.8),
          alpha: rand(0.55, 0.9),
          color: pick(t.ribbon),
        });
      }
    }

    for (let idx = 0; idx < treeParticles.length; idx++) {
      const p = treeParticles[idx];
      if (eco > 0.65 && p.nonCore && (idx % 2 === 1)) continue;

      p.flightSpeed = 0;

      if (state.scattered) {
        p.visAlpha = 1;
        const orbit = 0.0045 * frameScale;
        const cosO = Math.cos(orbit);
        const sinO = Math.sin(orbit);
        const ox = p.sx * cosO - p.sz * sinO;
        const oz = p.sx * sinO + p.sz * cosO;
        p.sx = ox;
        p.sz = oz;

        const dx = p.sx - p.x;
        const dy = p.sy - p.y;
        const dz = p.sz - p.z;
        const distXZ = Math.hypot(dx, dz);
        const unwind = Math.min(0.06, distXZ * 0.00018) * frameScale;
        const easeStep = 1 - Math.pow(1 - p.ease, frameScale);
        p.x += dx * easeStep + dz * unwind;
        p.z += dz * easeStep - dx * unwind;
        p.y += dy * easeStep;
        p.flightSpeed = Math.min(1, distXZ / 260);
      } else if (!state.gatherFromNebula) {
        const sStart = Math.max(0, p.targetS - p.climbSpan);
        if (waveS < sStart) {
          p.visAlpha = 0;
          continue;
        } else if (waveS < p.targetS) {
          const climbU = (waveS - sStart) / Math.max(0.001, p.targetS - sStart);
          const curS = sStart + (p.targetS - sStart) * climbU;
          const pos = getStairPos(curS, p.stairOffA, p.stairOffR, p.stairOffY);
          p.x = pos.x;
          p.y = pos.y;
          p.z = pos.z;
          p.visAlpha = Math.min(1, climbU * 4.5);
          p.flightSpeed = 1;
        } else {
          const settleElapsed = state.assembleTime - p.targetS * STAIR_CLIMB_DUR;
          p.visAlpha = 1;
          if (settleElapsed < p.settleDur) {
            const u = settleElapsed / p.settleDur;
            const e = 1 - Math.pow(1 - u, 3);
            const exitPos = getStairPos(p.targetS, p.stairOffA, p.stairOffR, p.stairOffY);
            p.x = exitPos.x + (p.tx - exitPos.x) * e;
            p.y = exitPos.y + (p.ty - exitPos.y) * e;
            p.z = exitPos.z + (p.tz - exitPos.z) * e;
            p.flightSpeed = 1 - e;
          } else {
            p.x = p.tx;
            p.y = p.ty;
            p.z = p.tz;
          }
        }
      } else {
        p.visAlpha = 1;
        const sJoin = Math.max(0, p.targetS - p.climbSpan * 1.15);
        const sPull = Math.max(0, sJoin - 0.22);

        if (waveS < sPull) {
          const preOrbit = 0.006 * frameScale;
          const cosP = Math.cos(preOrbit);
          const sinP = Math.sin(preOrbit);
          const nx = p.gStartX * cosP - p.gStartZ * sinP;
          const nz = p.gStartX * sinP + p.gStartZ * cosP;
          p.gStartX = nx;
          p.gStartZ = nz;
          p.x = nx;
          p.y = p.gStartY;
          p.z = nz;
        } else if (waveS < p.targetS) {
          const joinU = Math.min(1, (waveS - sPull) / Math.max(0.06, sJoin - sPull + 0.14));
          const eJoin = 1 - Math.pow(1 - joinU, 2.5);
          const curS = Math.min(p.targetS, Math.max(sJoin, waveS));
          const stairPos = getStairPos(curS, p.stairOffA, p.stairOffR, p.stairOffY);
          p.x = p.gStartX + (stairPos.x - p.gStartX) * eJoin;
          p.y = p.gStartY + (stairPos.y - p.gStartY) * eJoin;
          p.z = p.gStartZ + (stairPos.z - p.gStartZ) * eJoin;
          p.flightSpeed = Math.sin(joinU * Math.PI * 0.5);
        } else {
          const settleElapsed = state.assembleTime - p.targetS * STAIR_CLIMB_DUR;
          if (settleElapsed < p.settleDur) {
            const u = settleElapsed / p.settleDur;
            const e = 1 - Math.pow(1 - u, 3);
            const exitPos = getStairPos(p.targetS, p.stairOffA, p.stairOffR, p.stairOffY);
            p.x = exitPos.x + (p.tx - exitPos.x) * e;
            p.y = exitPos.y + (p.ty - exitPos.y) * e;
            p.z = exitPos.z + (p.tz - exitPos.z) * e;
            p.flightSpeed = 1 - e;
          } else {
            p.x = p.tx;
            p.y = p.ty;
            p.z = p.tz;
          }
        }
      }

      const driftBase =
        p.kind === "gift" || p.kind === "giftRibbon" ? 0.35 :
        p.kind === "snowcluster" ? 3.2 :
        1.45;
      const drift = state.scattered ? 15 : driftBase * (1 - p.flightSpeed);
      const px = p.x + Math.sin(state.time * (p.kind === "snowcluster" ? 0.65 : 1.05) + p.phase) * drift;
      const py = p.y + Math.cos(state.time * (p.kind === "snowcluster" ? 0.52 : 0.85) + p.phase) * drift * 0.6;
      const pz = p.z;

      if (!projectInto(px, py, pz, cosY, sinY, cosX, sinX, cx, cy, fov, _proj)) continue;
      p._sx = _proj.sx;
      p._sy = _proj.sy;
      p._scale = _proj.scale;
      p._depth = _proj.depth;
      p._camZ = _proj.camZ;
      renderList.push(p);

      if (!state.scattered && eco < 0.5 && p.reflect && p.flightSpeed < 0.35) {
        const mirrorY = FLOOR_Y + (FLOOR_Y - py) * 0.44;
        const rippleX = px + Math.sin(state.time * 2.4 + py * 0.04) * 4.0;
        if (projectInto(rippleX, mirrorY, pz, cosY, sinY, cosX, sinX, cx, cy, fov, _proj)) {
          p._rsx = _proj.sx;
          p._rsy = _proj.sy;
          p._rscale = _proj.scale;
          reflectionList.push(p);
        }
      }
    }

    for (let i = 0; i < reflectionList.length; i++) {
      const p = reflectionList[i];
      const sz = p.size * p._rscale * 1.25;
      ctx.globalAlpha = 0.16 * Math.min(1, p._rscale);
      drawSprite(p.color, "bokeh", p._rsx - sz, p._rsy - sz * 0.52, sz * 2, sz * 1.04);
    }

    for (let i = spiralSparkles.length - 1; i >= 0; i--) {
      const spk = spiralSparkles[i];
      spk.y += spk.vy * frameScale;
      spk.alpha -= 0.022 * frameScale;
      if (spk.alpha <= 0) {
        spiralSparkles.splice(i, 1);
        continue;
      }
      const proj = project(spk.x, spk.y, spk.z, cosY, sinY, cosX, sinX, cx, cy, fov);
      if (!proj) continue;
      const sz = spk.size * proj.scale;
      ctx.globalAlpha = spk.alpha * Math.min(1, proj.scale);
      drawSprite(spk.color, "glow", proj.sx - sz, proj.sy - sz, sz * 2, sz * 2);
    }

    renderList.sort((a, b) => b._depth - a._depth);

    const flowSpeed = 0.34 * Math.max(0.45, state.rotSpeed);

    for (let i = 0; i < renderList.length; i++) {
      const p = renderList[i];
      const sx = p._sx;
      const sy = p._sy;
      const scale = p._scale;
      const depth = p._depth;
      const camZ = p._camZ;

      const waveDist = Math.abs(p.hNorm - breathWaveY);
      const auroraBoost = waveDist < 0.16 ? 1 + (1 - waveDist / 0.16) * 0.38 : 1;

      const depthNorm = (depth - camZ) / 260;
      const isNear = depthNorm < -0.25;
      const isFar = depthNorm > 0.35;
      const depthFreqScale = isNear ? 0.78 : isFar ? 0.62 : 1.04;
      const depthSizeScale = isNear ? 1 + Math.min(0.28, (-depthNorm - 0.25) * 0.26) : isFar ? Math.max(0.76, 1 - (depthNorm - 0.35) * 0.18) : 1.0;
      const depthAlphaScale = isFar ? Math.max(0.56, 1 - (depthNorm - 0.35) * 0.34) : isNear ? 1.06 : 1.0;

      let ribbonBoost = 1;
      let ribbonAlphaMul = 1;
      let ribbonHeadFlare = false;
      if (p.kind === "ribbon") {
        let maxPulse = 0;
        const basePhase = (state.time * flowSpeed + (p.strand ?? 0) * 0.3333) % 1;
        const rT = p.ribbonT ?? 0;
        for (let k = 0; k < 2; k++) {
          const head = (basePhase + k * 0.5) % 1;
          const behind = (head - rT + 1) % 1;
          let pulse = 0;
          if (behind < 0.16) {
            pulse = Math.pow(1 - behind / 0.16, 2.15);
          } else if (behind > 0.965) {
            pulse = (behind - 0.965) / 0.035;
          }
          if (pulse > maxPulse) maxPulse = pulse;
        }
        ribbonBoost = 0.82 + maxPulse * 0.72;
        ribbonAlphaMul = 0.48 + maxPulse * 0.68;
        ribbonHeadFlare = maxPulse > 0.86 && !isFar;
      }

      const twinkle = 0.6 + 0.4 * Math.sin(state.time * p.twinkle * depthFreqScale + p.phase);
      const focusOffset = Math.abs(depth - camZ) / 280;
      const isFrontFacing = depth < camZ - 35;
      const isSoftBokeh = !p.flare && p.kind !== "snowcluster" && focusOffset > 0.74 && (p.kind === "ornament" || p.kind === "leaf");
      const dofExpand = isSoftBokeh ? 1 + (focusOffset - 0.74) * 0.68 : 1;

      const tipDamp = (p.kind === "star" || p.kind === "gift" || p.kind === "giftRibbon")
        ? 1
        : (0.44 + 0.56 * Math.min(1, p.hNorm / 0.28));
      const tipSizeScale = p.kind === "ribbon" ? (0.64 + 0.36 * Math.min(1, p.hNorm / 0.3)) : 1;

      const specularFlare = ribbonHeadFlare || (isFrontFacing && twinkle > 0.93 && p.kind === "ornament");
      const sz = Math.max(
        1.5,
        p.size * scale * depthSizeScale * ribbonBoost * auroraBoost * dofExpand * tipSizeScale * (specularFlare ? 1.24 : 1),
      );

      let spriteType: SpriteType = "glow";
      if (p.kind === "snowcluster") spriteType = "snowflake";
      else if (p.flare || specularFlare) spriteType = "flare";
      else if (isSoftBokeh) spriteType = "bokeh";

      const baseAlpha =
        p.kind === "star" ? 0.46 :
        p.kind === "snowcluster" ? 0.74 :
        p.kind === "gift" ? 0.76 :
        p.kind === "giftRibbon" ? 0.92 :
        isSoftBokeh ? 0.56 :
        p.kind === "leaf" ? 0.78 :
        0.88;

      ctx.globalAlpha = Math.min(
        1,
        twinkle * baseAlpha * ribbonAlphaMul * depthAlphaScale * tipDamp * (auroraBoost > 1 ? 1.08 : 1) * p.visAlpha,
      );
      drawSprite(ribbonHeadFlare ? "#ffffff" : p.color, spriteType, sx - sz, sy - sz, sz * 2, sz * 2);
    }

    if (!state.scattered) {
      const veilFade = Math.min(1, Math.max(0, (state.assembleTime - 0.8) * 0.6));
      const haloStep = eco > 0.75 ? 3 : eco > 0.35 ? 2 : 1;
      for (let i = 0; i < haloParticles.length; i += haloStep) {
        const hp = haloParticles[i];
        hp.angle += hp.speed * Math.max(0.4, state.rotSpeed) * frameScale;
        const proj = project(
          Math.cos(hp.angle) * hp.r,
          hp.y + Math.sin(state.time * 0.8 + hp.phase) * hp.bobAmp,
          Math.sin(hp.angle) * hp.r,
          cosY, sinY, cosX, sinX, cx, cy, fov,
        );
        if (!proj) continue;
        const tw = 0.25 + 0.55 * (0.5 + 0.5 * Math.sin(state.time * hp.twinkle + hp.phase));
        const sz = hp.size * proj.scale;
        ctx.globalAlpha = tw * 0.52 * veilFade;
        drawSprite(hp.color, "glow", proj.sx - sz, proj.sy - sz, sz * 2, sz * 2);
      }
    }

    if (!state.scattered && state.assembleTime > STAIR_CLIMB_DUR - 0.15) {
      const starProj = project(0, TOP_Y - 22, 0, cosY, sinY, cosX, sinX, cx, cy, fov);
      if (starProj) {
        const fadeIn = Math.min(1, (state.assembleTime - (STAIR_CLIMB_DUR - 0.15)) * 1.1);
        const pulse = 1 + Math.sin(state.time * 2.4) * 0.1;
        const haloSz = 46 * starProj.scale * pulse;

        ctx.save();
        ctx.translate(starProj.sx, starProj.sy);

        ctx.globalAlpha = 0.14 * fadeIn;
        drawSprite(t.star[2], "bokeh", -haloSz * 0.68, -haloSz * 0.68, haloSz * 1.36, haloSz * 1.36);

        ctx.rotate(Math.sin(state.time * 0.45) * 0.08);
        ctx.globalAlpha = 0.36 * fadeIn;
        drawSprite(t.star[1], "flare", -haloSz, -haloSz, haloSz * 2, haloSz * 2);

        ctx.rotate(Math.PI / 4 + Math.cos(state.time * 0.6) * 0.12);
        ctx.globalAlpha = 0.18 * fadeIn;
        drawSprite(t.star[1], "flare", -haloSz * 0.62, -haloSz * 0.62, haloSz * 1.24, haloSz * 1.24);
        ctx.restore();

        if (eco < 0.7 && Math.random() < (isWidget ? 0.16 : 0.26) * frameScale) {
          spiralSparkles.push({
            x: rand(-16, 16),
            y: TOP_Y - 14 + rand(-6, 6),
            z: rand(-16, 16),
            vy: rand(0.35, 0.95),
            size: rand(2.4, 5.2),
            alpha: rand(0.45, 0.78),
            color: pick(t.star),
          });
        }
      }
    }

    const ffStep = eco > 0.75 ? 3 : eco > 0.35 ? 2 : 1;
    for (let i = 0; i < fireflies.length; i += ffStep) {
      const f = fireflies[i];
      f.y += f.vy * frameScale;
      f.angle += f.vr * frameScale;
      if (f.y < TOP_Y - 75) {
        f.y = FLOOR_Y;
        f.radius = rand(70, BASE_R + 150);
      }
      const proj = project(Math.cos(f.angle) * f.radius, f.y, Math.sin(f.angle) * f.radius, cosY, sinY, cosX, sinX, cx, cy, fov);
      if (!proj) continue;
      const a = 0.24 + 0.6 * (0.5 + 0.5 * Math.sin(state.time * f.twinkle + f.phase));
      const sz = f.size * proj.scale;
      ctx.globalAlpha = a;
      drawSprite(t.firefly, "glow", proj.sx - sz, proj.sy - sz, sz * 2, sz * 2);
    }

    const snowStep = eco > 0.75 ? 3 : eco > 0.35 ? 2 : 1;
    for (let i = 0; i < snowParticles.length; i += snowStep) {
      const s = snowParticles[i];
      s.y += s.vy * frameScale;
      s.x += (s.vx + Math.sin(state.time * s.sway + s.phase) * 0.45) * frameScale;
      if (s.y > h + 20) { s.y = -20; s.x = rand(0, w); }
      if (s.x < -20) s.x = w + 20;
      if (s.x > w + 20) s.x = -20;
      ctx.globalAlpha = s.alpha;
      const sz = s.isBokeh ? s.r * 2.4 : s.isFlake ? s.r * 2.7 : s.r * 2.1;
      drawSprite(
        s.isBokeh ? "#e0f2fe" : "#ffffff",
        s.isBokeh ? "bokeh" : s.isFlake ? "snowflake" : "glow",
        s.x - sz, s.y - sz, sz * 2, sz * 2,
      );
    }

    for (let i = wandTrail.length - 1; i >= 0; i--) {
      const wt = wandTrail[i];
      wt.x += wt.vx * frameScale;
      wt.y += wt.vy * frameScale;
      wt.alpha -= 0.022 * frameScale;
      if (wt.alpha <= 0) {
        wandTrail.splice(i, 1);
        continue;
      }
      ctx.globalAlpha = wt.alpha;
      drawSprite(wt.color, wt.type, wt.x - wt.size, wt.y - wt.size, wt.size * 2, wt.size * 2);
    }

    for (let i = burstDust.length - 1; i >= 0; i--) {
      const b = burstDust[i];
      b.x += b.vx * frameScale;
      b.y += b.vy * frameScale;
      b.vy += 0.025 * frameScale;
      const drag = Math.pow(0.985, frameScale);
      b.vx *= drag;
      b.vy *= drag;
      b.alpha -= b.decay * frameScale;
      if (b.alpha <= 0) {
        burstDust.splice(i, 1);
        continue;
      }
      ctx.globalAlpha = b.alpha;
      drawSprite(b.color, b.type, b.x - b.size, b.y - b.size, b.size * 2, b.size * 2);
    }

    ctx.globalAlpha = 1;
  }

  // ---- 交互事件（惯性、俯仰弹簧限位、均匀缩放、双击复位） ----
  let downX = 0;
  let downY = 0;

  function applySoftTiltDelta(dy: number) {
    let factor = 1.0;
    if (state.targetTiltX < TILT_SOFT_MIN && dy < 0) {
      const over = (TILT_SOFT_MIN - state.targetTiltX) / (TILT_SOFT_MIN - TILT_HARD_MIN);
      factor = Math.max(0.12, 1 - over * 0.85);
    } else if (state.targetTiltX > TILT_SOFT_MAX && dy > 0) {
      const over = (state.targetTiltX - TILT_SOFT_MAX) / (TILT_HARD_MAX - TILT_SOFT_MAX);
      factor = Math.max(0.12, 1 - over * 0.85);
    }
    const deltaTilt = dy * 0.0038 * factor;
    state.targetTiltX = clamp(state.targetTiltX + deltaTilt, TILT_HARD_MIN, TILT_HARD_MAX);
    state.dragVelX = state.dragVelX * 0.6 + deltaTilt * 0.25;
  }

  const onMouseDown = (e: MouseEvent) => {
    markInteraction();
    state.dragging = true;
    state.lastX = downX = e.clientX;
    state.lastY = downY = e.clientY;
    state.dragVelY = 0;
    state.dragVelX = 0;
  };

  const onMouseMove = (e: MouseEvent) => {
    markInteraction();
    if (state.dragging) {
      const dx = e.clientX - state.lastX;
      const dy = e.clientY - state.lastY;
      state.lastX = e.clientX;
      state.lastY = e.clientY;
      state.rotY += dx * 0.0062;
      state.dragVelY = clamp(state.dragVelY * 0.55 + dx * 0.0024 * 0.45, -0.095, 0.095);
      applySoftTiltDelta(dy);
    } else if (wandTrail.length < 130 && Math.random() < (isWidget ? 0.32 : 0.5)) {
      const t = THEMES[state.theme];
      wandTrail.push({
        x: e.clientX + rand(-4, 4),
        y: e.clientY + rand(-4, 4),
        vx: rand(-0.35, 0.35),
        vy: rand(-0.65, 0.18),
        size: rand(4.5, 11),
        alpha: 0.76,
        color: pick(t.ribbon),
        type: Math.random() < 0.24 ? "flare" : "glow",
      });
    }
  };

  const onMouseUp = (e: MouseEvent) => {
    if (state.dragging && Math.hypot(e.clientX - downX, e.clientY - downY) < 6) {
      spawnSoftBloom(e.clientX, e.clientY);
    }
    state.dragging = false;
  };

  const onDblClick = () => {
    controller.resetView(false);
  };

  const onWheel = (e: WheelEvent) => {
    e.preventDefault();
    markInteraction();
    const prev = state.targetZoom;
    const factor = Math.exp(-e.deltaY * 0.00085);
    const next = clamp(prev * factor, ZOOM_MIN, ZOOM_MAX);
    state.targetZoom = next;
    scheduleZoomSync();

    const now = performance.now();
    if (now - state.lastLimitToastAt > 1200) {
      if (next <= ZOOM_MIN + 0.001 && e.deltaY > 0) {
        state.lastLimitToastAt = now;
        opts.onToast?.(`已达最小缩放 (${Math.round(ZOOM_MIN * 100)}%)`);
      } else if (next >= ZOOM_MAX - 0.001 && e.deltaY < 0) {
        state.lastLimitToastAt = now;
        opts.onToast?.(`已达最大缩放 (${Math.round(ZOOM_MAX * 100)}%)`);
      }
    }
  };

  const onTouchStart = (e: TouchEvent) => {
    markInteraction();
    if (e.touches.length === 1) {
      state.dragging = true;
      state.lastX = downX = e.touches[0].clientX;
      state.lastY = downY = e.touches[0].clientY;
      state.dragVelY = 0;
      state.dragVelX = 0;
    }
  };

  const onTouchMove = (e: TouchEvent) => {
    markInteraction();
    if (!state.dragging || e.touches.length !== 1) return;
    const dx = e.touches[0].clientX - state.lastX;
    const dy = e.touches[0].clientY - state.lastY;
    state.lastX = e.touches[0].clientX;
    state.lastY = e.touches[0].clientY;
    state.rotY += dx * 0.0066;
    state.dragVelY = clamp(state.dragVelY * 0.55 + dx * 0.0024 * 0.45, -0.095, 0.095);
    applySoftTiltDelta(dy);
  };

  const onTouchEnd = () => {
    state.dragging = false;
  };

  let resizeRebuildTimer: number | null = null;
  const onResize = () => {
    resize();
    initBackground();
    initSnow();
    if (Math.abs(state.budgetScale - activeBudgetScale) >= 0.14) {
      if (resizeRebuildTimer !== null) window.clearTimeout(resizeRebuildTimer);
      resizeRebuildTimer = window.setTimeout(() => {
        createTree(false);
        state.assembleTime = STAIR_CLIMB_DUR + 1.0;
        for (const p of treeParticles) {
          p.x = p.tx;
          p.y = p.ty;
          p.z = p.tz;
          p.visAlpha = 1;
        }
      }, 220);
    }
  };

  canvas.addEventListener("mousedown", onMouseDown);
  window.addEventListener("mousemove", onMouseMove);
  window.addEventListener("mouseup", onMouseUp);
  canvas.addEventListener("dblclick", onDblClick);
  canvas.addEventListener("wheel", onWheel, { passive: false });
  canvas.addEventListener("touchstart", onTouchStart, { passive: true });
  canvas.addEventListener("touchmove", onTouchMove, { passive: true });
  canvas.addEventListener("touchend", onTouchEnd);
  window.addEventListener("resize", onResize);
  window.addEventListener("pointerdown", unlockAudioOnGesture, { passive: true });
  window.addEventListener("keydown", unlockAudioOnGesture, { passive: true });

  const controller: TreeSceneController = {
    setTheme(theme: ThemeKey, notify = false) {
      if (!THEMES[theme]) return;
      markInteraction();
      state.theme = theme;
      applyTheme();
      opts.onThemeChange?.(theme);
      if (notify) {
        opts.onToast?.(`氛围切换：${THEMES[theme].label}`);
      }
    },
    cycleTheme(notify = true) {
      const idx = THEME_ORDER.indexOf(state.theme);
      const next = THEME_ORDER[(idx + 1) % THEME_ORDER.length];
      controller.setTheme(next, notify);
    },
    replay(fromCurrent?: boolean) {
      markInteraction();
      const useNebula = typeof fromCurrent === "boolean" ? fromCurrent : state.scattered;
      prepareSpiralGather(useNebula, true);
    },
    setScattered(scattered: boolean) {
      markInteraction();
      state.scattered = scattered;
      opts.onScatterChange?.(scattered);
    },
    setRotSpeed(speed: number) {
      markInteraction();
      state.rotSpeed = speed;
    },
    setSnowCount(count: number) {
      markInteraction();
      state.snowCount = count;
      initSnow();
    },
    togglePause() {
      markInteraction();
      state.paused = !state.paused;
      opts.onPauseChange?.(state.paused);
      opts.onToast?.(state.paused ? "动画已暂停" : "动画已继续");
      return state.paused;
    },
    toggleMusic() {
      markInteraction();
      const ctxAudio = ensureAudioCtx();
      if (!ctxAudio) return false;
      if (ctxAudio.state === "suspended") ctxAudio.resume().catch(() => {});
      musicOn = !musicOn;
      opts.onMusicChange?.(musicOn);
      if (musicOn) scheduleNextNote();
      else if (musicTimer !== null) window.clearTimeout(musicTimer);
      return musicOn;
    },
    toggleSfx() {
      markInteraction();
      sfxOn = !sfxOn;
      if (!sfxOn) stopAssembleSfx();
      opts.onSfxChange?.(sfxOn);
      opts.onToast?.(sfxOn ? "粒子汇聚音效：已开启" : "粒子汇聚音效：已静音");
      return sfxOn;
    },
    resetView(silent = false) {
      markInteraction();
      state.targetTiltX = DEFAULT_TILT_X;
      state.targetZoom = DEFAULT_ZOOM;
      state.dragVelY = 0;
      state.dragVelX = 0;
      scheduleZoomSync();
      if (!silent) {
        opts.onToast?.("视角与缩放已复位");
      }
    },
    setClickThrough(enabled: boolean) {
      state.clickThrough = enabled;
      if (!enabled) markInteraction();
    },
    setZoom(zoom: number, immediate = false) {
      if (!zoom || zoom <= 0) return;
      const z = clamp(zoom, ZOOM_MIN, ZOOM_MAX);
      state.targetZoom = z;
      if (immediate) state.zoom = z;
    },
    destroy() {
      if (destroyed) return;
      destroyed = true;
      cancelAnimationFrame(rafId);
      stopAssembleSfx();
      if (musicTimer !== null) window.clearTimeout(musicTimer);
      if (resizeRebuildTimer !== null) window.clearTimeout(resizeRebuildTimer);
      if (state.zoomNotifyTimer !== null) window.clearTimeout(state.zoomNotifyTimer);

      canvas.removeEventListener("mousedown", onMouseDown);
      window.removeEventListener("mousemove", onMouseMove);
      window.removeEventListener("mouseup", onMouseUp);
      canvas.removeEventListener("dblclick", onDblClick);
      canvas.removeEventListener("wheel", onWheel);
      canvas.removeEventListener("touchstart", onTouchStart);
      canvas.removeEventListener("touchmove", onTouchMove);
      canvas.removeEventListener("touchend", onTouchEnd);
      window.removeEventListener("resize", onResize);
      window.removeEventListener("pointerdown", unlockAudioOnGesture);
      window.removeEventListener("keydown", unlockAudioOnGesture);

      resetAtlas();
      atlasCanvas.width = 0;
      atlasCanvas.height = 0;
      canvas.width = 0;
      canvas.height = 0;
      skyGradCache = { key: "", grad: null };
      swirlNoiseBuffer = null;
      if (audioCtx && audioCtx.state !== "closed") {
        audioCtx.close().catch(() => {});
      }
    },
  };

  resize();
  initBackground();
  createTree(true);
  initSnow();
  rafId = requestAnimationFrame(animate);

  return controller;
}
