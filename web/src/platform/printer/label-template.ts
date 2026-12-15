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
import {
  LABEL_HEIGHT_PX,
  LABEL_WIDTH_PX,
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

const FONT_FAMILY =
  '"PingFang SC", "Noto Sans SC", "Microsoft YaHei", "Source Han Sans SC", sans-serif'
const QR_ECC = 'M' as const
const QR_QUIET_MODULES = 2

export interface LabelVariableDefinition {
  key: string
  labelKey: string
}

export const ITEM_VARIABLES: LabelVariableDefinition[] = [
  { key: 'item.uid', labelKey: 'labelTemplate.variables.itemUid' },
  { key: 'item.uid_short', labelKey: 'labelTemplate.variables.itemUidShort' },
  { key: 'item.class_name', labelKey: 'labelTemplate.variables.itemClassName' },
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
): void {
  const fontSize = Math.max(6, el.font_size)
  const lineHeight = Math.max(fontSize + 1, Math.round(fontSize * 1.25))
  const maxLines = Math.max(1, Math.floor(el.height / lineHeight))
  ctx.fillStyle = '#000000'
  ctx.textBaseline = 'top'
  ctx.textAlign = el.align as LabelTemplateTextAlign
  ctx.font = `${el.bold ? '700' : '400'} ${fontSize}px ${FONT_FAMILY}`

  const lines = wrapLines(ctx, text, el.width, maxLines)
  const anchorX =
    el.align === 'left' ? el.x : el.align === 'right' ? el.x + el.width : el.x + el.width / 2
  let y = el.y
  for (const line of lines) {
    if (y + lineHeight > el.y + el.height + 0.5) break
    ctx.fillText(line, anchorX, y)
    y += lineHeight
  }
}

function drawQrElement(
  ctx: CanvasRenderingContext2D,
  el: Extract<LabelTemplateElement, { type: 'qrcode' }>,
  text: string,
): void {
  const qr = qrcode(0, QR_ECC)
  qr.addData(text)
  qr.make()
  const count = qr.getModuleCount()
  const modules = count + QR_QUIET_MODULES * 2
  const scale = Math.max(1, Math.floor(el.size / modules))
  const size = modules * scale
  const left = el.x + Math.floor((el.size - size) / 2)
  const top = el.y + Math.floor((el.size - size) / 2)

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
}

/**
 * 将模版和实体数据渲染为逻辑方向预览图和 96×240 打印位图。
 * 横向模版在生成打印位图前按顺时针旋转 90°。
 */
export function renderLabelTemplate(
  template: Pick<LabelTemplate, 'paper_size' | 'orientation' | 'elements'>,
  target: LabelTarget,
  t: TranslateFn = (key) => key,
): RenderedLabel {
  if (typeof document === 'undefined') {
    throw new Error('LABEL_RENDER_UNAVAILABLE')
  }
  const logical = canvasSizeFor(template.paper_size, template.orientation)
  const canvas = document.createElement('canvas')
  canvas.width = logical.width
  canvas.height = logical.height
  const ctx = canvas.getContext('2d', { willReadFrequently: true })
  if (!ctx) throw new Error('LABEL_CANVAS_UNAVAILABLE')

  ctx.fillStyle = '#ffffff'
  ctx.fillRect(0, 0, logical.width, logical.height)

  const qrText = buildLabelQrText(target.kind, target.kind === 'item' ? target.item.id : target.container.id)
  const values = resolveLabelValues(target, t)

  for (const el of template.elements || []) {
    if (el.type === 'qrcode') {
      drawQrElement(ctx, el, qrText)
    } else if (el.type === 'text') {
      drawTextElement(ctx, el, values[el.variable] ?? '')
    }
  }

  const previewUrl = canvas.toDataURL('image/png')
  let printCanvas = canvas
  if (template.orientation === 'landscape') {
    printCanvas = rotateCanvasClockwise(canvas)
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
