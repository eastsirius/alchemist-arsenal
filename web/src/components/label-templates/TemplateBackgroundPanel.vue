<template>
  <div class="background-panel">
    <div class="panel-head">
      <div class="panel-title">{{ t('labelTemplate.backgroundTitle') }}</div>
      <span class="panel-hint">
        {{ t('labelTemplate.backgroundSizeHint', { width, height }) }}
      </span>
    </div>

    <el-radio-group
      :model-value="kind"
      size="small"
      :disabled="disabled"
      @update:model-value="onKindChange"
    >
      <el-radio-button value="none">{{ t('labelTemplate.backgroundNone') }}</el-radio-button>
      <el-radio-button value="builtin">{{ t('labelTemplate.backgroundBuiltin') }}</el-radio-button>
      <el-radio-button value="upload">{{ t('labelTemplate.backgroundUpload') }}</el-radio-button>
    </el-radio-group>

    <div v-if="kind === 'builtin'" class="builtin-grid">
      <button
        v-for="entry in BUILTIN_BACKGROUNDS"
        :key="entry.key"
        type="button"
        class="builtin-item"
        :class="{ selected: builtinKey === entry.key }"
        :disabled="disabled"
        @click="selectBuiltin(entry.key)"
      >
        <img :src="builtinBackgroundUrl(entry.key, orientation)" :alt="t(entry.labelKey)" />
        <span>{{ t(entry.labelKey) }}</span>
      </button>
    </div>

    <div v-else-if="kind === 'upload'" class="upload-area">
      <div v-if="uploadPreviewUrl" class="upload-preview">
        <img :src="uploadPreviewUrl" alt="" />
      </div>
      <div v-else class="upload-empty">
        {{ t('labelTemplate.backgroundUploadEmpty') }}
      </div>
      <div class="upload-actions">
        <el-button size="small" :disabled="disabled" @click="chooseFile">
          {{ uploadPreviewUrl ? t('labelTemplate.backgroundReplace') : t('labelTemplate.backgroundChoose') }}
        </el-button>
        <el-button
          v-if="uploadPreviewUrl"
          size="small"
          plain
          type="danger"
          :disabled="disabled"
          @click="$emit('remove-background')"
        >
          {{ t('labelTemplate.backgroundRemove') }}
        </el-button>
        <span v-if="uploadName" class="upload-name">{{ uploadName }}</span>
      </div>
      <p class="panel-hint">
        {{ t('labelTemplate.backgroundUploadHint', { width, height }) }}
      </p>
      <input
        ref="fileInput"
        class="file-input"
        type="file"
        accept="image/png,image/jpeg,image/webp"
        @change="onFileChange"
      />
    </div>

    <el-alert v-if="errorText" :title="errorText" type="error" :closable="false" show-icon />

    <p v-if="kind !== 'none'" class="panel-hint">
      {{ t('labelTemplate.backgroundPrintHint') }}
    </p>
  </div>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import type { LabelTemplateBackgroundKind, LabelTemplateOrientation } from '@/api/types'
import { BUILTIN_BACKGROUNDS, builtinBackgroundUrl } from '@/platform/printer/backgrounds'

const MAX_BACKGROUND_BYTES = 2 * 1024 * 1024
const ALLOWED_TYPES = ['image/png', 'image/jpeg', 'image/webp']

const props = withDefaults(
  defineProps<{
    kind: LabelTemplateBackgroundKind
    builtinKey: string
    orientation: LabelTemplateOrientation
    width: number
    height: number
    uploadPreviewUrl?: string
    uploadName?: string
    disabled?: boolean
  }>(),
  {
    uploadPreviewUrl: '',
    uploadName: '',
    disabled: false,
  },
)

const emit = defineEmits<{
  (e: 'update:kind', value: LabelTemplateBackgroundKind): void
  (e: 'update:builtinKey', value: string): void
  (e: 'upload-file', file: File): void
  (e: 'remove-background'): void
}>()

const { t } = useI18n()
const fileInput = ref<HTMLInputElement | null>(null)
const errorText = ref('')

watch(
  () => [props.orientation, props.width, props.height, props.kind],
  () => {
    errorText.value = ''
  },
)

function onKindChange(value: string | number | boolean | undefined) {
  const next = String(value) as LabelTemplateBackgroundKind
  errorText.value = ''
  if (next === 'builtin' && !props.builtinKey) {
    emit('update:builtinKey', BUILTIN_BACKGROUNDS[0].key)
  }
  emit('update:kind', next)
}

function selectBuiltin(key: string) {
  if (props.disabled) return
  emit('update:builtinKey', key)
}

function chooseFile() {
  if (props.disabled) return
  errorText.value = ''
  fileInput.value?.click()
}

function loadImageSize(file: File): Promise<{ width: number; height: number }> {
  return new Promise((resolve, reject) => {
    const url = URL.createObjectURL(file)
    const image = new Image()
    image.onload = () => {
      URL.revokeObjectURL(url)
      resolve({ width: image.naturalWidth, height: image.naturalHeight })
    }
    image.onerror = () => {
      URL.revokeObjectURL(url)
      reject(new Error('invalid image'))
    }
    image.src = url
  })
}

async function onFileChange(event: Event) {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  input.value = ''
  if (!file) return
  errorText.value = ''

  if (file.size > MAX_BACKGROUND_BYTES) {
    errorText.value = t('labelTemplate.backgroundTooLarge')
    return
  }
  if (file.type && !ALLOWED_TYPES.includes(file.type)) {
    errorText.value = t('labelTemplate.backgroundInvalidType')
    return
  }
  let size: { width: number; height: number }
  try {
    size = await loadImageSize(file)
  } catch {
    errorText.value = t('labelTemplate.backgroundInvalidType')
    return
  }
  if (size.width !== props.width || size.height !== props.height) {
    errorText.value = t('labelTemplate.backgroundDimensions', {
      width: props.width,
      height: props.height,
      actualWidth: size.width,
      actualHeight: size.height,
    })
    return
  }
  emit('upload-file', file)
}
</script>

<style scoped>
.background-panel {
  display: flex;
  flex-direction: column;
  gap: 10px;
  padding: 12px 14px;
  border: 1px solid var(--border);
  border-radius: 12px;
  background: var(--surface);
}

.panel-head {
  display: flex;
  flex-wrap: wrap;
  align-items: baseline;
  justify-content: space-between;
  gap: 8px;
}

.panel-title {
  font-size: 13px;
  font-weight: 600;
}

.panel-hint {
  margin: 0;
  color: var(--text-3);
  font-size: 12px;
  line-height: 1.6;
}

.builtin-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 10px;
}

.builtin-item {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 6px;
  padding: 8px;
  border: 1px solid var(--border);
  border-radius: 10px;
  background: var(--surface);
  color: var(--text-2);
  font-size: 12px;
  cursor: pointer;
  transition: border-color 0.15s ease, box-shadow 0.15s ease;
}

.builtin-item:hover:not(:disabled) {
  border-color: var(--brass);
}

.builtin-item.selected {
  border-color: var(--brass);
  box-shadow: 0 0 0 2px var(--brass-tint);
  color: var(--text);
}

.builtin-item:disabled {
  cursor: default;
  opacity: 0.7;
}

.builtin-item img {
  display: block;
  width: 100%;
  aspect-ratio: 240 / 96;
  object-fit: contain;
  border-radius: 4px;
  background: #ffffff;
  image-rendering: auto;
}

.upload-area {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.upload-preview {
  display: grid;
  place-items: center;
  max-width: 100%;
  padding: 8px;
  border: 1px solid var(--border);
  border-radius: 10px;
  background: var(--subtle);
}

.upload-preview img {
  display: block;
  max-width: 100%;
  max-height: 120px;
  border-radius: 4px;
  background: #ffffff;
  image-rendering: auto;
}

.upload-empty {
  padding: 18px 12px;
  border: 1px dashed var(--border-strong);
  border-radius: 10px;
  color: var(--text-3);
  font-size: 12px;
  text-align: center;
}

.upload-actions {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
}

.upload-actions .el-button + .el-button {
  margin-left: 0;
}

.upload-name {
  max-width: 100%;
  overflow: hidden;
  color: var(--text-3);
  font-size: 12px;
  white-space: nowrap;
  text-overflow: ellipsis;
}

.file-input {
  display: none;
}

@media (max-width: 560px) {
  .builtin-grid {
    grid-template-columns: 1fr;
  }
}
</style>
