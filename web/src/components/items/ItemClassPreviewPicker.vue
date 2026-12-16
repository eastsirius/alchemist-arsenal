<template>
  <div class="preview-picker">
    <div class="preview-frame">
      <img v-if="pendingUrl" :src="pendingUrl" alt="" class="preview-img" />
      <AuthedImage v-else-if="existingSrc" :src="existingSrc" alt="" class="preview-img" />
      <div v-else class="preview-empty">
        <el-icon :size="26"><Picture /></el-icon>
        <span>{{ t('itemClass.noPreview') }}</span>
      </div>
    </div>
    <div class="preview-actions">
      <el-button
        size="small"
        :loading="checking"
        :disabled="disabled"
        :title="t('itemClass.previewHint')"
        @click="pickFile"
      >
        {{ hasImage ? t('itemClass.replacePreview') : t('itemClass.uploadPreview') }}
      </el-button>
      <el-button
        v-if="hasImage"
        size="small"
        text
        type="danger"
        :disabled="disabled || checking"
        @click="$emit('remove')"
      >
        {{ t('itemClass.deletePreview') }}
      </el-button>
    </div>
    <p class="preview-hint">{{ t('itemClass.previewHint') }}</p>
    <input
      ref="fileInput"
      type="file"
      accept="image/png,image/jpeg,image/webp"
      hidden
      @change="onFileChange"
    />
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { Picture } from '@element-plus/icons-vue'
import { useI18n } from 'vue-i18n'
import AuthedImage from '@/components/base/AuthedImage.vue'

const MAX_PREVIEW_BYTES = 2 * 1024 * 1024
const MAX_PREVIEW_DIMENSION = 2048
const ALLOWED_TYPES = ['image/png', 'image/jpeg', 'image/webp']

const props = withDefaults(
  defineProps<{
    existingSrc?: string
    pendingUrl?: string
    disabled?: boolean
  }>(),
  {
    existingSrc: '',
    pendingUrl: '',
    disabled: false,
  },
)

const emit = defineEmits<{
  (e: 'select', file: File): void
  (e: 'remove'): void
}>()

const { t } = useI18n()
const fileInput = ref<HTMLInputElement | null>(null)
const checking = ref(false)

const hasImage = computed(() => Boolean(props.pendingUrl || props.existingSrc))

function pickFile() {
  if (props.disabled) return
  fileInput.value?.click()
}

function validateImage(file: File): Promise<void> {
  return new Promise((resolve, reject) => {
    const url = URL.createObjectURL(file)
    const image = new Image()
    image.onload = () => {
      const width = image.naturalWidth
      const height = image.naturalHeight
      URL.revokeObjectURL(url)
      if (
        width <= 0 ||
        height <= 0 ||
        width > MAX_PREVIEW_DIMENSION ||
        height > MAX_PREVIEW_DIMENSION
      ) {
        reject(new Error('invalid dimensions'))
        return
      }
      resolve()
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
  if (file.type && !ALLOWED_TYPES.includes(file.type)) {
    ElMessage.error(t('errors.item_preview_invalid'))
    return
  }
  if (file.size > MAX_PREVIEW_BYTES) {
    ElMessage.error(t('errors.item_preview_too_large'))
    return
  }
  checking.value = true
  try {
    await validateImage(file)
    emit('select', file)
  } catch {
    ElMessage.error(t('errors.item_preview_invalid'))
  } finally {
    checking.value = false
  }
}
</script>

<style scoped>
.preview-picker {
  display: flex;
  flex: none;
  flex-direction: column;
  gap: 6px;
  width: 124px;
}

.preview-frame {
  display: grid;
  place-items: center;
  width: 124px;
  height: 124px;
  overflow: hidden;
  border: 1px solid var(--border);
  border-radius: 12px;
  background: rgba(0, 0, 0, 0.04);
}

.preview-img {
  display: block;
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.preview-empty {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 4px;
  color: var(--arsenal-muted);
  font-size: 11px;
  text-align: center;
}

.preview-actions {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.preview-actions .el-button {
  width: 100%;
  margin-left: 0;
}

.preview-hint {
  margin: 0;
  color: var(--text-3);
  font-size: 10px;
  line-height: 1.4;
  text-align: center;
}

@media (max-width: 640px) {
  .preview-picker {
    align-self: center;
    width: 140px;
  }

  .preview-frame {
    width: 140px;
    height: 140px;
  }
}
</style>
