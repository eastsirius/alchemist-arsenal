#!/usr/bin/env python3
"""生成占位应用图标（纯标准库 PNG 写入）。"""

import os
import struct
import sys
import zlib

BG = (138, 109, 59, 255)
FG = (244, 241, 234, 255)


def make_png(size: int) -> bytes:
    rows = []
    cx = cy = (size - 1) / 2
    radius = size * 0.30
    for y in range(size):
        row = bytearray([0])
        for x in range(size):
            in_diamond = abs(x - cx) + abs(y - cy) <= radius
            color = FG if in_diamond else BG
            row.extend(color)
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
    return (
        b"\x89PNG\r\n\x1a\n"
        + chunk(b"IHDR", ihdr)
        + chunk(b"IDAT", zlib.compress(raw, 9))
        + chunk(b"IEND", b"")
    )


def main() -> None:
    if len(sys.argv) < 2:
        print("用法: gen-icons.py <deploy/fnos 目录>", file=sys.stderr)
        sys.exit(1)
    root = sys.argv[1]
    targets = [
        (os.path.join(root, "ICON.PNG"), 64),
        (os.path.join(root, "ICON_256.PNG"), 256),
        (os.path.join(root, "app", "ui", "images", "icon_64.png"), 64),
        (os.path.join(root, "app", "ui", "images", "icon_256.png"), 256),
    ]
    for path, size in targets:
        os.makedirs(os.path.dirname(path), exist_ok=True)
        with open(path, "wb") as fh:
            fh.write(make_png(size))
        print(f"生成 {path} ({size}x{size})")


if __name__ == "__main__":
    main()
