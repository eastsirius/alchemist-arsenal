<template>
  <el-dialog
    :model-value="modelValue"
    :title="t('smartItemClass.dialogTitle')"
    width="min(680px, 94vw)"
    top="5vh"
    class="arsenal-dialog smart-dialog"
    append-to-body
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
          <img :src="image.previewUrl" :alt="image.file.name" />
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
      <el-button
        type="primary"
        :loading="parsing"
        :disabled="!hasInput || parsing"
        @click="parse"
      >
        {{ parsing ? t('smartItemClass.parsing') : t('smartItemClass.parse') }}
      </el-button>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import { ElMessage } from 'element-plus'
import { Close, Plus } from '@element-plus/icons-vue'
import { useI18n } from 'vue-i18n'
import { errorMessage } from '@/api/client'
import { smartItemClassesApi } from '@/api/llm'
import type { SmartItemClassPrefill } from './smartPrefill'

const MAX_IMAGES = 4
const MAX_IMAGE_BYTES = 5 * 1024 * 1024
const MAX_PARSE_DIMENSION = 2048
const ALLOWED_TYPES = ['image/png', 'image/jpeg', 'image/webp']
const ALLOWED_EXTENSIONS = /\.(png|jpe?g|webp)$/i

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
  previewUrl: string
}

const { t } = useI18n()
const text = ref('')
const images = ref<UploadImage[]>([])
const fileInput = ref<HTMLInputElement | null>(null)
const parsing = ref(false)
const dragging = ref(false)
const errorText = ref('')
let nextImageId = 1

const hasInput = computed(() => text.value.trim().length > 0 || images.value.length > 0)

function revokeImages() {
  for (const image of images.value) {
    URL.revokeObjectURL(image.previewUrl)
  }
  images.value = []
}

function reset() {
  revokeImages()
  text.value = ''
  errorText.value = ''
  parsing.value = false
  dragging.value = false
}

watch(
  () => props.modelValue,
  (visible) => {
    if (visible) {
      reset()
    } else {
      revokeImages()
    }
  },
)

onBeforeUnmount(revokeImages)

function handleVisibleChange(value: boolean) {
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

function addFiles(fileList: FileList | File[]) {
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
    images.value.push({
      id: nextImageId++,
      file,
      previewUrl: URL.createObjectURL(file),
    })
  }
}

function onFilesChange(event: Event) {
  const input = event.target as HTMLInputElement
  if (input.files) addFiles(input.files)
  input.value = ''
}

function onDrop(event: DragEvent) {
  dragging.value = false
  if (parsing.value) return
  if (event.dataTransfer?.files) addFiles(event.dataTransfer.files)
}

function removeImage(id: number) {
  if (parsing.value) return
  const index = images.value.findIndex((image) => image.id === id)
  if (index < 0) return
  URL.revokeObjectURL(images.value[index].previewUrl)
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

async function parse() {
  if (parsing.value) return
  const trimmedText = text.value.trim()
  const files = images.value.map((image) => image.file)
  if (!trimmedText && files.length === 0) {
    errorText.value = t('smartItemClass.inputRequired')
    return
  }
  errorText.value = ''
  parsing.value = true
  try {
    const parseImages = await Promise.all(files.map((file) => shrinkImageForParse(file)))
    const result = await smartItemClassesApi.parse(
      props.workspaceId,
      { text: trimmedText, images: parseImages },
      { timeoutMs: 310000 },
    )
    const previewFile =
      result.preview?.available && result.preview.mime && result.preview.data_base64
        ? base64ToFile(result.preview.data_base64, result.preview.mime)
        : null
    emit('parsed', {
      fields: result.class,
      warnings: result.warnings || [],
      text: trimmedText,
      images: files,
      previewFile,
    })
    close()
  } catch (err) {
    errorText.value = errorMessage(err)
  } finally {
    parsing.value = false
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

.image-item img {
  display: block;
  width: 104px;
  height: 104px;
  object-fit: cover;
  border: 1px solid var(--border);
  border-radius: 10px;
  background: var(--subtle);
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

.smart-alert {
  margin-top: 4px;
}

@media (max-width: 560px) {
  .image-item,
  .image-item img,
  .image-add {
    width: 88px;
  }

  .image-item img,
  .image-add {
    height: 88px;
  }
}
</style>
