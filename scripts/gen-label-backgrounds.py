#!/usr/bin/env python3
"""生成内置标签背景图（得力 Q1A，203 DPI 逻辑像素，纯黑白 1-bit）。

输出到 web/src/assets/label-backgrounds/：
- parchment-scroll-{landscape,portrait}.png
- astrolabe-seal-{landscape,portrait}.png
- archive-index-{landscape,portrait}.png

依赖：pip install pillow

打印机仅支持黑白无灰度输出，内置背景直接生成 1-bit 黑白 PNG（无灰度、无彩色），
与屏幕预览及打印点阵保持一致。修改后需同步后端内置背景 key 白名单。
"""

from __future__ import annotations

import math
from pathlib import Path

from PIL import Image, ImageDraw, ImageFilter

ROOT = Path(__file__).resolve().parent.parent
OUT_DIR = ROOT / "web" / "src" / "assets" / "label-backgrounds"

S = 4  # 超采样倍数

LANDSCAPE = (240, 96)
PORTRAIT = (96, 240)

WHITE = (255, 255, 255)
BLACK = (0, 0, 0)
INK = BLACK
BRASS = BLACK
BRASS_LIGHT = BLACK


def sc(v: float) -> int:
    return int(round(v * S))


def new_canvas(width: int, height: int, seed: int = 0) -> Image.Image:
    return Image.new("RGB", (width * S, height * S), WHITE)


def finalize(img: Image.Image, width: int, height: int) -> Image.Image:
    gray = img.convert("L").resize((width, height), Image.Resampling.LANCZOS)
    return gray.point(lambda p: 0 if p < 200 else 255, mode="1")


def rounded_rect(draw: ImageDraw.ImageDraw, box, radius, outline, width=1):
    x0, y0, x1, y1 = box
    draw.rounded_rectangle(
        [sc(x0), sc(y0), sc(x1), sc(y1)],
        radius=sc(radius),
        outline=outline,
        width=max(1, sc(width)),
    )


def line(draw, points, fill=INK, width=1):
    draw.line([(sc(x), sc(y)) for x, y in points], fill=fill, width=max(1, sc(width)))


def diamond(draw, cx, cy, r, fill=INK, outline=None):
    pts = [(cx, cy - r), (cx + r, cy), (cx, cy + r), (cx - r, cy)]
    scaled = [(sc(x), sc(y)) for x, y in pts]
    draw.polygon(scaled, fill=fill, outline=outline)


def star(draw, cx, cy, r, fill=BRASS):
    pts = []
    for i in range(8):
        angle = math.pi / 4 * i - math.pi / 2
        rad = r if i % 2 == 0 else r * 0.38
        pts.append((cx + math.cos(angle) * rad, cy + math.sin(angle) * rad))
    draw.polygon([(sc(x), sc(y)) for x, y in pts], fill=fill)


def scroll_corner(draw, cx, cy, sx, sy, color=INK):
    """卷轴角饰：sx/sy 为朝向（±1）。"""
    def px(x, y):
        return (sc(cx + x * sx), sc(cy + y * sy))

    draw.arc(
        [px(0, 0)[0] - sc(6), px(0, 0)[1] - sc(6), px(0, 0)[0] + sc(6), px(0, 0)[1] + sc(6)],
        start=0 if sx > 0 else 180,
        end=90 if sy > 0 else 270,
        fill=color,
        width=max(1, sc(1.4)),
    )
    draw.arc(
        [px(4, 4)[0] - sc(3), px(4, 4)[1] - sc(3), px(4, 4)[0] + sc(3), px(4, 4)[1] + sc(3)],
        start=180 if sx > 0 else 0,
        end=270 if sy > 0 else 90,
        fill=color,
        width=max(1, sc(1)),
    )
    draw.line([px(6, -1), px(14, -1)], fill=color, width=max(1, sc(1)))
    draw.line([px(-1, 6), px(-1, 14)], fill=color, width=max(1, sc(1)))


def draw_parchment_scroll(width: int, height: int, landscape: bool) -> Image.Image:
    img = new_canvas(width, height, seed=11)
    draw = ImageDraw.Draw(img)
    if landscape:
        rounded_rect(draw, (2.5, 2.5, width - 2.5, height - 2.5), 9, INK, 1.6)
        rounded_rect(draw, (6.5, 6.5, width - 6.5, height - 6.5), 6, BRASS, 1)
        scroll_corner(draw, width - 8, 8, -1, 1)
        scroll_corner(draw, width - 8, height - 8, -1, -1)
        # 右侧中轴卷草纹
        cx = width - 14
        for cy in (height / 2 - 16, height / 2, height / 2 + 16):
            diamond(draw, cx, cy, 2.2, fill=BRASS)
        line(draw, [(cx, 24), (cx, height / 2 - 20)], fill=BRASS, width=1)
        line(draw, [(cx, height / 2 + 20), (cx, height - 24)], fill=BRASS, width=1)
        # 底部中央小饰
        diamond(draw, width / 2 + 4, height - 8, 2.5, fill=INK)
        diamond(draw, width / 2 - 4, height - 8, 2.5, fill=BRASS)
    else:
        rounded_rect(draw, (2.5, 2.5, width - 2.5, height - 2.5), 8, INK, 1.6)
        rounded_rect(draw, (6.5, 6.5, width - 6.5, height - 6.5), 5, BRASS, 1)
        scroll_corner(draw, 8, 8, 1, 1)
        scroll_corner(draw, width - 8, 8, -1, 1)
        scroll_corner(draw, 8, height - 8, 1, -1)
        scroll_corner(draw, width - 8, height - 8, -1, -1)
        cx = width / 2
        cy = height - 20
        line(draw, [(20, cy), (cx - 10, cy)], fill=BRASS, width=1)
        line(draw, [(cx + 10, cy), (width - 20, cy)], fill=BRASS, width=1)
        diamond(draw, cx, cy, 4, fill=INK)
        diamond(draw, cx, cy, 2, fill=BRASS_LIGHT)
    return finalize(img, width, height)


def draw_astrolabe_seal(width: int, height: int, landscape: bool) -> Image.Image:
    img = new_canvas(width, height, seed=23)
    draw = ImageDraw.Draw(img)

    def circle(cx, cy, r, outline, w=1):
        draw.ellipse(
            [sc(cx - r), sc(cy - r), sc(cx + r), sc(cy + r)],
            outline=outline,
            width=max(1, sc(w)),
        )

    if landscape:
        rounded_rect(draw, (2.5, 2.5, width - 2.5, height - 2.5), 8, BRASS, 1.2)
        # 右侧星盘主纹
        cx, cy = width - 14, height / 2
        circle(cx, cy, 8.5, INK, 1.3)
        circle(cx, cy, 5.2, BRASS, 1)
        circle(cx, cy, 1.6, INK, 1)
        for i in range(8):
            angle = math.pi / 4 * i
            r1 = 1.7 if i % 2 == 0 else 1.2
            r2 = 8.2
            line(
                draw,
                [
                    (cx + math.cos(angle) * r1, cy + math.sin(angle) * r1),
                    (cx + math.cos(angle) * r2, cy + math.sin(angle) * r2),
                ],
                fill=BRASS,
                width=0.9,
            )
        star(draw, cx, 11, 4.2, fill=BRASS)
        star(draw, cx, height - 11, 4.2, fill=BRASS)
        # 四角星与顶部/底部细线
        for sx in (12, width / 2, width - 30):
            star(draw, sx, 4.5, 2.6, fill=BRASS)
        for sx in (12, width / 2, width - 30):
            star(draw, sx, height - 4.5, 2.6, fill=BRASS)
        # 左侧 QR 右侧分隔竖线
        line(draw, [(86.5, 10), (86.5, height - 10)], fill=BRASS, width=1)
        diamond(draw, 86.5, height / 2, 2.3, fill=INK)
    else:
        rounded_rect(draw, (2.5, 2.5, width - 2.5, height - 2.5), 8, BRASS, 1.2)
        cx, cy = width / 2, height - 22
        circle(cx, cy, 11, INK, 1.3)
        circle(cx, cy, 7, BRASS, 1)
        circle(cx, cy, 2, INK, 1)
        for i in range(8):
            angle = math.pi / 4 * i
            line(
                draw,
                [
                    (cx + math.cos(angle) * 2.2, cy + math.sin(angle) * 2.2),
                    (cx + math.cos(angle) * 10.6, cy + math.sin(angle) * 10.6),
                ],
                fill=BRASS,
                width=0.9,
            )
        star(draw, 12, 12, 3.2, fill=BRASS)
        star(draw, width - 12, 12, 3.2, fill=BRASS)
        line(draw, [(14, 84.5), (width - 14, 84.5)], fill=BRASS, width=1)
        diamond(draw, width / 2, 84.5, 2.3, fill=INK)
        for sy in (height - 46, height - 22):
            star(draw, 5.5, sy, 2.4, fill=BRASS)
            star(draw, width - 5.5, sy, 2.4, fill=BRASS)
    return finalize(img, width, height)


def draw_archive_index(width: int, height: int, landscape: bool) -> Image.Image:
    img = new_canvas(width, height, seed=37)
    draw = ImageDraw.Draw(img)
    if landscape:
        # 卡片边框 + 顶部双线
        rounded_rect(draw, (2.5, 2.5, width - 2.5, height - 2.5), 6, INK, 1.4)
        line(draw, [(8, 6.5), (width - 8, 6.5)], fill=BRASS, width=1)
        line(draw, [(8, height - 6.5), (width - 8, height - 6.5)], fill=BRASS, width=1)
        # 二维码/文本分隔线
        line(draw, [(88.5, 10), (88.5, height - 10)], fill=INK, width=1.2)
        diamond(draw, 88.5, height / 2, 3, fill=BRASS)
        # 右侧索引页签
        line(draw, [(width - 22, 6.5), (width - 22, 18)], fill=INK, width=1)
        line(draw, [(width - 22, 18), (width - 8, 18)], fill=INK, width=1)
        line(draw, [(width - 16, 10.5), (width - 16, 15)], fill=BRASS, width=1)
        line(draw, [(width - 12, 10.5), (width - 12, 15)], fill=BRASS, width=1)
        # 底部资料线（屏幕浅色格线由纹理体现，打印保持干净）
        for sx, sy, color in [(14, 8, BRASS), (width - 30, 8, BRASS)]:
            diamond(draw, sx, sy, 2, fill=color)
        for sx in (width - 30, width - 24):
            line(draw, [(sx, height - 9), (sx, height - 15)], fill=BRASS, width=1)
    else:
        rounded_rect(draw, (2.5, 2.5, width - 2.5, height - 2.5), 6, INK, 1.4)
        line(draw, [(6.5, 12), (6.5, height - 12)], fill=BRASS, width=1)
        line(draw, [(width - 6.5, 12), (width - 6.5, height - 12)], fill=BRASS, width=1)
        line(draw, [(10, 87.5), (width - 10, 87.5)], fill=INK, width=1.2)
        diamond(draw, width / 2, 87.5, 3, fill=BRASS)
        # 底部索引页签
        line(draw, [(12, height - 14), (width - 12, height - 14)], fill=BRASS, width=1)
        for i, sx in enumerate((width / 2 - 12, width / 2, width / 2 + 12)):
            diamond(draw, sx, height - 9, 2.2, fill=INK if i == 1 else BRASS)
    return finalize(img, width, height)


DESIGNS = {
    "parchment-scroll": draw_parchment_scroll,
    "astrolabe-seal": draw_astrolabe_seal,
    "archive-index": draw_archive_index,
}


def main() -> None:
    OUT_DIR.mkdir(parents=True, exist_ok=True)
    for key, renderer in DESIGNS.items():
        for name, (w, h), landscape in (
            ("landscape", LANDSCAPE, True),
            ("portrait", PORTRAIT, False),
        ):
            img = renderer(w, h, landscape)
            target = OUT_DIR / f"{key}-{name}.png"
            img.save(target, optimize=True)
            print(f"generated {target.relative_to(ROOT)} ({w}x{h})")


if __name__ == "__main__":
    main()
