import ctypes
import ctypes.wintypes as wt
import math
import os
import subprocess
import time
import imageio_ffmpeg
import pyautogui

pyautogui.FAILSAFE = False
pyautogui.PAUSE = 0.02

user32 = ctypes.windll.user32
try:
    user32.SetProcessDpiAwarenessContext(ctypes.c_void_p(-4))  # PER_MONITOR_AWARE_V2
except Exception:
    try:
        user32.SetProcessDPIAware()
    except Exception:
        pass


class POINT(ctypes.Structure):
    _fields_ = [("x", wt.LONG), ("y", wt.LONG)]


class RECT(ctypes.Structure):
    _fields_ = [("left", wt.LONG), ("top", wt.LONG), ("right", wt.LONG), ("bottom", wt.LONG)]


def find_window(title: str) -> int:
    return user32.FindWindowW(None, title)


def wait_window_visible(title: str, timeout: float = 8.0) -> int:
    deadline = time.time() + timeout
    while time.time() < deadline:
        hwnd = find_window(title)
        if hwnd and user32.IsWindowVisible(hwnd):
            return hwnd
        time.sleep(0.1)
    return 0


def get_client_box(hwnd: int):
    rc = RECT()
    user32.GetClientRect(hwnd, ctypes.byref(rc))
    pt = POINT(0, 0)
    user32.ClientToScreen(hwnd, ctypes.byref(pt))
    dpi = 96
    try:
        d = user32.GetDpiForWindow(hwnd)
        if d > 0:
            dpi = d
    except Exception:
        pass
    scale = dpi / 96.0
    return pt.x, pt.y, rc.right - rc.left, rc.bottom - rc.top, scale


def get_window_box(hwnd: int):
    rc = RECT()
    user32.GetWindowRect(hwnd, ctypes.byref(rc))
    dpi = 96
    try:
        d = user32.GetDpiForWindow(hwnd)
        if d > 0:
            dpi = d
    except Exception:
        pass
    scale = dpi / 96.0
    return rc.left, rc.top, rc.right - rc.left, rc.bottom - rc.top, scale


def smooth_move(x: float, y: float, duration: float = 0.45):
    pyautogui.moveTo(int(x), int(y), duration=duration, tween=pyautogui.easeInOutQuad)


def smooth_click(x: float, y: float, duration: float = 0.38):
    smooth_move(x, y, duration=duration)
    pyautogui.click()


def smooth_drag(x1: float, y1: float, x2: float, y2: float, duration: float = 0.9):
    smooth_move(x1, y1, duration=0.3)
    pyautogui.mouseDown()
    time.sleep(0.06)
    pyautogui.moveTo(int(x2), int(y2), duration=duration, tween=pyautogui.easeInOutSine)
    time.sleep(0.05)
    pyautogui.mouseUp()


def main():
    exe_path = r"D:\go_workspace\particle-desktop\build\windows-amd64\星尘粒子桌面.exe"
    out_mp4 = r"D:\go_workspace\particle-desktop\demo-christmas-tree.mp4"
    ffmpeg_exe = imageio_ffmpeg.get_ffmpeg_exe()

    # 1. 关闭已有实例，保证从头录制完整的螺旋汇聚动画
    subprocess.run(
        ["powershell", "-NoProfile", "-Command", "Stop-Process -Name '星尘粒子桌面' -Force -ErrorAction SilentlyContinue"],
        check=False,
    )
    time.sleep(0.4)

    # 2. 启动 FFmpeg gdigrab 全屏录制（缩放至 1920x1200，30fps，H.264 yuv420p 通用兼容）
    ffmpeg_cmd = [
        ffmpeg_exe,
        "-y",
        "-f", "gdigrab",
        "-framerate", "30",
        "-draw_mouse", "1",
        "-i", "desktop",
        "-vf", "scale=1920:1200:flags=lanczos",
        "-c:v", "libx264",
        "-preset", "veryfast",
        "-crf", "20",
        "-pix_fmt", "yuv420p",
        "-movflags", "+faststart",
        out_mp4,
    ]
    rec = subprocess.Popen(
        ffmpeg_cmd,
        stdin=subprocess.PIPE,
        stdout=subprocess.DEVNULL,
        stderr=subprocess.DEVNULL,
    )

    try:
        time.sleep(0.6)
        # 启动应用
        subprocess.Popen([exe_path])

        hwnd = wait_window_visible("星尘粒子桌面", timeout=10.0)
        if not hwnd:
            raise RuntimeError("未能检测到主窗口 '星尘粒子桌面'")

        user32.SetForegroundWindow(hwnd)
        # 欣赏开场螺旋楼梯汇聚动画
        time.sleep(3.2)

        cx, cy, cw, ch, s = get_client_box(hwnd)
        print(f"Main client box: x={cx}, y={cy}, w={cw}, h={ch}, scale={s}")

        # 3. 鼠标滑过树身挥洒仙女棒星尘（优雅弧线）
        center_x = cx + cw * 0.56
        center_y = cy + ch * 0.50
        for i in range(28):
            t = i / 27.0
            px = center_x + math.sin(t * math.pi * 2.0) * 180 * s
            py = cy + ch * (0.28 + t * 0.44)
            pyautogui.moveTo(int(px), int(py), duration=0.04)

        # 单击两下绽放柔光星花
        smooth_click(cx + cw * 0.64, cy + ch * 0.36, duration=0.25)
        time.sleep(0.45)
        smooth_click(cx + cw * 0.40, cy + ch * 0.44, duration=0.25)
        time.sleep(0.6)

        # 4. 360° 拖拽环绕旋转圣诞树
        smooth_drag(cx + cw * 0.46, cy + ch * 0.52, cx + cw * 0.72, cy + ch * 0.44, duration=1.1)
        time.sleep(0.4)
        smooth_drag(cx + cw * 0.70, cy + ch * 0.44, cx + cw * 0.48, cy + ch * 0.54, duration=1.0)
        time.sleep(0.5)

        # 5. 点击「化作银河星云」→ 再点击「螺旋盘旋复原」
        # HUD 在 left:20, top:18, width:256；按钮行约 y=116 DIP，左按钮 x=92，右按钮 x=204
        smooth_click(cx + 204 * s, cy + 116 * s, duration=0.4)
        time.sleep(2.3)

        smooth_click(cx + 92 * s, cy + 116 * s, duration=0.35)
        time.sleep(3.2)

        # 6. 切换梦境氛围配色（极光幻境 -> 玫瑰星海 -> 流金梦境）
        # Swatch 行约 y=178 DIP，4 个色块中心约 x=62, 118, 174, 230
        smooth_click(cx + 118 * s, cy + 178 * s, duration=0.35)  # 极光幻境
        time.sleep(1.5)
        smooth_click(cx + 174 * s, cy + 178 * s, duration=0.3)   # 玫瑰星海
        time.sleep(1.5)
        smooth_click(cx + 62 * s, cy + 178 * s, duration=0.3)    # 回到流金梦境
        time.sleep(1.2)

        # 7. 点击顶部胶囊栏「常驻桌面」按钮，切到透明桌面挂件
        # .desktop-bar 居中在 top:16px，高度约 36px，中心 y=34 DIP；最右侧「常驻桌面」约 cw/2 + 112*s
        smooth_click(cx + cw * 0.5 + 112 * s, cy + 34 * s, duration=0.45)

        whwnd = wait_window_visible("星尘桌面挂件", timeout=6.0)
        if whwnd:
            time.sleep(1.4)
            wx, wy, ww, wh, ws = get_window_box(whwnd)
            print(f"Widget box: x={wx}, y={wy}, w={ww}, h={wh}, scale={ws}")

            # 鼠标移到挂件上方触发悬停控制栏
            smooth_move(wx + ww * 0.5, wy + 80 * ws, duration=0.5)
            time.sleep(0.9)

            # 按住「⠿ 拖动」将透明圣诞树挂件拖动到更靠中央的位置展示
            drag_x = wx + ww * 0.5 - 92 * ws
            drag_y = wy + 24 * ws
            smooth_drag(drag_x, drag_y, drag_x - 260 * ws, drag_y - 120 * ws, duration=1.0)
            time.sleep(0.8)

            # 重新读取拖动后的挂件坐标
            wx, wy, ww, wh, ws = get_window_box(whwnd)

            # 点击「穿透」按钮（中心约 ww/2 + 34*ws, 24*ws）
            smooth_click(wx + ww * 0.5 + 34 * ws, wy + 24 * ws, duration=0.4)
            time.sleep(1.2)

            # 鼠标滑过树身展示穿透状态（顶部原工具栏已隐形，仅右上角保留“取消穿透”）
            smooth_move(wx + ww * 0.5, wy + wh * 0.55, duration=0.6)
            time.sleep(0.8)

            # 点击右上角「取消穿透」按钮（中心约 wx + ww - 52*ws, wy + 24*ws）
            smooth_click(wx + ww - 52 * ws, wy + 24 * ws, duration=0.45)
            time.sleep(0.9)

            # 悬停唤出工具栏并点击「主窗口」（中心约 ww/2 + 88*ws, 24*ws）
            smooth_move(wx + ww * 0.5, wy + 60 * ws, duration=0.35)
            time.sleep(0.5)
            smooth_click(wx + ww * 0.5 + 88 * ws, wy + 24 * ws, duration=0.4)
            time.sleep(1.6)
        else:
            print("Warning: widget window did not appear")
            time.sleep(1.5)

    finally:
        # 优雅结束 FFmpeg，写入完整 MP4 文件尾
        if rec.poll() is None:
            try:
                rec.stdin.write(b"q\n")
                rec.stdin.flush()
            except Exception:
                pass
            try:
                rec.wait(timeout=10)
            except subprocess.TimeoutExpired:
                rec.terminate()

    if os.path.exists(out_mp4):
        size_mb = os.path.getsize(out_mp4) / (1024 * 1024)
        print(f"DONE: {out_mp4} ({size_mb:.2f} MB)")
    else:
        raise RuntimeError("MP4 输出文件未生成")


if __name__ == "__main__":
    main()
