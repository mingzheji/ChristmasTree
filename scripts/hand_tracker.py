#!/usr/bin/env python3
"""
ChristmasTree 隔空手势追踪侧车脚本 (MediaPipe Tasks HandLandmarker + One-Euro Filter)
向 stdout 逐行输出 JSON 供 Go 原生 GPU 渲染进程实时消费。
"""

import json
import math
import os
import signal
import sys
import time
import urllib.request
from pathlib import Path

MODEL_URL = (
    "https://storage.googleapis.com/mediapipe-models/"
    "hand_landmarker/hand_landmarker/float16/1/hand_landmarker.task"
)


def emit(payload: dict) -> None:
    try:
        sys.stdout.write(json.dumps(payload, separators=(",", ":")) + "\n")
        sys.stdout.flush()
    except BrokenPipeError:
        sys.exit(0)


class LowPassFilter:
    def __init__(self) -> None:
        self.y = None

    def reset(self) -> None:
        self.y = None

    def filter(self, value: float, alpha: float) -> float:
        if self.y is None:
            self.y = value
            return value
        self.y = alpha * value + (1.0 - alpha) * self.y
        return self.y


class OneEuroFilter:
    """低延迟自适应一欧元滤波器：静止时强抑抖，快速挥手时低滞后。"""

    def __init__(
        self,
        min_cutoff: float = 1.45,
        beta: float = 0.42,
        d_cutoff: float = 1.0,
    ) -> None:
        self.min_cutoff = min_cutoff
        self.beta = beta
        self.d_cutoff = d_cutoff
        self.x_filter = LowPassFilter()
        self.dx_filter = LowPassFilter()
        self.last_t = None
        self.last_raw = None

    def reset(self) -> None:
        self.x_filter.reset()
        self.dx_filter.reset()
        self.last_t = None
        self.last_raw = None

    @staticmethod
    def _alpha(cutoff: float, dt: float) -> float:
        tau = 1.0 / (2.0 * math.pi * max(cutoff, 1e-4))
        return 1.0 / (1.0 + tau / max(dt, 1e-4))

    def filter(self, value: float, t: float) -> float:
        if self.last_t is None:
            self.last_t = t
            self.last_raw = value
            return self.x_filter.filter(value, 1.0)
        dt = max(t - self.last_t, 1.0 / 240.0)
        self.last_t = t
        dx = (value - self.last_raw) / dt
        self.last_raw = value
        edx = self.dx_filter.filter(dx, self._alpha(self.d_cutoff, dt))
        cutoff = self.min_cutoff + self.beta * abs(edx)
        return self.x_filter.filter(value, self._alpha(cutoff, dt))


class LandmarkSmoother:
    def __init__(self, count: int = 21) -> None:
        self.count = count
        self.fx = [OneEuroFilter(1.5, 0.45, 1.0) for _ in range(count)]
        self.fy = [OneEuroFilter(1.5, 0.45, 1.0) for _ in range(count)]

    def reset(self) -> None:
        for f in self.fx:
            f.reset()
        for f in self.fy:
            f.reset()

    def smooth(self, pts: list[tuple[float, float]], t: float) -> list[list[float]]:
        out = []
        for i in range(min(self.count, len(pts))):
            sx = self.fx[i].filter(pts[i][0], t)
            sy = self.fy[i].filter(pts[i][1], t)
            out.append([round(sx, 4), round(sy, 4)])
        return out


def dist2d(a: list[float], b: list[float]) -> float:
    return math.hypot(a[0] - b[0], a[1] - b[1])


def clamp(v: float, lo: float, hi: float) -> float:
    return lo if v < lo else (hi if v > hi else v)


def palm_center(lm: list[list[float]]) -> tuple[float, float]:
    # 腕点 + 四指掌指关节的质心，位置极稳
    idxs = (0, 5, 9, 13, 17)
    x = sum(lm[i][0] for i in idxs) / len(idxs)
    y = sum(lm[i][1] for i in idxs) / len(idxs)
    return x, y


def classify_single_hand(lm: list[list[float]]) -> tuple[str, float, float]:
    """
    返回 (gesture, openness, pinch_ratio)
    所有距离均相对手掌骨架基准长度归一化，远近镜头均稳定。
    """
    wrist = lm[0]
    mid_mcp = lm[9]
    palm_len = max(dist2d(wrist, mid_mcp), 0.04)

    cx, cy = palm_center(lm)
    center = [cx, cy]

    # 四指（食/中/无名/小指）伸展判定：指尖离腕部显著远于第二指节 (PIP)
    finger_specs = (
        (8, 6, 5),   # index
        (12, 10, 9), # middle
        (16, 14, 13),# ring
        (20, 18, 17),# pinky
    )
    ext_flags = []
    tip_ratios = []
    for tip_i, pip_i, mcp_i in finger_specs:
        d_tip = dist2d(lm[tip_i], wrist)
        d_pip = dist2d(lm[pip_i], wrist)
        d_mcp = dist2d(lm[mcp_i], wrist)
        extended = (d_tip > d_pip * 1.07) and (d_tip > d_mcp * 1.24)
        ext_flags.append(extended)
        tip_ratios.append(dist2d(lm[tip_i], center) / palm_len)

    # 拇指伸展判定：拇指尖离小指掌指关节距离 vs 拇指第二指节距离
    d_thumb_tip = dist2d(lm[4], lm[17])
    d_thumb_ip = dist2d(lm[3], lm[17])
    thumb_ext = (d_thumb_tip > d_thumb_ip * 1.09) and (
        dist2d(lm[4], lm[5]) > palm_len * 0.42
    )
    thumb_ratio = dist2d(lm[4], center) / palm_len

    # 连续张开度 openness (0.0 紧握拳 .. 1.0 五指舒展张开)
    avg_ratio = (sum(tip_ratios) + thumb_ratio * 0.7) / 4.7
    openness = clamp((avg_ratio - 0.56) / 0.78, 0.0, 1.0)

    # 拇指与食指捏合归一化距离
    pinch_ratio = dist2d(lm[4], lm[8]) / palm_len

    idx_ext, mid_ext, ring_ext, pinky_ext = ext_flags
    ext_count = sum(1 for f in ext_flags if f) + (1 if thumb_ext else 0)

    # 1. 握拳：四指全部蜷曲且张开度低
    if (not idx_ext and not mid_ext and not ring_ext and not pinky_ext) and openness <= 0.38:
        return "fist", openness, pinch_ratio

    # 2. 双指捏合：拇指食指靠近，且非握拳
    if pinch_ratio < 0.40 and (mid_ext or ring_ext or pinky_ext or openness > 0.34):
        return "pinch", openness, pinch_ratio

    # 3. 张开五指：至少 4 指伸展且整体张开度较高
    if ext_count >= 4 and idx_ext and mid_ext and ring_ext and openness >= 0.62:
        return "open", openness, pinch_ratio

    # 4. 比耶 ✌️：食指+中指伸出，无名指+小指收回，且食中指略有分开
    if idx_ext and mid_ext and (not ring_ext) and (not pinky_ext):
        v_gap = dist2d(lm[8], lm[12]) / palm_len
        if v_gap >= 0.22:
            return "peace", openness, pinch_ratio

    # 5. 单指仙女棒 ☝️：仅食指伸出
    if idx_ext and (not mid_ext) and (not ring_ext) and (not pinky_ext):
        return "point", openness, pinch_ratio

    return "neutral", openness, pinch_ratio


def ensure_model_bytes(script_dir: Path) -> bytes:
    model_path = script_dir / "models" / "hand_landmarker.task"
    if not model_path.is_file() or model_path.stat().st_size < 100_000:
        model_path.parent.mkdir(parents=True, exist_ok=True)
        emit({"ok": True, "status": "正在下载手势识别模型..."})
        tmp_path = model_path.with_suffix(".task.tmp")
        urllib.request.urlretrieve(MODEL_URL, str(tmp_path))
        os.replace(tmp_path, model_path)
    return model_path.read_bytes()


def open_camera(cv2):
    backends = []
    if sys.platform == "win32":
        backends = [cv2.CAP_DSHOW, cv2.CAP_MSMF, cv2.CAP_ANY]
    else:
        backends = [cv2.CAP_ANY]

    for cam_idx in (0, 1):
        for backend in backends:
            cap = cv2.VideoCapture(cam_idx, backend)
            if cap is not None and cap.isOpened():
                cap.set(cv2.CAP_PROP_FRAME_WIDTH, 640)
                cap.set(cv2.CAP_PROP_FRAME_HEIGHT, 360)
                cap.set(cv2.CAP_PROP_FPS, 30)
                cap.set(cv2.CAP_PROP_BUFFERSIZE, 1)
                # 验证能实际读出画面
                ok, _ = cap.read()
                if ok:
                    return cap
                cap.release()
    return None


def run_self_test() -> int:
    import numpy as np
    import mediapipe as mp
    from mediapipe.tasks import python as mp_python
    from mediapipe.tasks.python import vision

    # 1. 验证模型加载与推理
    model_bytes = ensure_model_bytes(Path(__file__).resolve().parent)
    opts = vision.HandLandmarkerOptions(
        base_options=mp_python.BaseOptions(model_asset_buffer=model_bytes),
        running_mode=vision.RunningMode.VIDEO,
        num_hands=2,
        min_hand_detection_confidence=0.55,
        min_hand_presence_confidence=0.55,
        min_tracking_confidence=0.50,
    )
    det = vision.HandLandmarker.create_from_options(opts)
    img = mp.Image(image_format=mp.ImageFormat.SRGB, data=np.zeros((240, 320, 3), dtype=np.uint8))
    res = det.detect_for_video(img, 1)
    det.close()

    # 2. 验证合成骨架分类：张掌 & 握拳
    open_lm = [[0.5, 0.8]] + [[0.5, 0.6]] * 20
    open_lm[5] = [0.44, 0.62]
    open_lm[9] = [0.50, 0.60]
    open_lm[13] = [0.56, 0.62]
    open_lm[17] = [0.61, 0.65]
    open_lm[3] = [0.40, 0.66]
    open_lm[4] = [0.30, 0.56]
    open_lm[6], open_lm[8] = [0.42, 0.48], [0.40, 0.32]
    open_lm[10], open_lm[12] = [0.50, 0.45], [0.50, 0.28]
    open_lm[14], open_lm[16] = [0.58, 0.47], [0.60, 0.31]
    open_lm[18], open_lm[20] = [0.64, 0.53], [0.69, 0.39]
    g_open, op_open, _ = classify_single_hand(open_lm)
    assert g_open == "open" and op_open > 0.65, f"open test failed: {g_open}, {op_open}"

    fist_lm = [list(pt) for pt in open_lm]
    fist_lm[4] = [0.49, 0.63]
    fist_lm[8] = [0.46, 0.66]
    fist_lm[12] = [0.50, 0.66]
    fist_lm[16] = [0.55, 0.67]
    fist_lm[20] = [0.59, 0.68]
    g_fist, op_fist, _ = classify_single_hand(fist_lm)
    assert g_fist == "fist" and op_fist < 0.38, f"fist test failed: {g_fist}, {op_fist}"

    emit({
        "ok": True,
        "selfTest": True,
        "handsInBlank": len(res.hand_landmarks),
        "openCheck": [g_open, round(op_open, 3)],
        "fistCheck": [g_fist, round(op_fist, 3)],
    })
    return 0


def main() -> int:
    if "--self-test" in sys.argv:
        return run_self_test()

    running = True

    def handle_stop(_signum, _frame):
        nonlocal running
        running = False

    signal.signal(signal.SIGTERM, handle_stop)
    signal.signal(signal.SIGINT, handle_stop)

    try:
        import cv2
        import mediapipe as mp
        from mediapipe.tasks import python as mp_python
        from mediapipe.tasks.python import vision
    except Exception as exc:
        emit({"ok": False, "error": f"缺少依赖 ({exc})"})
        return 1

    try:
        model_bytes = ensure_model_bytes(Path(__file__).resolve().parent)
        options = vision.HandLandmarkerOptions(
            base_options=mp_python.BaseOptions(model_asset_buffer=model_bytes),
            running_mode=vision.RunningMode.VIDEO,
            num_hands=2,
            min_hand_detection_confidence=0.55,
            min_hand_presence_confidence=0.50,
            min_tracking_confidence=0.50,
        )
        landmarker = vision.HandLandmarker.create_from_options(options)
    except Exception as exc:
        emit({"ok": False, "error": f"手势模型加载失败: {exc}"})
        return 1

    cap = open_camera(cv2)
    if cap is None:
        landmarker.close()
        emit({"ok": False, "error": "未检测到可用摄像头或已被占用"})
        return 1

    emit({"ok": True, "status": "ready"})

    smoother1 = LandmarkSmoother(21)
    smoother2 = LandmarkSmoother(21)
    open_filter = OneEuroFilter(1.8, 0.6, 1.0)
    pinch_filter = OneEuroFilter(1.8, 0.5, 1.0)
    vx_filter = LowPassFilter()
    vy_filter = LowPassFilter()

    prev_cx = None
    prev_cy = None
    prev_t = None
    lost_frames = 0
    start_ns = time.monotonic_ns()
    last_ts_ms = 0

    try:
        while running:
            t0 = time.monotonic()
            ok, frame = cap.read()
            if not ok or frame is None:
                time.sleep(0.02)
                continue

            # 镜像翻转：向右挥手屏幕也向右移动，更符合直觉
            frame = cv2.flip(frame, 1)
            rgb = cv2.cvtColor(frame, cv2.COLOR_BGR2RGB)
            mp_image = mp.Image(image_format=mp.ImageFormat.SRGB, data=rgb)

            ts_ms = (time.monotonic_ns() - start_ns) // 1_000_000
            if ts_ms <= last_ts_ms:
                ts_ms = last_ts_ms + 1
            last_ts_ms = ts_ms

            result = landmarker.detect_for_video(mp_image, ts_ms)
            hands_raw = result.hand_landmarks or []
            now = time.monotonic()

            if not hands_raw:
                lost_frames += 1
                if lost_frames >= 6:
                    smoother1.reset()
                    smoother2.reset()
                    open_filter.reset()
                    pinch_filter.reset()
                    vx_filter.reset()
                    vy_filter.reset()
                    prev_cx = None
                    prev_cy = None
                    prev_t = None
                emit({
                    "ok": True,
                    "hand": False,
                    "hands": 0,
                    "gesture": "",
                })
            else:
                lost_frames = 0
                # 按手掌面积/靠前程度排序，保持主手稳定
                def hand_score(hlm):
                    return dist2d([hlm[0].x, hlm[0].y], [hlm[9].x, hlm[9].y])

                hands_sorted = sorted(hands_raw, key=hand_score, reverse=True)

                pts1 = [(clamp(p.x, 0.0, 1.0), clamp(p.y, 0.0, 1.0)) for p in hands_sorted[0]]
                lm1 = smoother1.smooth(pts1, now)
                cx, cy = palm_center(lm1)
                gesture, raw_open, raw_pinch = classify_single_hand(lm1)

                openness = clamp(open_filter.filter(raw_open, now), 0.0, 1.0)
                pinch = max(0.0, pinch_filter.filter(raw_pinch, now))

                vx, vy = 0.0, 0.0
                if prev_cx is not None and prev_t is not None:
                    dt = max(now - prev_t, 1.0 / 120.0)
                    raw_vx = clamp((cx - prev_cx) / dt, -4.5, 4.5)
                    raw_vy = clamp((cy - prev_cy) / dt, -4.5, 4.5)
                    vx = vx_filter.filter(raw_vx, 0.38)
                    vy = vy_filter.filter(raw_vy, 0.38)
                prev_cx, prev_cy, prev_t = cx, cy, now

                payload = {
                    "ok": True,
                    "hand": True,
                    "hands": len(hands_sorted),
                    "gesture": gesture,
                    "openness": round(openness, 4),
                    "x": round(cx, 4),
                    "y": round(cy, 4),
                    "vx": round(vx, 4),
                    "vy": round(vy, 4),
                    "ix": lm1[8][0],
                    "iy": lm1[8][1],
                    "pinch": round(pinch, 4),
                    "lm": lm1,
                }

                if len(hands_sorted) >= 2:
                    pts2 = [(clamp(p.x, 0.0, 1.0), clamp(p.y, 0.0, 1.0)) for p in hands_sorted[1]]
                    lm2 = smoother2.smooth(pts2, now)
                    cx2, cy2 = palm_center(lm2)
                    span2 = math.hypot(cx - cx2, cy - cy2)
                    g2, open2, _ = classify_single_hand(lm2)
                    payload["lm2"] = lm2
                    payload["span2"] = round(span2, 4)

                    # 双手彩蛋手势：合十许愿 / 双手展开缩放
                    if span2 < 0.165:
                        payload["gesture"] = "prayer"
                    elif span2 >= 0.24 and openness >= 0.45 and open2 >= 0.45 and gesture not in ("fist", "peace"):
                        payload["gesture"] = "spread2"
                else:
                    smoother2.reset()

                emit(payload)

            # 控制最高 ~30 FPS，保持极低 CPU 占用
            elapsed = time.monotonic() - t0
            if elapsed < 0.028:
                time.sleep(0.028 - elapsed)
    finally:
        cap.release()
        landmarker.close()
    return 0


if __name__ == "__main__":
    sys.exit(main())
