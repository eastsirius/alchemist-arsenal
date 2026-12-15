import qrcode from 'qrcode-generator'
import type { Item } from '@/api/types'

/** 得力 Q1A 物理打印头：96 点 × 240 行（15×30mm 标签，203 DPI） */
export const LABEL_WIDTH_PX = 96
export const LABEL_HEIGHT_PX = 240
export const LABEL_WIDTH_BYTES = LABEL_WIDTH_PX / 8
export const LABEL_RASTER_BYTES = LABEL_WIDTH_BYTES * LABEL_HEIGHT_PX

const QR_ECC = 'M' as const
const QR_MAX_SIZE = 88
const QR_QUIET_MODULES = 2
const QR_TOP = 5
const THRESHOLD = 190
const FONT_FAMILY =
  '"PingFang SC", "Noto Sans SC", "Microsoft YaHei", "Source Han Sans SC", sans-serif'
const MONO_FONT = 'ui-monospace, "SF Mono", Menlo, Consolas, monospace'

export interface RenderedLabel {
  bitmap: Uint8Array
  bitmapBase64: string
  previewUrl: string
  width: number
  height: number
  qrText: string
}

function wrapText(
  ctx: CanvasRenderingContext2D,
  text: string,
  maxWidth: number,
  maxLines: number,
): string[] {
  const chars = Array.from(text.replace(/\s+/g, ' ').trim())
  if (chars.length === 0 || maxLines <= 0) return []

  const lines: string[] = []
  let line = ''
  let truncated = false

  for (let i = 0; i < chars.length; i++) {
    const ch = chars[i]
    const next = line + ch
    if (line && ctx.measureText(next).width > maxWidth) {
      lines.push(line)
      line = ''
      if (lines.length >= maxLines) {
        truncated = true
        break
      }
      i--
      continue
    }
    line = next
  }

  if (!truncated && line) {
    if (lines.length < maxLines) {
      lines.push(line)
    } else {
      truncated = true
    }
  }

  if (truncated) {
    if (lines.length === 0) lines.push('')
    if (lines.length > maxLines) lines.length = maxLines
    let last = lines[lines.length - 1]
    while (last.length > 0 && ctx.measureText(`${last}…`).width > maxWidth) {
      last = last.slice(0, -1)
    }
    lines[lines.length - 1] = `${last}…`
  }

  return lines
}

function drawRoundedRect(
  ctx: CanvasRenderingContext2D,
  x: number,
  y: number,
  width: number,
  height: number,
  radius: number,
): void {
  ctx.beginPath()
  ctx.moveTo(x + radius, y)
  ctx.lineTo(x + width - radius, y)
  ctx.arcTo(x + width, y, x + width, y + radius, radius)
  ctx.lineTo(x + width, y + height - radius)
  ctx.arcTo(x + width, y + height, x + width - radius, y + height, radius)
  ctx.lineTo(x + radius, y + height)
  ctx.arcTo(x, y + height, x, y + height - radius, radius)
  ctx.lineTo(x, y + radius)
  ctx.arcTo(x, y, x + radius, y, radius)
  ctx.closePath()
}

function drawQrCode(ctx: CanvasRenderingContext2D, text: string): number {
  const qr = qrcode(0, QR_ECC)
  qr.addData(text)
  qr.make()

  const count = qr.getModuleCount()
  const modules = count + QR_QUIET_MODULES * 2
  const scale = Math.max(1, Math.floor(QR_MAX_SIZE / modules))
  const size = modules * scale
  const left = Math.floor((LABEL_WIDTH_PX - size) / 2)
  const top = QR_TOP + Math.max(0, Math.floor((QR_MAX_SIZE - size) / 2))

  ctx.fillStyle = '#ffffff'
  ctx.fillRect(left, top, size, size)
  ctx.fillStyle = '#000000'
  for (let row = 0; row < count; row++) {
    for (let col = 0; col < count; col++) {
      if (!qr.isDark(row, col)) continue
      const x = left + (col + QR_QUIET_MODULES) * scale
      const y = top + (row + QR_QUIET_MODULES) * scale
      ctx.fillRect(x, y, scale, scale)
    }
  }
  return top + size
}

function drawLabelText(
  ctx: CanvasRenderingContext2D,
  item: Item,
  startY: number,
  bottomLimit: number,
): void {
  const centerX = LABEL_WIDTH_PX / 2
  const maxWidth = 84
  let y = startY

  ctx.fillStyle = '#000000'
  ctx.textAlign = 'center'
  ctx.textBaseline = 'top'

  const name = item.item_class?.name?.trim() || item.uid
  ctx.font = `700 12px ${FONT_FAMILY}`
  const nameLines = wrapText(ctx, name, maxWidth, 2)
  for (const line of nameLines) {
    if (y + 12 > bottomLimit) break
    ctx.fillText(line, centerX, y)
    y += 14
  }

  const remark = item.remark?.trim()
  if (remark && y + 9 <= bottomLimit) {
    y += 2
    ctx.font = `400 9px ${FONT_FAMILY}`
    const remarkLines = wrapText(ctx, remark, maxWidth, 2)
    for (const line of remarkLines) {
      if (y + 9 > bottomLimit) break
      ctx.fillText(line, centerX, y)
      y += 11
    }
  }

  const containerPath = item.container?.path?.trim()
  if (containerPath && y + 8 <= bottomLimit) {
    y += 1
    ctx.font = `400 8px ${FONT_FAMILY}`
    const containerLines = wrapText(ctx, containerPath, maxWidth, 1)
    for (const line of containerLines) {
      if (y + 8 > bottomLimit) break
      ctx.fillText(line, centerX, y)
      y += 10
    }
  }

  const shortUid = item.uid.slice(-8)
  const uidY = bottomLimit - 8
  if (uidY >= y + 2) {
    ctx.font = `400 7px ${MONO_FONT}`
    ctx.fillText(shortUid, centerX, uidY)
  }
}

function rasterizeCanvas(canvas: HTMLCanvasElement): Uint8Array {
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

function bytesToBase64(bytes: Uint8Array): string {
  let binary = ''
  const chunkSize = 0x8000
  for (let offset = 0; offset < bytes.length; offset += chunkSize) {
    binary += String.fromCharCode(...bytes.subarray(offset, offset + chunkSize))
  }
  return btoa(binary)
}

/**
 * 将物品信息渲染为 Q1A 可打印的 96×240 1-bit 位图。
 * 标签布局：二维码（物品 UID）+ 物品类名 + 备注 + 容器路径 + UID 后 8 位。
 */
export function renderItemLabel(item: Item): RenderedLabel {
  if (typeof document === 'undefined') {
    throw new Error('LABEL_RENDER_UNAVAILABLE')
  }
  const canvas = document.createElement('canvas')
  canvas.width = LABEL_WIDTH_PX
  canvas.height = LABEL_HEIGHT_PX
  const ctx = canvas.getContext('2d', { willReadFrequently: true })
  if (!ctx) throw new Error('LABEL_CANVAS_UNAVAILABLE')

  ctx.fillStyle = '#ffffff'
  ctx.fillRect(0, 0, LABEL_WIDTH_PX, LABEL_HEIGHT_PX)

  // 标签边框：左右各 3px、上下各 3px，圆角 6px
  ctx.strokeStyle = '#000000'
  ctx.lineWidth = 1
  drawRoundedRect(ctx, 3.5, 3.5, LABEL_WIDTH_PX - 7, LABEL_HEIGHT_PX - 7, 6)
  ctx.stroke()

  const qrBottom = drawQrCode(ctx, item.uid)
  const textTop = qrBottom + 6
  const bottomLimit = LABEL_HEIGHT_PX - 7
  drawLabelText(ctx, item, textTop, bottomLimit)

  const bitmap = rasterizeCanvas(canvas)
  return {
    bitmap,
    bitmapBase64: bytesToBase64(bitmap),
    previewUrl: canvas.toDataURL('image/png'),
    width: LABEL_WIDTH_PX,
    height: LABEL_HEIGHT_PX,
    qrText: item.uid,
  }
}
