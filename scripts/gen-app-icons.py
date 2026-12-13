#!/usr/bin/env python3
"""生成 APP 图标与启动图（纯标准库 PNG 写入）。"""

import os
import struct
import sys
import zlib

BRASS = (143, 106, 44, 255)
CREAM = (255, 248, 231, 255)
CANVAS = (246, 241, 231, 255)
DARK = (18, 16, 9, 255)
DARK_SURFACE = (27, 23, 16, 255)


def write_png(path: str, size: int, pixel) -> None:
    rows = []
    for y in range(size):
        row = bytearray([0])
        for x in range(size):
            row.extend(pixel(x, y, size))
        rows.append(bytes(row))
    raw = b"".join(rows)

    def chunk(tag: bytes, data: bytes) -> bytes:
        return (
            struct.pack(">I", len(data))
            + tag
            + data
            + struct.pack(">I", zlib.crc32(tag + data) & 0xFFFFFFFF)
        )

    ihdr = struct.pack(">IIBBBBB", size, size, 8, 6, 0, 0, 0)
    data = (
        b"\x89PNG\r\n\x1a\n"
        + chunk(b"IHDR", ihdr)
        + chunk(b"IDAT", zlib.compress(raw, 9))
        + chunk(b"IEND", b"")
    )
    os.makedirs(os.path.dirname(path), exist_ok=True)
    with open(path, "wb") as fh:
        fh.write(data)
    print(f"生成 {path} ({size}x{size})")


def rounded_background(size: int, color, radius_ratio: float):
    cx = cy = (size - 1) / 2
    half = size / 2
    radius = size * radius_ratio

    def inside(x: float, y: float) -> bool:
        dx = max(abs(x - cx) - (half - radius), 0)
        dy = max(abs(y - cy) - (half - radius), 0)
        return dx * dx + dy * dy <= radius * radius

    return inside


def icon_pixel(x: int, y: int, size: int):
    center = (size - 1) / 2
    rx = size * 0.235
    ry = size * 0.355
    dx = abs(x - center) / rx
    dy = abs(y - center) / ry
    if dx + dy <= 1:
        # 菱形内部，挖出中心圆
        r = (x - center) ** 2 + (y - center) ** 2
        if r <= (size * 0.052) ** 2:
            return BRASS
        return CREAM
    inside = rounded_background(size, BRASS, 0.22)
    if inside(x, y):
        return BRASS
    return (0, 0, 0, 0)


def icon_dark_pixel(x: int, y: int, size: int):
    center = (size - 1) / 2
    rx = size * 0.235
    ry = size * 0.355
    dx = abs(x - center) / rx
    dy = abs(y - center) / ry
    if dx + dy <= 1:
        r = (x - center) ** 2 + (y - center) ** 2
        if r <= (size * 0.052) ** 2:
            return DARK_SURFACE
        return BRASS
    inside = rounded_background(size, DARK_SURFACE, 0.22)
    if inside(x, y):
        return DARK_SURFACE
    return (0, 0, 0, 0)


def icon_background_pixel(x: int, y: int, size: int):
    return BRASS


def icon_foreground_pixel(x: int, y: int, size: int):
    center = (size - 1) / 2
    rx = size * 0.235
    ry = size * 0.355
    if abs(x - center) / rx + abs(y - center) / ry <= 1:
        r = (x - center) ** 2 + (y - center) ** 2
        if r <= (size * 0.052) ** 2:
            return (0, 0, 0, 0)
        return CREAM
    return (0, 0, 0, 0)


def icon_background_dark_pixel(x: int, y: int, size: int):
    return DARK_SURFACE


def icon_foreground_dark_pixel(x: int, y: int, size: int):
    center = (size - 1) / 2
    rx = size * 0.235
    ry = size * 0.355
    if abs(x - center) / rx + abs(y - center) / ry <= 1:
        r = (x - center) ** 2 + (y - center) ** 2
        if r <= (size * 0.052) ** 2:
            return (0, 0, 0, 0)
        return BRASS
    return (0, 0, 0, 0)


def splash_pixel(background):
    def pixel(x: int, y: int, size: int):
        center = size / 2
        half = size * 0.16
        radius = half * 2 * 0.22
        bx = max(abs(x - center) - (half - radius), 0)
        by = max(abs(y - center) - (half - radius), 0)
        if bx * bx + by * by > radius * radius:
            return background
        rx = half * 0.42
        ry = half * 0.62
        if abs(x - center) / rx + abs(y - center) / ry <= 1:
            r = (x - center) ** 2 + (y - center) ** 2
            if r <= (half * 0.1) ** 2:
                return BRASS
            return CREAM
        return BRASS

    return pixel


def main() -> None:
    root = sys.argv[1] if len(sys.argv) > 1 else os.path.join(os.path.dirname(__file__), "..", "web", "resources")
    root = os.path.abspath(root)
    write_png(os.path.join(root, "icon.png"), 1024, icon_pixel)
    write_png(os.path.join(root, "icon-dark.png"), 1024, icon_dark_pixel)
    write_png(os.path.join(root, "icon-background.png"), 1024, icon_background_pixel)
    write_png(os.path.join(root, "icon-foreground.png"), 1024, icon_foreground_pixel)
    write_png(os.path.join(root, "icon-background-dark.png"), 1024, icon_background_dark_pixel)
    write_png(os.path.join(root, "icon-foreground-dark.png"), 1024, icon_foreground_dark_pixel)
    write_png(os.path.join(root, "splash.png"), 2732, splash_pixel(CANVAS))
    write_png(os.path.join(root, "splash-dark.png"), 2732, splash_pixel(DARK))


if __name__ == "__main__":
    main()
