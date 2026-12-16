<template>
  <div class="canvas-wrap">
    <div
      ref="stageRef"
      class="canvas-stage"
      :style="{ aspectRatio: `${logicalWidth} / ${logicalHeight}` }"
      @pointerdown="onStagePointerDown"
      @dragover.prevent
      @drop.prevent="onDrop"
    >
      <img v-if="previewUrl" class="canvas-image" :src="previewUrl" alt="" draggable="false" />
      <el-icon v-else class="is-loading canvas-loading"><Loading /></el-icon>
      <div
        v-for="el in elements"
        :key="el.id"
        class="element-box"
        :class="{ selected: el.id === selectedId, text: el.type === 'text' }"
        :style="boxStyle(el)"
        @pointerdown.stop="onElementPointerDown($event, el)"
      >
        <span class="element-tag">{{ elementTag(el) }}</span>
      </div>
      <div
        v-if="selectedElement"
        class="resize-handle"
        :style="handleStyle(selectedElement)"
        @pointerdown.stop="onResizePointerDown($event, selectedElement)"
      />
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { Loading } from '@element-plus/icons-vue'
import type {
  LabelTemplateBackground,
  LabelTemplateElement,
  LabelTemplateOrientation,
  LabelTemplatePaperSize,
} from '@/api/types'
import { canvasSizeFor, sampleLabelTarget, renderLabelTemplate } from '@/platform/printer/label-template'

const props = withDefaults(
  defineProps<{
    elements: LabelTemplateElement[]
    paperSize: LabelTemplatePaperSize
    orientation: LabelTemplateOrientation
    kind: 'item' | 'container'
    selectedId: string | null
    background?: LabelTemplateBackground
    workspaceId?: number
    templateId?: number
    updatedAt?: string
    backgroundUrl?: string | null
  }>(),
  {
    background: () => ({ kind: 'none' }),
    workspaceId: undefined,
    templateId: undefined,
    updatedAt: undefined,
    backgroundUrl: undefined,
  },
)

const emit = defineEmits<{
  (e: 'update:elements', elements: LabelTemplateElement[]): void
  (e: 'update:selectedId', id: string | null): void
  (e: 'drop-variable', payload: { variable: string; x: number; y: number }): void
}>()

const { t } = useI18n()
const stageRef = ref<HTMLElement | null>(null)

const logical = computed(() => canvasSizeFor(props.paperSize, props.orientation))
const logicalWidth = computed(() => logical.value.width)
const logicalHeight = computed(() => logical.value.height)

const previewUrl = ref('')
let generation = 0

watch(
  () => [
    props.paperSize,
    props.orientation,
    props.elements,
    props.kind,
    props.background?.kind,
    props.background?.builtin,
    props.workspaceId,
    props.templateId,
    props.updatedAt,
    props.backgroundUrl,
  ],
  async () => {
    const current = ++generation
    try {
      const options =
        props.backgroundUrl !== undefined ? { backgroundUrl: props.backgroundUrl } : undefined
      const rendered = await renderLabelTemplate(
        {
          paper_size: props.paperSize,
          orientation: props.orientation,
          elements: props.elements,
          background: props.background,
          workspace_id: props.workspaceId,
          id: props.templateId,
          updated_at: props.updatedAt,
        },
        sampleLabelTarget(props.kind),
        (key) => t(key),
        options,
      )
      if (current === generation) previewUrl.value = rendered.previewUrl
    } catch {
      if (current === generation) previewUrl.value = ''
    }
  },
  { immediate: true, deep: true },
)

const selectedElement = computed(
  () => props.elements.find((el) => el.id === props.selectedId) ?? null,
)

function elementTag(el: LabelTemplateElement): string {
  if (el.type === 'qrcode') return 'QR'
  return el.variable
}

function boxStyle(el: LabelTemplateElement): Record<string, string> {
  const width = el.type === 'text' ? el.width : el.size
  const height = el.type === 'text' ? el.height : el.size
  return {
    left: `${(el.x / logicalWidth.value) * 100}%`,
    top: `${(el.y / logicalHeight.value) * 100}%`,
    width: `${(width / logicalWidth.value) * 100}%`,
    height: `${(height / logicalHeight.value) * 100}%`,
  }
}

function handleStyle(el: LabelTemplateElement): Record<string, string> {
  const width = el.type === 'text' ? el.width : el.size
  const height = el.type === 'text' ? el.height : el.size
  return {
    left: `${((el.x + width) / logicalWidth.value) * 100}%`,
    top: `${((el.y + height) / logicalHeight.value) * 100}%`,
  }
}

function updateElement(id: string, patch: Partial<LabelTemplateElement>) {
  const next = props.elements.map((el) =>
    el.id === id ? ({ ...el, ...patch } as LabelTemplateElement) : el,
  )
  emit('update:elements', next)
}

function clamp(value: number, min: number, max: number): number {
  return Math.min(Math.max(value, min), Math.max(min, max))
}

function stageScale() {
  const rect = stageRef.value?.getBoundingClientRect()
  if (!rect) return { rect: null, scaleX: 1, scaleY: 1 }
  return {
    rect,
    scaleX: logicalWidth.value / rect.width,
    scaleY: logicalHeight.value / rect.height,
  }
}

let dragState: {
  mode: 'move' | 'resize'
  el: LabelTemplateElement
  startX: number
  startY: number
  origX: number
  origY: number
  origWidth: number
  origHeight: number
  scaleX: number
  scaleY: number
} | null = null

function onStagePointerDown() {
  emit('update:selectedId', null)
}

function onElementPointerDown(event: PointerEvent, el: LabelTemplateElement) {
  event.preventDefault()
  emit('update:selectedId', el.id)
  const { scaleX, scaleY } = stageScale()
  dragState = {
    mode: 'move',
    el,
    startX: event.clientX,
    startY: event.clientY,
    origX: el.x,
    origY: el.y,
    origWidth: el.type === 'text' ? el.width : el.size,
    origHeight: el.type === 'text' ? el.height : el.size,
    scaleX,
    scaleY,
  }
  window.addEventListener('pointermove', onPointerMove)
  window.addEventListener('pointerup', onPointerUp)
}

function onResizePointerDown(event: PointerEvent, el: LabelTemplateElement) {
  event.preventDefault()
  const { scaleX, scaleY } = stageScale()
  dragState = {
    mode: 'resize',
    el,
    startX: event.clientX,
    startY: event.clientY,
    origX: el.x,
    origY: el.y,
    origWidth: el.type === 'text' ? el.width : el.size,
    origHeight: el.type === 'text' ? el.height : el.size,
    scaleX,
    scaleY,
  }
  window.addEventListener('pointermove', onPointerMove)
  window.addEventListener('pointerup', onPointerUp)
}

function onPointerMove(event: PointerEvent) {
  if (!dragState) return
  const { el, mode, startX, startY, origX, origY, origWidth, origHeight, scaleX, scaleY } = dragState
  const dx = Math.round((event.clientX - startX) * scaleX)
  const dy = Math.round((event.clientY - startY) * scaleY)

  if (mode === 'move') {
    const x = clamp(origX + dx, 0, logicalWidth.value - origWidth)
    const y = clamp(origY + dy, 0, logicalHeight.value - origHeight)
    updateElement(el.id, { x, y } as Partial<LabelTemplateElement>)
    return
  }

  const maxWidth = logicalWidth.value - origX
  const maxHeight = logicalHeight.value - origY
  if (el.type === 'qrcode') {
    const delta = dx >= dy ? dx : dy
    const size = clamp(origWidth + delta, 25, Math.min(maxWidth, maxHeight))
    updateElement(el.id, { size } as Partial<LabelTemplateElement>)
    return
  }
  const width = clamp(origWidth + dx, 8, maxWidth)
  const height = clamp(origHeight + dy, 8, maxHeight)
  updateElement(el.id, { width, height } as Partial<LabelTemplateElement>)
}

function onPointerUp() {
  dragState = null
  window.removeEventListener('pointermove', onPointerMove)
  window.removeEventListener('pointerup', onPointerUp)
}

function onDrop(event: DragEvent) {
  const variable =
    event.dataTransfer?.getData('application/x-label-variable') ||
    event.dataTransfer?.getData('text/plain')
  if (!variable) return
  const rect = stageRef.value?.getBoundingClientRect()
  if (!rect) return
  const x = clamp(
    Math.round(((event.clientX - rect.left) / rect.width) * logicalWidth.value),
    0,
    logicalWidth.value - 8,
  )
  const y = clamp(
    Math.round(((event.clientY - rect.top) / rect.height) * logicalHeight.value),
    0,
    logicalHeight.value - 8,
  )
  emit('drop-variable', { variable, x, y })
}
</script>

<style scoped>
.canvas-wrap {
  display: grid;
  place-items: center;
  width: 100%;
  padding: 16px;
  overflow: auto;
  border: 1px solid var(--border);
  border-radius: 12px;
  background: var(--surface-2, rgba(0, 0, 0, 0.03));
}

.canvas-stage {
  position: relative;
  width: min(100%, 360px);
  max-height: 70vh;
  overflow: hidden;
  border: 1px solid var(--border-strong, var(--border));
  border-radius: 4px;
  background: #ffffff;
  box-shadow: 0 8px 24px rgba(0, 0, 0, 0.08);
  touch-action: none;
  user-select: none;
}

.canvas-loading {
  position: absolute;
  top: 50%;
  left: 50%;
  translate: -50% -50%;
  color: var(--text-3);
}

.canvas-image {
  display: block;
  width: 100%;
  height: 100%;
  image-rendering: auto;
  pointer-events: none;
}

.element-box {
  position: absolute;
  border: 1px dashed rgba(180, 120, 40, 0.85);
  background: rgba(205, 150, 60, 0.08);
  cursor: move;
  touch-action: none;
}

.element-box.selected {
  border: 1.5px solid var(--el-color-primary);
  background: rgba(64, 158, 255, 0.1);
}

.element-tag {
  position: absolute;
  top: 0;
  left: 0;
  max-width: 100%;
  padding: 1px 4px;
  overflow: hidden;
  color: #ffffff;
  font-size: 9px;
  line-height: 1.4;
  white-space: nowrap;
  text-overflow: ellipsis;
  background: rgba(160, 100, 30, 0.85);
  pointer-events: none;
}

.element-box.selected .element-tag {
  background: var(--el-color-primary);
}

.resize-handle {
  position: absolute;
  width: 12px;
  height: 12px;
  margin: -6px 0 0 -6px;
  border: 2px solid #ffffff;
  border-radius: 2px;
  background: var(--el-color-primary);
  cursor: nwse-resize;
  touch-action: none;
  z-index: 3;
}
</style>
