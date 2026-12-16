import qrcode from 'qrcode-generator'
import type {
  Item,
  LabelTemplate,
  LabelTemplateElement,
  LabelTemplateKind,
  LabelTemplateOrientation,
  LabelTemplatePaperSize,
  LabelTemplateTextAlign,
} from '@/api/types'
import { labelTemplateBackgroundUrl } from '@/api/label-templates'
import { resolveAssetUrl } from '@/platform/asset-url'
import { builtinBackgroundUrl } from './backgrounds'
import { ensureLabelFont, LABEL_FONT_FAMILY } from './fonts'
import {
  LABEL_HEIGHT_PX,
  LABEL_WIDTH_PX,
  monochromatizeCanvas,
  rasterizeCanvas,
  rotateCanvasClockwise,
} from './label'

export type TranslateFn = (key: string) => string

export interface ContainerLabelTarget {
  id: number
  name: string
  type_name: string
  path: string
  description: string
  created_at: string
}

export type LabelTarget =
  | { kind: 'item'; item: Item }
  | { kind: 'container'; container: ContainerLabelTarget }

export interface RenderedLabel {
  bitmap: Uint8Array
  bitmapBase64: string
  previewUrl: string
  width: number
  height: number
  logicalWidth: number
  logicalHeight: number
  qrText: string
}

export interface LabelPaperSpec {
  value: LabelTemplatePaperSize
  labelKey: string
  portrait: { width: number; height: number }
  landscape: { width: number; height: number }
}

export const LABEL_PAPER_SPECS: LabelPaperSpec[] = [
  {
    value: 'deli_q1a',
    labelKey: 'labelTemplate.paperDeliQ1A',
    portrait: { width: 96, height: 240 },
    landscape: { width: 240, height: 96 },
  },
]

const QR_ECC = 'M' as const
const QR_QUIET_MODULES = 2
/** 矢量文字在 4 倍逻辑分辨率下绘制，保证预览清晰并提升打印位图字形质量。 */
const RENDER_SCALE = 4

export interface LabelVariableDefinition {
  key: string
  labelKey: string
}

export const ITEM_VARIABLES: LabelVariableDefinition[] = [
  { key: 'item.uid', labelKey: 'labelTemplate.variables.itemUid' },
  { key: 'item.uid_short', labelKey: 'labelTemplate.variables.itemUidShort' },
  { key: 'item.class_name', labelKey: 'labelTemplate.variables.itemClassName' },
  { key: 'item.class_description', labelKey: 'labelTemplate.variables.itemClassDescription' },
  { key: 'item.remark', labelKey: 'labelTemplate.variables.itemRemark' },
  { key: 'item.container_path', labelKey: 'labelTemplate.variables.itemContainerPath' },
  { key: 'item.status', labelKey: 'labelTemplate.variables.itemStatus' },
  { key: 'item.outbound_status', labelKey: 'labelTemplate.variables.itemOutboundStatus' },
  { key: 'item.created_at', labelKey: 'labelTemplate.variables.itemCreatedAt' },
]

export const CONTAINER_VARIABLES: LabelVariableDefinition[] = [
  { key: 'container.name', labelKey: 'labelTemplate.variables.containerName' },
  { key: 'container.type_name', labelKey: 'labelTemplate.variables.containerTypeName' },
  { key: 'container.path', labelKey: 'labelTemplate.variables.containerPath' },
  { key: 'container.description', labelKey: 'labelTemplate.variables.containerDescription' },
  { key: 'container.created_at', labelKey: 'labelTemplate.variables.containerCreatedAt' },
]

export function labelVariablesFor(kind: LabelTemplateKind): LabelVariableDefinition[] {
  return kind === 'container' ? CONTAINER_VARIABLES : ITEM_VARIABLES
}

export function canvasSizeFor(
  paperSize: LabelTemplatePaperSize,
  orientation: LabelTemplateOrientation,
): { width: number; height: number } {
  const spec = LABEL_PAPER_SPECS.find((entry) => entry.value === paperSize) ?? LABEL_PAPER_SPECS[0]
  return orientation === 'landscape' ? spec.landscape : spec.portrait
}

export function buildLabelQrText(kind: LabelTemplateKind, id: number): string {
  return `${kind}:${id}`
}

export interface ParsedLabelQr {
  kind: LabelTemplateKind
  id: number
}

export function parseLabelQr(raw: string): ParsedLabelQr | null {
  const match = /^(item|container):(\d+)$/.exec(raw.trim())
  if (!match) return null
  const id = Number(match[2])
  if (!Number.isSafeInteger(id) || id <= 0) return null
  return { kind: match[1] as LabelTemplateKind, id }
}

function formatDate(raw: string): string {
  if (!raw) return ''
  const date = new Date(raw)
  if (Number.isNaN(date.getTime())) return raw
  return date.toLocaleString('zh-CN', { hour12: false })
}

function translateOr(t: TranslateFn, key: string, fallback: string): string {
  const value = t(key)
  return value && value !== key ? value : fallback
}

export function resolveLabelValues(
  target: LabelTarget,
  t: TranslateFn,
): Record<string, string> {
  if (target.kind === 'item') {
    const item = target.item
    const status = translateOr(t, `item.status.item.${item.status}`, item.status || '')
    const outbound = translateOr(
      t,
      `item.status.outbound.${item.outbound_status}`,
      item.outbound_status || '',
    )
    return {
      'item.uid': item.uid || '',
      'item.uid_short': (item.uid || '').slice(-8),
      'item.class_name': item.item_class?.name || '',
      'item.class_description': item.item_class?.description || '',
      'item.remark': item.remark || '',
      'item.container_path': item.container?.path || '',
      'item.status': status,
      'item.outbound_status': outbound,
      'item.created_at': formatDate(item.created_at),
    }
  }
  const container = target.container
  return {
    'container.name': container.name || '',
    'container.type_name': container.type_name || '',
    'container.path': container.path || '',
    'container.description': container.description || '',
    'container.created_at': formatDate(container.created_at),
  }
}

const SAMPLE_ITEM: Item = {
  id: 1024,
  workspace_id: 1,
  uid: 'ARS26-SAMPLE-01024',
  item_class: {
    id: 1,
    name: '棘轮扳手',
    description: '铬钒钢棘轮扳手，1/2 英寸驱动',
    status: 'normal',
    unit_price_cents: 0,
    has_preview: false,
  },
  remark: '常用工具',
  status: 'normal',
  display_status: 'normal',
  root_status: 'normal',
  container: { id: 2, name: '工具柜', path: '工作间 / 工具柜 / 第二层' },
  outbound_status: 'in_stock',
  attached_to: null,
  children_count: 0,
  created_at: '2026-01-08T09:30:00Z',
  updated_at: '2026-01-08T09:30:00Z',
}

const SAMPLE_CONTAINER: ContainerLabelTarget = {
  id: 2048,
  name: '精密工具柜',
  type_name: '工具柜',
  path: '工作间 / 精密工具柜',
  description: '用于存放精密工具和量具',
  created_at: '2026-01-08T09:30:00Z',
}

export function sampleLabelTarget(kind: LabelTemplateKind): LabelTarget {
  return kind === 'container'
    ? { kind: 'container', container: { ...SAMPLE_CONTAINER } }
    : { kind: 'item', item: SAMPLE_ITEM }
}

function wrapLines(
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

function drawTextElement(
  ctx: CanvasRenderingContext2D,
  el: Extract<LabelTemplateElement, { type: 'text' }>,
  text: string,
  scale = 1,
): void {
  const fontSize = Math.max(6, el.font_size) * scale
  const lineHeight = Math.max(fontSize + scale, Math.round(fontSize * 1.25))
  const maxLines = Math.max(1, Math.floor((el.height * scale) / lineHeight))
  ctx.fillStyle = '#000000'
  ctx.textBaseline = 'top'
  ctx.textAlign = el.align as LabelTemplateTextAlign
  ctx.font = `${el.bold ? '700' : '400'} ${fontSize}px ${LABEL_FONT_FAMILY}`

  const lines = wrapLines(ctx, text, el.width * scale, maxLines)
  const anchorX =
    (el.align === 'left' ? el.x : el.align === 'right' ? el.x + el.width : el.x + el.width / 2) *
    scale
  let y = el.y * scale
  const maxY = (el.y + el.height) * scale
  for (const line of lines) {
    if (y + lineHeight > maxY + scale * 0.5) break
    ctx.fillText(line, anchorX, y)
    y += lineHeight
  }
}

function drawQrElement(
  ctx: CanvasRenderingContext2D,
  el: Extract<LabelTemplateElement, { type: 'qrcode' }>,
  text: string,
  scale = 1,
): void {
  const qr = qrcode(0, QR_ECC)
  qr.addData(text)
  qr.make()
  const count = qr.getModuleCount()
  const modules = count + QR_QUIET_MODULES * 2
  const moduleSize = Math.max(1, Math.floor(el.size / modules))
  const size = modules * moduleSize
  const left = el.x + Math.floor((el.size - size) / 2)
  const top = el.y + Math.floor((el.size - size) / 2)

  ctx.fillStyle = '#ffffff'
  ctx.fillRect(left * scale, top * scale, size * scale, size * scale)
  ctx.fillStyle = '#000000'
  for (let row = 0; row < count; row++) {
    for (let col = 0; col < count; col++) {
      if (!qr.isDark(row, col)) continue
      const x = (left + (col + QR_QUIET_MODULES) * moduleSize) * scale
      const y = (top + (row + QR_QUIET_MODULES) * moduleSize) * scale
      ctx.fillRect(x, y, moduleSize * scale, moduleSize * scale)
    }
  }
}

const imageCache = new Map<string, Promise<HTMLImageElement>>()

function loadBackgroundImage(src: string): Promise<HTMLImageElement> {
  const cached = imageCache.get(src)
  if (cached) return cached
  const promise = new Promise<HTMLImageElement>((resolve, reject) => {
    const image = new Image()
    image.decoding = 'async'
    image.onload = () => resolve(image)
    image.onerror = () => {
      imageCache.delete(src)
      reject(new Error('LABEL_BACKGROUND_UNAVAILABLE'))
    }
    image.src = src
  })
  imageCache.set(src, promise)
  return promise
}

export type LabelTemplateRenderInput = Pick<
  LabelTemplate,
  'paper_size' | 'orientation' | 'elements'
> &
  Partial<Pick<LabelTemplate, 'background' | 'workspace_id' | 'id' | 'updated_at'>>

export interface RenderLabelTemplateOptions {
  /** 显式指定背景图地址；null 表示强制无背景，undefined 表示按模版配置自动解析。 */
  backgroundUrl?: string | null
}

async function resolveBackgroundSrc(
  template: LabelTemplateRenderInput,
  orientation: LabelTemplateOrientation,
  options?: RenderLabelTemplateOptions,
): Promise<string> {
  if (options && Object.prototype.hasOwnProperty.call(options, 'backgroundUrl')) {
    return options.backgroundUrl ?? ''
  }
  const background = template.background
  if (!background || background.kind === 'none') return ''
  if (background.kind === 'builtin') {
    const url = builtinBackgroundUrl(background.builtin, orientation)
    if (!url) throw new Error('LABEL_BACKGROUND_UNAVAILABLE')
    return url
  }
  if (
    background.kind === 'upload' &&
    template.workspace_id &&
    template.id
  ) {
    const rawUrl = labelTemplateBackgroundUrl(
      template.workspace_id,
      template.id,
      template.updated_at,
    )
    return await resolveAssetUrl(rawUrl)
  }
  return ''
}

/**
 * 将模版和实体数据渲染为逻辑方向预览图和 96×240 打印位图。
 * 横向模版在生成打印位图前按顺时针旋转 90°。
 */
export async function renderLabelTemplate(
  template: LabelTemplateRenderInput,
  target: LabelTarget,
  t: TranslateFn = (key) => key,
  options?: RenderLabelTemplateOptions,
): Promise<RenderedLabel> {
  if (typeof document === 'undefined') {
    throw new Error('LABEL_RENDER_UNAVAILABLE')
  }
  const logical = canvasSizeFor(template.paper_size, template.orientation)
  const backgroundSrc = await resolveBackgroundSrc(template, template.orientation, options)
  const backgroundImage = backgroundSrc ? await loadBackgroundImage(backgroundSrc) : null
  await ensureLabelFont()

  const hiCanvas = document.createElement('canvas')
  hiCanvas.width = logical.width * RENDER_SCALE
  hiCanvas.height = logical.height * RENDER_SCALE
  const hiCtx = hiCanvas.getContext('2d', { willReadFrequently: true })
  if (!hiCtx) throw new Error('LABEL_CANVAS_UNAVAILABLE')

  hiCtx.fillStyle = '#ffffff'
  hiCtx.fillRect(0, 0, hiCanvas.width, hiCanvas.height)
  if (backgroundImage) {
    hiCtx.imageSmoothingEnabled = false
    hiCtx.drawImage(backgroundImage, 0, 0, hiCanvas.width, hiCanvas.height)
  }

  const qrText = buildLabelQrText(
    target.kind,
    target.kind === 'item' ? target.item.id : target.container.id,
  )
  const values = resolveLabelValues(target, t)
  const elements = template.elements || []

  // 矢量文字在高分辨率画布绘制（4 倍），避免低分辨率直接栅格化导致笔画断裂。
  for (const el of elements) {
    if (el.type === 'text') {
      drawTextElement(hiCtx, el, values[el.variable] ?? '', RENDER_SCALE)
    }
  }

  // 高分辨率纯黑白预览：文字由矢量字体 4 倍绘制后二值化，二维码按点阵对齐绘制。
  const previewCanvas = monochromatizeCanvas(hiCanvas)
  const previewCtx = previewCanvas.getContext('2d')
  if (!previewCtx) throw new Error('LABEL_CANVAS_UNAVAILABLE')
  for (const el of elements) {
    if (el.type === 'qrcode') {
      drawQrElement(previewCtx, el, qrText, RENDER_SCALE)
    }
  }
  const previewUrl = previewCanvas.toDataURL('image/png')

  // 打印位图：先降采样到逻辑分辨率再二值化，字形较直接 1 倍绘制更完整。
  const logicalCanvas = document.createElement('canvas')
  logicalCanvas.width = logical.width
  logicalCanvas.height = logical.height
  const logicalCtx = logicalCanvas.getContext('2d', { willReadFrequently: true })
  if (!logicalCtx) throw new Error('LABEL_CANVAS_UNAVAILABLE')
  logicalCtx.imageSmoothingEnabled = true
  logicalCtx.imageSmoothingQuality = 'high'
  logicalCtx.drawImage(hiCanvas, 0, 0, logical.width, logical.height)

  const monochromeCanvas = monochromatizeCanvas(logicalCanvas)
  const printCtx = monochromeCanvas.getContext('2d')
  if (!printCtx) throw new Error('LABEL_CANVAS_UNAVAILABLE')
  for (const el of elements) {
    if (el.type === 'qrcode') {
      drawQrElement(printCtx, el, qrText, 1)
    }
  }

  let printCanvas = monochromeCanvas
  if (template.orientation === 'landscape') {
    printCanvas = rotateCanvasClockwise(monochromeCanvas)
  }
  const raster = rasterizeCanvas(printCanvas)
  return {
    ...raster,
    previewUrl,
    logicalWidth: logical.width,
    logicalHeight: logical.height,
    qrText,
  }
}

export function isQrElement(
  el: LabelTemplateElement,
): el is Extract<LabelTemplateElement, { type: 'qrcode' }> {
  return el.type === 'qrcode'
}

export function isTextElement(
  el: LabelTemplateElement,
): el is Extract<LabelTemplateElement, { type: 'text' }> {
  return el.type === 'text'
}

export function hasQrElement(elements: LabelTemplateElement[]): boolean {
  return elements.some((el) => el.type === 'qrcode')
}

export function createElementId(prefix: string): string {
  if (typeof crypto !== 'undefined' && typeof crypto.randomUUID === 'function') {
    return `${prefix}-${crypto.randomUUID()}`
  }
  return `${prefix}-${Date.now()}-${Math.random().toString(36).slice(2, 8)}`
}

export { LABEL_WIDTH_PX, LABEL_HEIGHT_PX }
