export interface ImageDimensions {
  width: number
  height: number
}

const HEADER_BYTES = 512 * 1024

function readUint16BE(view: DataView, offset: number): number {
  return view.getUint16(offset, false)
}

function readUint32BE(view: DataView, offset: number): number {
  return view.getUint32(offset, false)
}

function parsePng(view: DataView): ImageDimensions | null {
  if (view.byteLength < 24) return null
  const signature = [0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a]
  for (let i = 0; i < signature.length; i += 1) {
    if (view.getUint8(i) !== signature[i]) return null
  }
  const width = readUint32BE(view, 16)
  const height = readUint32BE(view, 20)
  if (width <= 0 || height <= 0) return null
  return { width, height }
}

function parseJpeg(view: DataView): ImageDimensions | null {
  if (view.byteLength < 4 || view.getUint8(0) !== 0xff || view.getUint8(1) !== 0xd8) {
    return null
  }
  let offset = 2
  while (offset + 9 < view.byteLength) {
    if (view.getUint8(offset) !== 0xff) {
      offset += 1
      continue
    }
    let marker = view.getUint8(offset + 1)
    while (marker === 0xff && offset + 2 < view.byteLength) {
      offset += 1
      marker = view.getUint8(offset + 1)
    }
    offset += 2
    if (marker === 0xd9 || marker === 0xda) break
    if (marker === 0x01 || (marker >= 0xd0 && marker <= 0xd7)) continue
    if (offset + 2 > view.byteLength) break
    const segmentLength = readUint16BE(view, offset)
    if (segmentLength < 2 || offset + segmentLength > view.byteLength) break
    const isSof =
      (marker >= 0xc0 && marker <= 0xc3) ||
      (marker >= 0xc5 && marker <= 0xc7) ||
      (marker >= 0xc9 && marker <= 0xcb) ||
      (marker >= 0xcd && marker <= 0xcf)
    if (isSof && segmentLength >= 7) {
      const height = readUint16BE(view, offset + 3)
      const width = readUint16BE(view, offset + 5)
      if (width > 0 && height > 0) return { width, height }
      return null
    }
    offset += segmentLength
  }
  return null
}

function parseWebp(view: DataView): ImageDimensions | null {
  if (view.byteLength < 30) return null
  const riff = String.fromCharCode(
    view.getUint8(0),
    view.getUint8(1),
    view.getUint8(2),
    view.getUint8(3),
  )
  const webp = String.fromCharCode(
    view.getUint8(8),
    view.getUint8(9),
    view.getUint8(10),
    view.getUint8(11),
  )
  if (riff !== 'RIFF' || webp !== 'WEBP') return null
  const chunk = String.fromCharCode(
    view.getUint8(12),
    view.getUint8(13),
    view.getUint8(14),
    view.getUint8(15),
  )
  if (chunk === 'VP8X' && view.byteLength >= 30) {
    const width =
      1 +
      view.getUint8(24) +
      (view.getUint8(25) << 8) +
      (view.getUint8(26) << 16)
    const height =
      1 +
      view.getUint8(27) +
      (view.getUint8(28) << 8) +
      (view.getUint8(29) << 16)
    if (width > 0 && height > 0) return { width, height }
    return null
  }
  if (chunk === 'VP8 ' && view.byteLength >= 30) {
    const width = view.getUint16(26, true) & 0x3fff
    const height = view.getUint16(28, true) & 0x3fff
    if (width > 0 && height > 0) return { width, height }
    return null
  }
  if (chunk === 'VP8L' && view.byteLength >= 25) {
    if (view.getUint8(20) !== 0x2f) return null
    const bits = view.getUint32(21, true)
    const width = (bits & 0x3fff) + 1
    const height = ((bits >> 14) & 0x3fff) + 1
    if (width > 0 && height > 0) return { width, height }
    return null
  }
  return null
}

/**
 * 只读取图片文件头解析宽高，不加载完整图片到内存。
 * 无法解析时返回 null。
 */
export async function readImageDimensions(file: Blob): Promise<ImageDimensions | null> {
  try {
    const header = file.slice(0, Math.min(file.size, HEADER_BYTES))
    const buffer = await header.arrayBuffer()
    const view = new DataView(buffer)
    if (view.byteLength < 12) return null
    const png = parsePng(view)
    if (png) return png
    const jpeg = parseJpeg(view)
    if (jpeg) return jpeg
    return parseWebp(view)
  } catch {
    return null
  }
}

/** 与后端保持一致：高度大于 2048 且高宽比不小于 2.4 视为长截图。 */
export function isLongScreenshot(width: number, height: number): boolean {
  if (width <= 0 || height <= 2048) return false
  return height * 10 >= width * 24
}
