import { AppController, events } from "./mygo";
import { mountChristmasTree } from "./tree-scene";

const shell = document.getElementById("widget-shell") as HTMLDivElement;
const canvas = document.getElementById("canvas") as HTMLCanvasElement;
const btnTheme = document.getElementById("btn-theme") as HTMLButtonElement;
const btnReplay = document.getElementById("btn-replay") as HTMLButtonElement;
const btnScale = document.getElementById("btn-scale") as HTMLButtonElement;
const btnGhost = document.getElementById("btn-ghost") as HTMLButtonElement;
const btnUnghost = document.getElementById("btn-unghost") as HTMLButtonElement;
const btnExpand = document.getElementById("btn-expand") as HTMLButtonElement;
const widgetToast = document.getElementById("widget-toast") as HTMLDivElement;
const widgetToastText = document.getElementById("widget-toast-text") as HTMLSpanElement;

const SCALE_PRESETS = [0.85, 1.0, 1.25];

let currentGhost = false;
let currentWidgetScale = 1.0;
let toastTimer: number | null = null;
let pulseTimer: number | null = null;
let initialized = false;

function triggerPulse(tone: "gold" | "cyan") {
  shell.classList.remove("pulse-gold", "pulse-cyan");
  void shell.offsetWidth;
  shell.classList.add(tone === "cyan" ? "pulse-cyan" : "pulse-gold");
  if (pulseTimer !== null) {
    window.clearTimeout(pulseTimer);
  }
  pulseTimer = window.setTimeout(() => {
    shell.classList.remove("pulse-gold", "pulse-cyan");
  }, 560);
}

function showToast(text: string, tone: "gold" | "cyan" = "gold") {
  widgetToastText.textContent = text;
  widgetToast.classList.toggle("is-cyan", tone === "cyan");
  widgetToast.classList.add("show");
  if (toastTimer !== null) {
    window.clearTimeout(toastTimer);
  }
  toastTimer = window.setTimeout(() => {
    widgetToast.classList.remove("show");
  }, 1750);
}

const scene = mountChristmasTree({
  canvas,
  isWidget: true,
  onToast: (text) => showToast(text, "gold"),
  onZoomChange: (zoom) => {
    void AppController.setTreeZoom(zoom);
  },
});

function applyScaleBadge(scale: number, notify = false) {
  if (!scale || scale <= 0) return;
  const changed = Math.abs(scale - currentWidgetScale) > 0.02;
  currentWidgetScale = scale;
  const pct = Math.round(scale * 100);
  btnScale.textContent = `${pct}%`;
  if (notify && changed) {
    showToast(`挂件尺寸：${pct}%`, "gold");
    triggerPulse("gold");
  }
}

function applyGhost(enabled: boolean, notify = false) {
  const changed = currentGhost !== enabled;
  currentGhost = enabled;
  document.body.classList.toggle("is-ghost", enabled);
  scene.setClickThrough(enabled);
  if (notify && changed) {
    if (enabled) {
      showToast("穿透已开启 · 节能中 (Alt+Shift+T 取消)", "cyan");
      triggerPulse("cyan");
    } else {
      showToast("已恢复挂件交互", "gold");
      triggerPulse("gold");
    }
  }
}

btnTheme.addEventListener("click", () => {
  scene.cycleTheme(true);
});

btnReplay.addEventListener("click", () => {
  scene.replay(false);
  showToast("重播螺旋星尘汇聚", "gold");
});

btnScale.addEventListener("click", () => {
  let nextIdx = 0;
  for (let i = 0; i < SCALE_PRESETS.length; i++) {
    if (SCALE_PRESETS[i] > currentWidgetScale + 0.03) {
      nextIdx = i;
      break;
    }
  }
  const nextScale = SCALE_PRESETS[nextIdx];
  applyScaleBadge(nextScale, true);
  void AppController.setWidgetScale(nextScale);
});

btnGhost.addEventListener("click", () => {
  applyGhost(true, true);
  void AppController.setClickThrough(true);
});

btnUnghost.addEventListener("click", () => {
  applyGhost(false, true);
  void AppController.setClickThrough(false);
});

btnExpand.addEventListener("click", () => {
  void AppController.showMain();
});

window.addEventListener("keydown", (e) => {
  if (e.key === "c" || e.key === "C") {
    scene.cycleTheme(true);
  } else if (e.key === "r" || e.key === "R") {
    scene.replay(false);
    showToast("重播螺旋星尘汇聚", "gold");
  } else if (e.key === "s" || e.key === "S") {
    scene.toggleSfx();
  } else if (e.key === "0") {
    scene.resetView(false);
  }
});

events.appState.on((st) => {
  if (typeof st?.treeZoom === "number" && st.treeZoom > 0) {
    scene.setZoom(st.treeZoom, false);
  }
  if (typeof st?.clickThrough === "boolean") {
    applyGhost(st.clickThrough, initialized);
  }
  if (typeof st?.widgetScale === "number" && st.widgetScale > 0) {
    applyScaleBadge(st.widgetScale, initialized);
  }
});

void AppController.getState().then((st) => {
  if (typeof st?.treeZoom === "number" && st.treeZoom > 0) {
    scene.setZoom(st.treeZoom, true);
  }
  if (typeof st?.clickThrough === "boolean") {
    applyGhost(st.clickThrough, false);
  }
  if (typeof st?.widgetScale === "number" && st.widgetScale > 0) {
    applyScaleBadge(st.widgetScale, false);
  }
  initialized = true;
});

window.addEventListener("pagehide", () => {
  scene.destroy();
});
