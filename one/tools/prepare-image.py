#!/usr/bin/env python3
"""Linux replacement for One's `2-prepare-image` host tool.

One ships that tool as a macOS arm64 executable (its source is
one-v3/src/build/ios/ios-app-image.swift, built against AppKit and ImageIO), so
on Linux it cannot run. The One arm's preload redirects its exec calls here.

The arguments and the output are the Swift tool's: for each scale it renders one
PNG at <output>[@<scale>x].png and prints "<point width> <point height>":

    prepare-image.py SOURCE OUTPUT MODE BACKGROUND WIDTH

MODE       icon | dark | tinted | preview | mac | contain | anything else
BACKGROUND the hex colour after its first character ("#101828" -> 0x101828)
WIDTH      0 keeps the source width

Icons are aspect-filled into the target square, with the colour behind them;
contain and preview render at 1x, 2x and 3x. Pillow does the decode, scaling and
PNG encoding. This mirrors the Swift tool, not byte for byte: it is checked when
the user tests an iOS build.
"""
import sys

try:
    from PIL import Image, ImageChops, ImageDraw, ImageOps
except ImportError:
    raise SystemExit("prepare-image: Python Pillow is missing (install it: python3 -m pip install pillow)")


def fail(message, source):
    raise SystemExit(f"{message}: {source}")


def background_color(text):
    """The Swift tool's UInt32(text.dropFirst(), radix: 16): nil unless the rest is hex"""
    rest = text[1:]
    if not rest or any(c not in "0123456789abcdefABCDEF" for c in rest):
        return None
    value = int(rest, 16)
    if value > 0xFFFFFFFF:
        return None
    return ((value >> 16) & 255, (value >> 8) & 255, value & 255)


def load(source):
    image = Image.open(source)
    # EXIF orientation: the Swift tool asks ImageIO for a transformed thumbnail
    return ImageOps.exif_transpose(image)


def rounded_mask(size, area, radius):
    mask = Image.new("L", size, 0)
    ImageDraw.Draw(mask).rounded_rectangle(area, radius=radius, fill=255)
    return mask


def render(image, mode, color, width):
    is_icon = mode in ("icon", "dark", "tinted", "preview", "mac")
    point_width = image.width if width == 0 else width
    point_height = (
        float(point_width)
        if is_icon
        else point_width * image.height / image.width
    )
    scales = (1, 2, 3) if mode in ("contain", "preview") else (1,)
    for scale in scales:
        w = point_width * scale
        h = max(1, round(point_height * scale))
        unit = w / 1024
        area = (
            (round(100 * unit), round(100 * unit), round(924 * unit), round(924 * unit))
            if mode == "mac"
            else (0, 0, w, h)
        )
        ax, ay, aw, ah = area[0], area[1], area[2] - area[0], area[3] - area[1]
        flattened = is_icon and color is not None and mode != "mac"

        canvas = Image.new("RGBA", (w, h), (0, 0, 0, 0))
        mask = rounded_mask((w, h), area, 185.4 * unit) if mode == "mac" else None
        if color is not None and is_icon:
            fill = Image.new("RGBA", (w, h), color + (255,))
            if mask is not None:
                canvas.paste(fill, (0, 0), mask)
            else:
                canvas.paste(fill, (0, 0))

        source = image.convert("RGBA")
        factor = max(aw / source.width, ah / source.height)
        frame = (max(1, round(source.width * factor)), max(1, round(source.height * factor)))
        scaled = source.resize(frame, Image.LANCZOS)
        at = (round(ax + (aw - scaled.width) / 2), round(ay + (ah - scaled.height) / 2))
        layer = Image.new("RGBA", (w, h), (0, 0, 0, 0))
        layer.alpha_composite(scaled, at)
        if mask is not None:
            layer.putalpha(ImageChops.multiply(layer.getchannel("A"), mask))
        canvas.alpha_composite(layer)

        if mode == "tinted":
            # the Swift tool draws into a grayscale context without alpha
            rendered = canvas.convert("RGB").convert("L")
        elif flattened:
            # .noneSkipLast: the colour behind makes the image opaque
            rendered = canvas.convert("RGB")
        else:
            rendered = canvas
        suffix = "" if scale == 1 else f"@{scale}x"
        rendered.save(f"{output}{suffix}.png")
    return point_width, point_height


if __name__ == "__main__":
    if len(sys.argv) != 6:
        raise SystemExit("usage: prepare-image.py SOURCE OUTPUT MODE BACKGROUND WIDTH")
    source, output, mode, background, width = sys.argv[1:6]
    image = load(source)
    color = background_color(background)
    if mode in ("icon", "mac") and (image.width < 1024 or image.width != image.height):
        fail("icon must be a square image of at least 1024 pixels", source)
    point_width, point_height = render(image, mode, color, int(width or 0))
    print(f"{int(point_width)} {point_height}")
