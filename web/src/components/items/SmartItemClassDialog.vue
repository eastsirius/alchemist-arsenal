<template>
  <el-dialog
    :model-value="modelValue"
    :title="t('smartItemClass.dialogTitle')"
    width="min(680px, 94vw)"
    top="5vh"
    class="arsenal-dialog smart-dialog"
    append-to-body
    :close-on-click-modal="!parsing"
    :close-on-press-escape="!parsing"
    :show-close="!parsing"
    @update:model-value="handleVisibleChange"
  >
    <p class="smart-intro">{{ t('smartItemClass.dialogHint') }}</p>

    <div class="smart-section">
      <div class="smart-label-row">
        <span class="smart-label">{{ t('smartItemClass.textLabel') }}</span>
        <span class="smart-hint">{{ t('smartItemClass.textHint') }}</span>
      </div>
      <el-input
        v-model="text"
        type="textarea"
        :rows="6"
        maxlength="10000"
        show-word-limit
        :disabled="parsing"
        :placeholder="t('smartItemClass.textPlaceholder')"
      />
    </div>

    <div class="smart-section">
      <div class="smart-label-row">
        <span class="smart-label">{{ t('smartItemClass.imagesLabel') }}</span>
        <span class="smart-hint">{{ t('smartItemClass.imagesHint') }}</span>
      </div>
      <div
        class="image-area"
        :class="{ dragging }"
        @dragover.prevent="dragging = true"
        @dragleave.prevent="dragging = false"
        @drop.prevent="onDrop"
      >
        <div v-for="image in images" :key="image.id" class="image-item">
          <img v-if="image.previewUrl" :src="image.previewUrl" :alt="image.file.name" />
          <div v-else class="image-long-placeholder">
            <el-icon :size="24"><Document /></el-icon>
            <span>{{ t('smartItemClass.longImageBadge') }}</span>
          </div>
          <button
            type="button"
            class="image-remove"
            :disabled="parsing"
            :aria-label="t('smartItemClass.removeImage')"
            @click="removeImage(image.id)"
          >
            <el-icon><Close /></el-icon>
          </button>
          <span class="image-name">{{ image.file.name }}</span>
        </div>
        <button
          v-if="images.length < MAX_IMAGES"
          type="button"
          class="image-add"
          :disabled="parsing"
          @click="pickImages"
        >
          <el-icon :size="22"><Plus /></el-icon>
          <span>{{ t('smartItemClass.addImages') }}</span>
          <small>{{ images.length }}/{{ MAX_IMAGES }}</small>
        </button>
        <input
          ref="fileInput"
          type="file"
          accept="image/png,image/jpeg,image/webp"
          multiple
          hidden
          @change="onFilesChange"
        />
      </div>
      <p v-if="hasLongScreenshot" class="smart-long-hint">
        {{ t('smartItemClass.longImageHint') }}
      </p>
    </div>

    <div v-if="parsing && activeTaskId" class="smart-task">
      <el-progress :percentage="progressPercent" :stroke-width="8" :show-text="false" />
      <div class="smart-task-text">
        <span>{{ taskStageText }}</span>
        <span v-if="taskProgress.total_batches > 0">
          {{ t('smartItemClass.taskBatchProgress', {
            processed: taskProgress.processed_batches,
            total: taskProgress.total_batches,
          }) }}
        </span>
      </div>
    </div>

    <el-alert
      v-if="errorText"
      :title="errorText"
      type="error"
      :closable="false"
      show-icon
      class="smart-alert"
    />

    <template #footer>
      <el-button :disabled="parsing" @click="close">{{ t('common.cancel') }}</el-button>
      <el-button v-if="activeTaskId" :loading="cancelling" @click="cancelActiveTask">
        {{ t('smartItemClass.cancelParse') }}
      </el-button>
      <el-button
        type="primary"
        :loading="parsing"
        :disabled="!hasInput || parsing"
        @click="parse"
      >
        {{ parsing ? parsingText : t('smartItemClass.parse') }}
      </el-button>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, reactive, ref, watch } from 'vue'
import { ElMessage } from 'element-plus'
import { Close, Document, Plus } from '@element-plus/icons-vue'
import { useI18n } from 'vue-i18n'
import { errorCode, errorMessage } from '@/api/client'
import { smartItemClassesApi } from '@/api/llm'
import type {
  SmartItemClassParseResult,
  SmartItemClassTask,
  SmartItemClassTaskProgress,
  SmartItemClassTaskStage,
} from '@/api/types'
import { isLongScreenshot, readImageDimensions } from '@/utils/imageDimensions'
import type { SmartItemClassPrefill } from './smartPrefill'

const MAX_IMAGES = 4
const MAX_IMAGE_BYTES = 64 * 1024 * 1024
const MAX_PARSE_DIMENSION = 2048
const ALLOWED_TYPES = ['image/png', 'image/jpeg', 'image/webp']
const ALLOWED_EXTENSIONS = /\.(png|jpe?g|webp)$/i
const TASK_POLL_INTERVAL = 1000

const props = defineProps<{
  modelValue: boolean
  workspaceId: number
}>()

const emit = defineEmits<{
  (e: 'update:modelValue', value: boolean): void
  (e: 'parsed', payload: SmartItemClassPrefill): void
}>()

interface UploadImage {
  id: number
  file: File
  previewUrl: string | null
  longScreenshot: boolean
}

class TaskCancelledError extends Error {}

const { t } = useI18n()
const text = ref('')
const images = ref<UploadImage[]>([])
const fileInput = ref<HTMLInputElement | null>(null)
const parsing = ref(false)
const cancelling = ref(false)
const dragging = ref(false)
const errorText = ref('')
const activeTaskId = ref<string | null>(null)
const taskStage = ref<SmartItemClassTaskStage>('preparing')
const taskProgress = reactive<SmartItemClassTaskProgress>({
  total_frames: 0,
  processed_frames: 0,
  total_batches: 0,
  processed_batches: 0,
})
let nextImageId = 1
let runToken = 0

const hasInput = computed(() => text.value.trim().length > 0 || images.value.length > 0)
const hasLongScreenshot = computed(() => images.value.some((image) => image.longScreenshot))
const parsingText = computed(() =>
  hasLongScreenshot.value || activeTaskId.value
    ? t('smartItemClass.parsingLong')
    : t('smartItemClass.parsing'),
)
const progressPercent = computed(() => {
  switch (taskStage.value) {
    case 'preparing':
      return 2
    case 'slicing':
      return 8
    case 'extracting':
      if (taskProgress.total_batches > 0) {
        const ratio = taskProgress.processed_batches / taskProgress.total_batches
        return Math.min(92, Math.round(10 + ratio * 80))
      }
      return 15
    case 'merging':
      return 95
    case 'done':
      return 100
    default:
      return 0
  }
})
const taskStageText = computed(() => {
  switch (taskStage.value) {
    case 'preparing':
      return t('smartItemClass.stagePreparing')
    case 'slicing':
      return t('smartItemClass.stageSlicing')
    case 'extracting':
      return t('smartItemClass.stageExtracting')
    case 'merging':
      return t('smartItemClass.stageMerging')
    case 'done':
      return t('smartItemClass.stageDone')
    default:
      return ''
  }
})

function resetTaskState() {
  activeTaskId.value = null
  taskStage.value = 'preparing'
  taskProgress.total_frames = 0
  taskProgress.processed_frames = 0
  taskProgress.total_batches = 0
  taskProgress.processed_batches = 0
}

function revokeImages() {
  for (const image of images.value) {
    if (image.previewUrl) {
      URL.revokeObjectURL(image.previewUrl)
    }
  }
  images.value = []
}

function cancelRemoteTask(taskId: string) {
  void smartItemClassesApi.cancelTask(props.workspaceId, taskId).catch(() => undefined)
}

function abortActiveTask() {
  runToken += 1
  if (activeTaskId.value) {
    const taskId = activeTaskId.value
    activeTaskId.value = null
    cancelRemoteTask(taskId)
  }
  resetTaskState()
  parsing.value = false
  cancelling.value = false
}

function reset() {
  abortActiveTask()
  revokeImages()
  text.value = ''
  errorText.value = ''
  dragging.value = false
}

watch(
  () => props.modelValue,
  (visible) => {
    if (visible) {
      reset()
    } else {
      abortActiveTask()
      revokeImages()
    }
  },
)

onBeforeUnmount(() => {
  abortActiveTask()
  revokeImages()
})

function handleVisibleChange(value: boolean) {
  if (!value && parsing.value) return
  emit('update:modelValue', value)
}

function pickImages() {
  if (parsing.value) return
  fileInput.value?.click()
}

function isAllowedImage(file: File): boolean {
  if (file.type) return ALLOWED_TYPES.includes(file.type)
  return ALLOWED_EXTENSIONS.test(file.name)
}

async function addFiles(fileList: FileList | File[]) {
  errorText.value = ''
  const incoming = Array.from(fileList)
  for (const file of incoming) {
    if (images.value.length >= MAX_IMAGES) {
      ElMessage.warning(t('smartItemClass.tooManyImages', { max: MAX_IMAGES }))
      break
    }
    if (!isAllowedImage(file)) {
      ElMessage.error(t('smartItemClass.imageTypeInvalid', { name: file.name }))
      continue
    }
    if (file.size > MAX_IMAGE_BYTES) {
      ElMessage.error(t('smartItemClass.imageTooLarge', { name: file.name }))
      continue
    }
    const dimensions = await readImageDimensions(file)
    const long = dimensions ? isLongScreenshot(dimensions.width, dimensions.height) : false
    images.value.push({
      id: nextImageId++,
      file,
      longScreenshot: long,
      previewUrl: long ? null : URL.createObjectURL(file),
    })
  }
}

function onFilesChange(event: Event) {
  const input = event.target as HTMLInputElement
  if (input.files) {
    void addFiles(input.files)
  }
  input.value = ''
}

function onDrop(event: DragEvent) {
  dragging.value = false
  if (parsing.value) return
  if (event.dataTransfer?.files) {
    void addFiles(event.dataTransfer.files)
  }
}

function removeImage(id: number) {
  if (parsing.value) return
  const index = images.value.findIndex((image) => image.id === id)
  if (index < 0) return
  const previewUrl = images.value[index].previewUrl
  if (previewUrl) URL.revokeObjectURL(previewUrl)
  images.value.splice(index, 1)
}

function base64ToFile(dataBase64: string, mime: string): File {
  const binary = atob(dataBase64)
  const bytes = new Uint8Array(binary.length)
  for (let i = 0; i < binary.length; i += 1) {
    bytes[i] = binary.charCodeAt(i)
  }
  const extension = mime === 'image/png' ? 'png' : mime === 'image/webp' ? 'webp' : 'jpg'
  return new File([bytes], `smart-preview.${extension}`, { type: mime })
}

function loadImageElement(file: File): Promise<HTMLImageElement> {
  return new Promise((resolve, reject) => {
    const url = URL.createObjectURL(file)
    const image = new Image()
    image.onload = () => {
      URL.revokeObjectURL(url)
      resolve(image)
    }
    image.onerror = () => {
      URL.revokeObjectURL(url)
      reject(new Error('image load failed'))
    }
    image.src = url
  })
}

async function shrinkImageForParse(file: File): Promise<File> {
  const dimensions = await readImageDimensions(file)
  if (
    dimensions &&
    dimensions.width <= MAX_PARSE_DIMENSION &&
    dimensions.height <= MAX_PARSE_DIMENSION
  ) {
    return file
  }
  let image: HTMLImageElement
  try {
    image = await loadImageElement(file)
  } catch {
    return file
  }
  const width = image.naturalWidth
  const height = image.naturalHeight
  if (width <= MAX_PARSE_DIMENSION && height <= MAX_PARSE_DIMENSION) {
    return file
  }
  const ratio = Math.min(MAX_PARSE_DIMENSION / width, MAX_PARSE_DIMENSION / height)
  const targetWidth = Math.max(1, Math.round(width * ratio))
  const targetHeight = Math.max(1, Math.round(height * ratio))
  const canvas = document.createElement('canvas')
  canvas.width = targetWidth
  canvas.height = targetHeight
  const ctx = canvas.getContext('2d')
  if (!ctx) return file
  ctx.fillStyle = '#ffffff'
  ctx.fillRect(0, 0, targetWidth, targetHeight)
  ctx.imageSmoothingEnabled = true
  ctx.imageSmoothingQuality = 'high'
  ctx.drawImage(image, 0, 0, targetWidth, targetHeight)
  const blob = await new Promise<Blob | null>((resolve) => {
    canvas.toBlob((result) => resolve(result), 'image/jpeg', 0.9)
  })
  if (!blob || blob.size > MAX_IMAGE_BYTES) return file
  const baseName = file.name.replace(/\.[^.]+$/, '') || 'image'
  return new File([blob], `${baseName}.jpg`, { type: 'image/jpeg' })
}

function applyTaskState(task: SmartItemClassTask) {
  taskStage.value = task.stage
  taskProgress.total_frames = task.progress?.total_frames ?? 0
  taskProgress.processed_frames = task.progress?.processed_frames ?? 0
  taskProgress.total_batches = task.progress?.total_batches ?? 0
  taskProgress.processed_batches = task.progress?.processed_batches ?? 0
}

function delay(ms: number) {
  return new Promise((resolve) => window.setTimeout(resolve, ms))
}

async function runParseTask(
  parseFiles: File[],
  trimmedText: string,
  token: number,
): Promise<SmartItemClassParseResult> {
  const submitted = await smartItemClassesApi.submitTask(props.workspaceId, {
    text: trimmedText,
    images: parseFiles,
  })
  if (token !== runToken) {
    cancelRemoteTask(submitted.task_id)
    throw new TaskCancelledError()
  }
  activeTaskId.value = submitted.task_id
  applyTaskState(submitted)
  let task = submitted
  while (task.status === 'pending' || task.status === 'running') {
    await delay(TASK_POLL_INTERVAL)
    if (token !== runToken) throw new TaskCancelledError()
    task = await smartItemClassesApi.getTask(props.workspaceId, task.task_id)
    if (token !== runToken) throw new TaskCancelledError()
    applyTaskState(task)
  }
  if (task.status === 'succeeded' && task.result) {
    return task.result
  }
  if (task.status === 'cancelled') {
    throw new TaskCancelledError()
  }
  throw new Error(task.error?.message || t('smartItemClass.taskFailed'))
}

function finishParsed(
  result: SmartItemClassParseResult,
  trimmedText: string,
  originals: File[],
) {
  activeTaskId.value = null
  const previewFile =
    result.preview?.available && result.preview.mime && result.preview.data_base64
      ? base64ToFile(result.preview.data_base64, result.preview.mime)
      : null
  emit('parsed', {
    fields: result.class,
    warnings: result.warnings || [],
    text: trimmedText,
    images: originals,
    previewFile,
  })
  close()
}

async function parse() {
  if (parsing.value) return
  const trimmedText = text.value.trim()
  const originals = images.value.map((image) => image.file)
  if (!trimmedText && originals.length === 0) {
    errorText.value = t('smartItemClass.inputRequired')
    return
  }
  errorText.value = ''
  parsing.value = true
  const token = ++runToken
  try {
    if (hasLongScreenshot.value) {
      const parseImages: File[] = []
      for (const image of images.value) {
        parseImages.push(
          image.longScreenshot ? image.file : await shrinkImageForParse(image.file),
        )
      }
      if (token !== runToken) throw new TaskCancelledError()
      const result = await runParseTask(parseImages, trimmedText, token)
      if (token !== runToken) throw new TaskCancelledError()
      finishParsed(result, trimmedText, originals)
      return
    }
    const parseImages = await Promise.all(originals.map((file) => shrinkImageForParse(file)))
    if (token !== runToken) throw new TaskCancelledError()
    let result: SmartItemClassParseResult
    try {
      result = await smartItemClassesApi.parse(
        props.workspaceId,
        { text: trimmedText, images: parseImages },
        { timeoutMs: 310000 },
      )
    } catch (err) {
      if (errorCode(err) === 'SMART_ITEM_CLASS_LONG_IMAGE_REQUIRES_TASK') {
        const taskResult = await runParseTask(parseImages, trimmedText, token)
        if (token !== runToken) throw new TaskCancelledError()
        finishParsed(taskResult, trimmedText, originals)
        return
      }
      throw err
    }
    if (token !== runToken) throw new TaskCancelledError()
    finishParsed(result, trimmedText, originals)
  } catch (err) {
    if (!(err instanceof TaskCancelledError) && token === runToken) {
      errorText.value = errorMessage(err)
    }
  } finally {
    if (token === runToken) {
      parsing.value = false
      cancelling.value = false
      resetTaskState()
    }
  }
}

async function cancelActiveTask() {
  const taskId = activeTaskId.value
  if (!taskId) return
  cancelling.value = true
  runToken += 1
  activeTaskId.value = null
  parsing.value = false
  resetTaskState()
  try {
    await smartItemClassesApi.cancelTask(props.workspaceId, taskId)
  } catch {
    // 任务可能已完成或过期，忽略取消失败
  } finally {
    cancelling.value = false
  }
}

function close() {
  emit('update:modelValue', false)
}
</script>

<style scoped>
.smart-intro {
  margin: 0 0 14px;
  color: var(--text-2);
  font-size: 12px;
  line-height: 1.6;
}

.smart-section {
  margin-bottom: 16px;
}

.smart-label-row {
  display: flex;
  flex-wrap: wrap;
  align-items: baseline;
  justify-content: space-between;
  gap: 8px;
  margin-bottom: 8px;
}

.smart-label {
  font-size: 13px;
  font-weight: 600;
}

.smart-hint {
  color: var(--text-3);
  font-size: 12px;
}

.image-area {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
  padding: 10px;
  border: 1px dashed var(--border-strong);
  border-radius: 12px;
  background: var(--surface);
  transition: border-color 0.15s ease, background 0.15s ease;
}

.image-area.dragging {
  border-color: var(--brass);
  background: var(--brass-tint);
}

.image-item {
  position: relative;
  display: flex;
  flex-direction: column;
  gap: 4px;
  width: 104px;
}

.image-item img,
.image-long-placeholder {
  display: block;
  width: 104px;
  height: 104px;
  border: 1px solid var(--border);
  border-radius: 10px;
  background: var(--subtle);
}

.image-item img {
  object-fit: cover;
}

.image-long-placeholder {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 4px;
  color: var(--text-2);
  font-size: 12px;
}

.image-name {
  overflow: hidden;
  color: var(--text-3);
  font-size: 11px;
  white-space: nowrap;
  text-overflow: ellipsis;
}

.image-remove {
  position: absolute;
  top: 4px;
  right: 4px;
  display: grid;
  place-items: center;
  width: 22px;
  height: 22px;
  padding: 0;
  border: none;
  border-radius: 50%;
  background: rgba(20, 16, 10, 0.72);
  color: #fff8e7;
  cursor: pointer;
}

.image-remove:hover {
  background: var(--danger);
}

.image-add {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 4px;
  width: 104px;
  height: 104px;
  padding: 6px;
  border: 1px dashed var(--border-strong);
  border-radius: 10px;
  background: transparent;
  color: var(--text-2);
  font-size: 12px;
  cursor: pointer;
  transition: border-color 0.15s ease, color 0.15s ease;
}

.image-add:hover:not(:disabled) {
  border-color: var(--brass);
  color: var(--brass);
}

.image-add small {
  color: var(--text-3);
  font-size: 10px;
}

.image-add:disabled,
.image-remove:disabled {
  cursor: default;
  opacity: 0.6;
}

.smart-long-hint {
  margin: 8px 0 0;
  color: var(--brass);
  font-size: 12px;
  line-height: 1.5;
}

.smart-task {
  margin-top: 4px;
}

.smart-task-text {
  display: flex;
  justify-content: space-between;
  gap: 8px;
  margin-top: 6px;
  color: var(--text-2);
  font-size: 12px;
}

.smart-alert {
  margin-top: 12px;
}

@media (max-width: 560px) {
  .image-item,
  .image-item img,
  .image-long-placeholder,
  .image-add {
    width: 88px;
  }

  .image-item img,
  .image-long-placeholder,
  .image-add {
    height: 88px;
  }
}
</style>
