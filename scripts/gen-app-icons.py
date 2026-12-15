#!/usr/bin/env python3
"""根据图标母版生成 Android 启动器图标与启动图。

母版文件（1024x1024 RGBA，位于 web/resources/）：
  - icon.png             圆角方形完整图标
  - icon-background.png  自适应图标背景层（铺满画布）
  - icon-foreground.png  自适应图标前景层（透明底，图案位于安全区）

生成内容：
  - web/resources/ 下的深色变体与启动图母版
  - web/android/app/src/main/res/mipmap-*/ic_launcher*.png
  - web/android/app/src/main/res/drawable*/splash.png

依赖 Pillow：pip install pillow
"""

from pathlib import Path
import sys

try:
    from PIL import Image, ImageDraw, ImageFilter
except ImportError:
    print("需要 Pillow：pip install pillow", file=sys.stderr)
    sys.exit(1)

ROOT = Path(__file__).resolve().parent.parent
RESOURCES = ROOT / "web" / "resources"
ANDROID_RES = ROOT / "web" / "android" / "app" / "src" / "main" / "res"

MASTER_SIZE = (1024, 1024)
SPLASH_SIZE = 2732
TILE_RATIO = 0.26
DENSITIES = {
    "ldpi": 0.75,
    "mdpi": 1.0,
    "hdpi": 1.5,
    "xhdpi": 2.0,
    "xxhdpi": 3.0,
    "xxxhdpi": 4.0,
}
LEGACY_DP = 48
ADAPTIVE_DP = 108
RESAMPLE = getattr(Image, "Resampling", Image)


def load_master(name: str) -> Image.Image:
    path = RESOURCES / name
    if not path.exists():
        print(f"缺少图标母版: {path}", file=sys.stderr)
        sys.exit(1)
    image = Image.open(path).convert("RGBA")
    if image.size != MASTER_SIZE:
        print(f"图标母版尺寸应为 {MASTER_SIZE}: {path} ({image.size})", file=sys.stderr)
        sys.exit(1)
    return image


def save_png(image: Image.Image, path: Path) -> None:
    path.parent.mkdir(parents=True, exist_ok=True)
    image.save(path, format="PNG", optimize=True)


def radial_background(size: int, inner: tuple[int, int, int], outer: tuple[int, int, int]) -> Image.Image:
    small = Image.new("RGB", (64, 64))
    center = 31.5
    for y in range(64):
        for x in range(64):
            distance = min(((x - center) ** 2 + (y - center) ** 2) ** 0.5 / center, 1.0)
            t = distance * distance * (3 - 2 * distance)
            color = tuple(round(inner[i] + (outer[i] - inner[i]) * t) for i in range(3))
            small.putpixel((x, y), color)
    return small.resize((size, size), RESAMPLE.BICUBIC).convert("RGBA")


def make_splash(icon: Image.Image, inner: tuple[int, int, int], outer: tuple[int, int, int]) -> Image.Image:
    canvas = radial_background(SPLASH_SIZE, inner, outer)
    tile_size = round(SPLASH_SIZE * TILE_RATIO)
    tile = icon.resize((tile_size, tile_size), RESAMPLE.LANCZOS)
    left = (SPLASH_SIZE - tile_size) // 2
    top = (SPLASH_SIZE - tile_size) // 2

    shadow_alpha = tile.getchannel("A").point(lambda value: int(value * 0.30))
    shadow = Image.new("RGBA", tile.size, (0, 0, 0, 0))
    shadow.putalpha(shadow_alpha)
    shadow = shadow.filter(ImageFilter.GaussianBlur(radius=SPLASH_SIZE * 0.012))
    shadow_layer = Image.new("RGBA", (SPLASH_SIZE, SPLASH_SIZE), (0, 0, 0, 0))
    shadow_layer.alpha_composite(shadow, (left, top + round(SPLASH_SIZE * 0.012)))
    canvas = Image.alpha_composite(canvas, shadow_layer)
    canvas.alpha_composite(tile, (left, top))
    return canvas


def resize_cover(image: Image.Image, width: int, height: int) -> Image.Image:
    scale = max(width / image.width, height / image.height)
    resized = image.resize(
        (max(width, round(image.width * scale)), max(height, round(image.height * scale))),
        RESAMPLE.LANCZOS,
    )
    left = (resized.width - width) // 2
    top = (resized.height - height) // 2
    return resized.crop((left, top, left + width, top + height))


def make_round_icon(tile: Image.Image) -> Image.Image:
    size = tile.width
    mask = Image.new("L", (size, size), 0)
    ImageDraw.Draw(mask).ellipse((0, 0, size - 1, size - 1), fill=255)
    result = Image.new("RGBA", (size, size), (0, 0, 0, 0))
    result.paste(tile, (0, 0), mask)
    return result


def generate_android_icons(icon: Image.Image, background: Image.Image, foreground: Image.Image) -> int:
    count = 0
    for density, scale in DENSITIES.items():
        mipmap_dir = ANDROID_RES / f"mipmap-{density}"
        legacy_size = round(LEGACY_DP * scale)
        adaptive_size = round(ADAPTIVE_DP * scale)

        tile = icon.resize((legacy_size, legacy_size), RESAMPLE.LANCZOS)
        save_png(tile, mipmap_dir / "ic_launcher.png")
        save_png(make_round_icon(tile), mipmap_dir / "ic_launcher_round.png")

        save_png(
            background.resize((adaptive_size, adaptive_size), RESAMPLE.LANCZOS),
            mipmap_dir / "ic_launcher_background.png",
        )
        fg = foreground.resize((adaptive_size, adaptive_size), RESAMPLE.LANCZOS)
        save_png(fg, mipmap_dir / "ic_launcher_foreground.png")

        mono = Image.new("RGBA", fg.size, (255, 255, 255, 0))
        mono.putalpha(fg.getchannel("A"))
        save_png(mono, mipmap_dir / "ic_launcher_monochrome.png")
        count += 5
    return count


def generate_android_splashes(light: Image.Image, dark: Image.Image) -> int:
    count = 0
    for path in sorted(ANDROID_RES.glob("drawable*/splash.png")):
        with Image.open(path) as current:
            width, height = current.size
        source = dark if "night" in path.parent.name else light
        save_png(resize_cover(source, width, height), path)
        count += 1
    return count


def main() -> None:
    icon = load_master("icon.png")
    background = load_master("icon-background.png")
    foreground = load_master("icon-foreground.png")

    # 新图标本身为深色底，浅色与深色主题使用同一图案。
    save_png(icon, RESOURCES / "icon-dark.png")
    save_png(background, RESOURCES / "icon-background-dark.png")
    save_png(foreground, RESOURCES / "icon-foreground-dark.png")

    light_splash = make_splash(icon, (255, 249, 235), (243, 235, 221))
    dark_splash = make_splash(icon, (38, 30, 19), (12, 11, 7))
    save_png(light_splash, RESOURCES / "splash.png")
    save_png(dark_splash, RESOURCES / "splash-dark.png")

    icon_count = generate_android_icons(icon, background, foreground)
    splash_count = generate_android_splashes(light_splash, dark_splash)
    print(f"已生成 Android 图标资源 {icon_count} 个，启动图 {splash_count} 个")
    print("已更新 web/resources 下的深色变体与启动图母版")


if __name__ == "__main__":
    main()
