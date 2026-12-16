#!/usr/bin/env python3
"""根据图标母版生成 Web 页面图标。

母版：web/resources/icon.png（1024x1024 RGBA）

输出：
  - web/src/assets/icons/favicon-{16,32,48,64}.png
  - web/src/assets/icons/app-icon-128.png（页面内品牌标识）
  - web/src/assets/icons/apple-touch-icon.png（180x180，不透明底）
  - web/src/assets/icons/favicon.ico
  - web/public/favicon.ico（根路径 /favicon.ico 兜底）

依赖 Pillow：pip install pillow
"""

from __future__ import annotations

from pathlib import Path
from PIL import Image

ROOT = Path(__file__).resolve().parent.parent
MASTER = ROOT / "web" / "resources" / "icon.png"
OUT_DIR = ROOT / "web" / "src" / "assets" / "icons"
PUBLIC_DIR = ROOT / "web" / "public"

RESAMPLE = getattr(Image, "Resampling", Image)
TOUCH_BG = (21, 17, 12, 255)


def resize(master: Image.Image, size: int) -> Image.Image:
    return master.resize((size, size), RESAMPLE.LANCZOS)


def main() -> None:
    master = Image.open(MASTER).convert("RGBA")
    if master.size != (1024, 1024):
        raise SystemExit(f"图标母版尺寸应为 1024x1024: {master.size}")

    OUT_DIR.mkdir(parents=True, exist_ok=True)
    PUBLIC_DIR.mkdir(parents=True, exist_ok=True)

    for size in (16, 32, 48, 64):
        path = OUT_DIR / f"favicon-{size}.png"
        resize(master, size).save(path, format="PNG", optimize=True)
        print(f"生成 {path.relative_to(ROOT)} ({size}x{size})")

    brand_path = OUT_DIR / "app-icon-128.png"
    resize(master, 128).save(brand_path, format="PNG", optimize=True)
    print(f"生成 {brand_path.relative_to(ROOT)} (128x128)")

    touch = Image.new("RGBA", (180, 180), TOUCH_BG)
    icon_180 = resize(master, 180)
    touch.alpha_composite(icon_180)
    touch_path = OUT_DIR / "apple-touch-icon.png"
    touch.convert("RGB").save(touch_path, format="PNG", optimize=True)
    print(f"生成 {touch_path.relative_to(ROOT)} (180x180)")

    ico_path = OUT_DIR / "favicon.ico"
    resize(master, 48).save(
        ico_path,
        format="ICO",
        sizes=[(16, 16), (32, 32), (48, 48)],
    )
    print(f"生成 {ico_path.relative_to(ROOT)} (16/32/48)")

    public_ico = PUBLIC_DIR / "favicon.ico"
    public_ico.write_bytes(ico_path.read_bytes())
    print(f"生成 {public_ico.relative_to(ROOT)}")


if __name__ == "__main__":
    main()
