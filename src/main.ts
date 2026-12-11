import { AppController, events } from "./mygo";
import { mountChristmasTree, type ThemeKey } from "./tree-scene";

const canvas = document.getElementById("canvas") as HTMLCanvasElement;
const btnPin = document.getElementById("btn-pin") as HTMLButtonElement;
const sfxBtn = document.getElementById("sfxBtn") as HTMLButtonElement;
const musicBtn = document.getElementById("musicBtn") as HTMLButtonElement;
const toggleUiBtn = document.getElementById("toggleUiBtn") as HTMLButtonElement;
const hud = document.getElementById("hud") as HTMLDivElement;
const fpsBadge = document.getElementById("fpsBadge") as HTMLDivElement;
const gatherBtn = document.getElementById("gatherBtn") as HTMLButtonElement;
const scatterBtn = document.getElementById("scatterBtn") as HTMLButtonElement;
const speedSlider = document.getElementById("speedSlider") as HTMLInputElement;
const speedVal = document.getElementById("speedVal") as HTMLSpanElement;
const snowSlider = document.getElementById("snowSlider") as HTMLInputElement;
const snowVal = document.getElementById("snowVal") as HTMLSpanElement;
const pauseBtn = document.getElementById("pauseBtn") as HTMLButtonElement;
const fullBtn = document.getElementById("fullBtn") as HTMLButtonElement;
const statusToast = document.getElementById("status-toast") as HTMLDivElement;
const statusToastText = document.getElementById("status-toast-text") as HTMLSpanElement;

let toastTimer: number | null = null;

function showToast(text: string) {
  statusToastText.textContent = text;
  statusToast.classList.add("show");
  if (toastTimer !== null) {
    window.clearTimeout(toastTimer);
  }
  toastTimer = window.setTimeout(() => {
    statusToast.classList.remove("show");
  }, 1700);
}

const scene = mountChristmasTree({
  canvas,
  isWidget: false,
  onToast: showToast,
  onZoomChange: (zoom) => {
    void AppController.setTreeZoom(zoom);
  },
  onFpsUpdate: (label) => {
    fpsBadge.textContent = label;
  },
  onThemeChange: (theme) => {
    document.querySelectorAll<HTMLElement>("#paletteRow .swatch").forEach((s) => {
      s.classList.toggle("active", s.dataset.theme === theme);
    });
  },
  onPauseChange: (paused) => {
    pauseBtn.textContent = paused ? "继续 (Space)" : "暂停 (Space)";
    pauseBtn.classList.toggle("active", paused);
  },
  onMusicChange: (on) => {
    musicBtn.classList.toggle("active", on);
    musicBtn.textContent = on ? "♪ 八音盒：开" : "♪ 八音盒：关";
  },
  onSfxChange: (on) => {
    sfxBtn.classList.toggle("active", on);
    sfxBtn.textContent = on ? "✦ 汇聚音效：开" : "✦ 汇聚音效：关";
  },
  onScatterChange: (scattered) => {
    scatterBtn.classList.toggle("active", scattered);
    gatherBtn.classList.toggle("active", !scattered);
  },
});

function toggleHud() {
  hud.classList.toggle("hidden");
  toggleUiBtn.textContent = hud.classList.contains("hidden") ? "显示面板 (H)" : "隐藏面板 (H)";
}

function toggleFullscreen() {
  if (!document.fullscreenElement) {
    void document.documentElement.requestFullscreen?.();
  } else {
    void document.exitFullscreen?.();
  }
}

btnPin.addEventListener("click", () => {
  void AppController.pinToDesktop();
});
sfxBtn.addEventListener("click", () => scene.toggleSfx());
musicBtn.addEventListener("click", () => scene.toggleMusic());
toggleUiBtn.addEventListener("click", toggleHud);
gatherBtn.addEventListener("click", () => scene.replay());
scatterBtn.addEventListener("click", () => scene.setScattered(true));
pauseBtn.addEventListener("click", () => scene.togglePause());
fullBtn.addEventListener("click", toggleFullscreen);

document.querySelectorAll<HTMLElement>("#paletteRow .swatch").forEach((sw) => {
  sw.addEventListener("click", () => {
    const theme = sw.dataset.theme as ThemeKey | undefined;
    if (theme) scene.setTheme(theme, false);
  });
});

speedSlider.addEventListener("input", () => {
  const v = parseFloat(speedSlider.value);
  speedVal.textContent = `${v.toFixed(1)}x`;
  scene.setRotSpeed(v);
});

snowSlider.addEventListener("input", () => {
  const v = parseInt(snowSlider.value, 10);
  snowVal.textContent = String(v);
  scene.setSnowCount(v);
});

window.addEventListener("keydown", (e) => {
  if (e.code === "Space") {
    e.preventDefault();
    scene.togglePause();
  } else if (e.key === "h" || e.key === "H") {
    toggleHud();
  } else if (e.key === "f" || e.key === "F") {
    toggleFullscreen();
  } else if (e.key === "c" || e.key === "C") {
    scene.cycleTheme(true);
  } else if (e.key === "r" || e.key === "R") {
    scene.replay();
    showToast("重播螺旋星尘汇聚");
  } else if (e.key === "s" || e.key === "S") {
    scene.toggleSfx();
  } else if (e.key === "m" || e.key === "M") {
    scene.toggleMusic();
  } else if (e.key === "0") {
    scene.resetView(false);
  }
});

events.appState.on((st) => {
  if (typeof st?.treeZoom === "number" && st.treeZoom > 0) {
    scene.setZoom(st.treeZoom, false);
  }
});

void AppController.getState().then((st) => {
  if (typeof st?.treeZoom === "number" && st.treeZoom > 0) {
    scene.setZoom(st.treeZoom, true);
  }
});

window.addEventListener("pagehide", () => {
  scene.destroy();
});
