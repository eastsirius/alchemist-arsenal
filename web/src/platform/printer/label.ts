/** 得力 Q1A 物理打印头：96 点 × 240 行（15×30mm 标签，203 DPI） */
export const LABEL_WIDTH_PX = 96
export const LABEL_HEIGHT_PX = 240
export const LABEL_WIDTH_BYTES = LABEL_WIDTH_PX / 8
export const LABEL_RASTER_BYTES = LABEL_WIDTH_BYTES * LABEL_HEIGHT_PX

const THRESHOLD = 190

export interface RasterizedLabel {
  bitmap: Uint8Array
  bitmapBase64: string
  width: number
  height: number
}

/**
 * 将横向画布顺时针旋转 90° 转为打印头方向，输出 96×240 画布。
 */
export function rotateCanvasClockwise(source: HTMLCanvasElement): HTMLCanvasElement {
  const target = document.createElement('canvas')
  target.width = source.height
  target.height = source.width
  const ctx = target.getContext('2d')
  if (!ctx) throw new Error('LABEL_CANVAS_UNAVAILABLE')
  ctx.fillStyle = '#ffffff'
  ctx.fillRect(0, 0, target.width, target.height)
  ctx.translate(target.width, 0)
  ctx.rotate(Math.PI / 2)
  ctx.drawImage(source, 0, 0)
  return target
}

/**
 * 将画布转换为纯黑白（无灰度）画布，预览与打印输出保持一致。
 */
export function monochromatizeCanvas(source: HTMLCanvasElement): HTMLCanvasElement {
  const target = document.createElement('canvas')
  target.width = source.width
  target.height = source.height
  const ctx = target.getContext('2d', { willReadFrequently: true })
  if (!ctx) throw new Error('LABEL_CANVAS_UNAVAILABLE')
  ctx.drawImage(source, 0, 0)
  const image = ctx.getImageData(0, 0, target.width, target.height)
  const data = image.data
  for (let i = 0; i < data.length; i += 4) {
    let value = 255
    if (data[i + 3] > 50) {
      const luminance = 0.299 * data[i] + 0.587 * data[i + 1] + 0.114 * data[i + 2]
      if (luminance < THRESHOLD) value = 0
    }
    data[i] = value
    data[i + 1] = value
    data[i + 2] = value
    data[i + 3] = 255
  }
  ctx.putImageData(image, 0, 0)
  return target
}

/**
 * 将 96×240 画布栅格化为 1-bit 位图（每行 12 字节，MSB 为最左点）。
 */
export function rasterizeLabelCanvas(canvas: HTMLCanvasElement): Uint8Array {
  if (canvas.width !== LABEL_WIDTH_PX || canvas.height !== LABEL_HEIGHT_PX) {
    throw new Error('INVALID_LABEL_CANVAS')
  }
  const ctx = canvas.getContext('2d', { willReadFrequently: true })
  if (!ctx) throw new Error('LABEL_CANVAS_UNAVAILABLE')
  const image = ctx.getImageData(0, 0, LABEL_WIDTH_PX, LABEL_HEIGHT_PX)
  const data = image.data
  const bitmap = new Uint8Array(LABEL_RASTER_BYTES)

  for (let y = 0; y < LABEL_HEIGHT_PX; y++) {
    for (let xb = 0; xb < LABEL_WIDTH_BYTES; xb++) {
      let byteValue = 0
      for (let bit = 0; bit < 8; bit++) {
        const x = xb * 8 + bit
        const offset = (y * LABEL_WIDTH_PX + x) * 4
        const alpha = data[offset + 3]
        if (alpha <= 50) continue
        const luminance =
          0.299 * data[offset] + 0.587 * data[offset + 1] + 0.114 * data[offset + 2]
        if (luminance < THRESHOLD) {
          byteValue |= 1 << (7 - bit)
        }
      }
      bitmap[y * LABEL_WIDTH_BYTES + xb] = byteValue
    }
  }
  return bitmap
}

export function bytesToBase64(bytes: Uint8Array): string {
  let binary = ''
  const chunkSize = 0x8000
  for (let offset = 0; offset < bytes.length; offset += chunkSize) {
    binary += String.fromCharCode(...bytes.subarray(offset, offset + chunkSize))
  }
  return btoa(binary)
}

export function rasterizeCanvas(canvas: HTMLCanvasElement): RasterizedLabel {
  const bitmap = rasterizeLabelCanvas(canvas)
  return {
    bitmap,
    bitmapBase64: bytesToBase64(bitmap),
    width: LABEL_WIDTH_PX,
    height: LABEL_HEIGHT_PX,
  }
}
