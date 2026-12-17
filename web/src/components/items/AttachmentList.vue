<template>
  <div class="attachment-list">
    <div class="attachment-head">
      <h4>{{ t('attachment.title') }}</h4>
      <div v-if="canManage" class="attachment-actions">
        <el-button size="small" :loading="uploading" @click="pickFile">
          {{ t('attachment.upload') }}
        </el-button>
        <el-button size="small" @click="referenceVisible = true">
          {{ t('attachment.addReference') }}
        </el-button>
        <input ref="fileInput" type="file" hidden @change="onFileChange" />
      </div>
    </div>

    <EmptyState v-if="attachments.length === 0" compact :description="t('attachment.empty')" />

    <ul v-else class="attachment-items">
      <li v-for="item in attachments" :key="item.id" class="attachment-item">
        <el-icon :size="20" class="attachment-icon"><Document /></el-icon>
        <div class="attachment-meta">
          <span class="attachment-name">{{ item.name }}</span>
          <span class="attachment-sub">
            {{ item.kind === 'builtin' ? t('attachment.builtin') : t('attachment.reference') }}
            <template v-if="item.kind === 'builtin'"> · {{ formatSize(item.size_bytes) }}</template>
            <template v-else-if="item.ref_path"> · {{ item.ref_path }}</template>
          </span>
        </div>
        <div class="attachment-item-actions">
          <el-button v-if="item.kind === 'builtin'" link size="small" @click="openPreview(item)">
            {{ item.previewable ? t('common.preview') : t('attachment.download') }}
          </el-button>
          <el-button v-else link size="small" @click="openReference(item)">
            {{ t('attachment.open') }}
          </el-button>
          <el-button v-if="item.kind === 'builtin'" link size="small" @click="download(item)">
            {{ t('attachment.download') }}
          </el-button>
          <el-button v-if="canManage" link size="small" type="danger" @click="remove(item)">
            {{ t('common.delete') }}
          </el-button>
        </div>
      </li>
    </ul>

    <el-dialog
      v-model="previewVisible"
      :title="previewing?.name || t('common.preview')"
      width="760px"
      top="6vh"
      class="arsenal-dialog"
    >
      <div v-if="previewLoading" class="preview-loading">
        <el-skeleton :rows="5" animated />
      </div>
      <div v-else-if="previewing" class="preview-body">
        <template v-if="isImage(previewing)">
          <div v-if="previewLongImage" class="preview-fallback">
            <p>{{ t('attachment.longImagePreviewUnsupported') }}</p>
            <el-button type="primary" @click="download(previewing)">
              {{ t('attachment.download') }}
            </el-button>
          </div>
          <img
            v-else
            :src="previewAssetUrl"
            class="preview-image"
            :alt="previewing.name"
          />
        </template>
        <iframe
          v-else-if="isPdf(previewing)"
          :src="previewAssetUrl"
          class="preview-frame"
          title="PDF"
        />
        <MarkdownView v-else-if="isMarkdown(previewing)" :content="previewText" />
        <pre v-else-if="isText(previewing)" class="preview-text">{{ previewText }}</pre>
        <div v-else class="preview-fallback">
          <p>{{ t('attachment.noInlinePreview') }}</p>
          <el-button type="primary" @click="download(previewing)">
            {{ t('attachment.download') }}
          </el-button>
        </div>
      </div>
    </el-dialog>

    <el-dialog
      v-model="referenceVisible"
      :title="t('attachment.addReference')"
      width="460px"
      class="arsenal-dialog"
    >
      <el-form label-position="top" @submit.prevent="submitReference">
        <el-form-item :label="t('attachment.name')" required>
          <el-input v-model="referenceForm.name" maxlength="255" />
        </el-form-item>
        <el-form-item :label="t('attachment.refPath')" required>
          <el-input
            v-model="referenceForm.refPath"
            maxlength="1024"
            :placeholder="t('attachment.refPathHint')"
          />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="referenceVisible = false">{{ t('common.cancel') }}</el-button>
        <el-button type="primary" :loading="savingReference" @click="submitReference">
          {{ t('common.save') }}
        </el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Document } from '@element-plus/icons-vue'
import { useI18n } from 'vue-i18n'
import type { Attachment } from '@/api/types'
import { attachmentContentUrl, itemsApi } from '@/api/items'
import api, { errorMessage, needsAuthenticatedAssetFetch } from '@/api/client'
import { useAssetUrl } from '@/platform/asset-url'
import MarkdownView from '@/components/markdown/MarkdownView.vue'
import EmptyState from '@/components/base/EmptyState.vue'
import { readImageDimensions } from '@/utils/imageDimensions'

const props = defineProps<{
  workspaceId: number
  classId: number
  attachments: Attachment[]
  canManage: boolean
}>()

const emit = defineEmits<{
  (e: 'changed'): void
}>()

const { t } = useI18n()
const fileInput = ref<HTMLInputElement | null>(null)
const uploading = ref(false)
const referenceVisible = ref(false)
const savingReference = ref(false)
const referenceForm = reactive({ name: '', refPath: '' })

const previewVisible = ref(false)
const previewing = ref<Attachment | null>(null)
const previewLoading = ref(false)
const previewLongImage = ref(false)
const previewText = ref('')
const previewSource = computed(() => (previewing.value ? contentUrl(previewing.value) : ''))
const previewAssetUrl = useAssetUrl(previewSource)

function contentUrl(item: Attachment) {
  return attachmentContentUrl(props.workspaceId, props.classId, item.id)
}

function formatSize(bytes: number) {
  if (bytes < 1024) return `${bytes} B`
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`
  return `${(bytes / (1024 * 1024)).toFixed(1)} MB`
}

function isImage(item: Attachment) {
  return item.mime.startsWith('image/')
}

function isPdf(item: Attachment) {
  return item.mime.startsWith('application/pdf')
}

function isMarkdown(item: Attachment) {
  return item.mime.startsWith('text/markdown') || item.name.toLowerCase().endsWith('.md')
}

function isText(item: Attachment) {
  return (
    item.mime.startsWith('text/') ||
    item.mime.startsWith('application/json') ||
    item.mime.startsWith('application/xml') ||
    /\.(txt|csv|json|xml|log|markdown)$/i.test(item.name)
  )
}

function pickFile() {
  fileInput.value?.click()
}

async function onFileChange(event: Event) {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  input.value = ''
  if (!file) return
  const isImageFile =
    file.type.startsWith('image/') || /\.(png|jpe?g|webp|gif|bmp|heic|heif)$/i.test(file.name)
  const maxBytes = isImageFile ? 64 * 1024 * 1024 : 10 * 1024 * 1024
  if (file.size > maxBytes) {
    ElMessage.error(t('errors.item_attachment_too_large'))
    return
  }
  uploading.value = true
  try {
    await itemsApi.uploadAttachment(props.workspaceId, props.classId, file)
    ElMessage.success(t('attachment.uploaded'))
    emit('changed')
  } catch (err) {
    ElMessage.error(errorMessage(err))
  } finally {
    uploading.value = false
  }
}

async function submitReference() {
  if (!referenceForm.name.trim() || !referenceForm.refPath.trim()) {
    ElMessage.warning(t('attachment.referenceRequired'))
    return
  }
  savingReference.value = true
  try {
    await itemsApi.addReferenceAttachment(props.workspaceId, props.classId, {
      name: referenceForm.name.trim(),
      ref_path: referenceForm.refPath.trim(),
    })
    ElMessage.success(t('attachment.referenceAdded'))
    referenceVisible.value = false
    referenceForm.name = ''
    referenceForm.refPath = ''
    emit('changed')
  } catch (err) {
    ElMessage.error(errorMessage(err))
  } finally {
    savingReference.value = false
  }
}

async function readPreviewHeaderBlob(url: string): Promise<Blob> {
  if (needsAuthenticatedAssetFetch()) {
    const response = await api.get<Blob>(url, { responseType: 'blob' })
    return response.data.slice(0, 512 * 1024)
  }
  const response = await fetch(url, {
    credentials: 'include',
    headers: { Range: 'bytes=0-524287' },
  })
  if (!response.ok && response.status !== 206) {
    throw new Error(`HTTP ${response.status}`)
  }
  if (response.status === 206 || !response.body) {
    const blob = await response.blob()
    return blob.slice(0, 512 * 1024)
  }
  const reader = response.body.getReader()
  const chunks: Uint8Array[] = []
  let total = 0
  try {
    while (total < 512 * 1024) {
      const { done, value } = await reader.read()
      if (done) break
      if (!value) continue
      chunks.push(value)
      total += value.byteLength
    }
  } finally {
    await reader.cancel().catch(() => undefined)
  }
  return new Blob(chunks as BlobPart[]).slice(0, 512 * 1024)
}

async function inspectLongImagePreview(item: Attachment): Promise<boolean> {
  try {
    const blob = await readPreviewHeaderBlob(contentUrl(item))
    const dimensions = await readImageDimensions(blob)
    if (!dimensions) return false
    return (
      dimensions.height > 10000 ||
      dimensions.width * dimensions.height > 40000000
    )
  } catch {
    return false
  }
}

async function openPreview(item: Attachment) {
  if (!item.previewable) {
    download(item)
    return
  }
  previewing.value = item
  previewVisible.value = true
  previewText.value = ''
  previewLoading.value = false
  previewLongImage.value = false
  if (isPdf(item)) return
  if (isImage(item)) {
    previewLoading.value = true
    try {
      const blocked = await inspectLongImagePreview(item)
      if (!previewVisible.value || previewing.value?.id !== item.id) return
      previewLongImage.value = blocked
    } finally {
      previewLoading.value = false
    }
    return
  }
  previewLoading.value = true
  try {
    if (needsAuthenticatedAssetFetch()) {
      const response = await api.get<string>(contentUrl(item), { responseType: 'text' })
      previewText.value = response.data
    } else {
      const response = await fetch(contentUrl(item), { credentials: 'include' })
      if (!response.ok) throw new Error(`HTTP ${response.status}`)
      previewText.value = await response.text()
    }
  } catch (err) {
    ElMessage.error(errorMessage(err))
    previewVisible.value = false
  } finally {
    previewLoading.value = false
  }
}

async function openReference(item: Attachment) {
  if (/^https?:\/\//i.test(item.ref_path)) {
    window.open(item.ref_path, '_blank', 'noopener,noreferrer')
    return
  }
  try {
    await navigator.clipboard.writeText(item.ref_path)
    ElMessage.success(t('attachment.pathCopied'))
  } catch {
    ElMessage.info(item.ref_path)
  }
}

async function download(item: Attachment) {
  const url = attachmentContentUrl(props.workspaceId, props.classId, item.id, true)
  if (!needsAuthenticatedAssetFetch()) {
    const link = document.createElement('a')
    link.href = url
    link.download = item.name
    document.body.appendChild(link)
    link.click()
    document.body.removeChild(link)
    return
  }
  try {
    const response = await api.get<Blob>(url, { responseType: 'blob' })
    const objectUrl = URL.createObjectURL(response.data)
    const link = document.createElement('a')
    link.href = objectUrl
    link.download = item.name
    document.body.appendChild(link)
    link.click()
    document.body.removeChild(link)
    URL.revokeObjectURL(objectUrl)
  } catch (err) {
    ElMessage.error(errorMessage(err))
  }
}

async function remove(item: Attachment) {
  try {
    await ElMessageBox.confirm(t('attachment.deleteConfirm', { name: item.name }), t('common.delete'), {
      type: 'warning',
    })
  } catch {
    return
  }
  try {
    await itemsApi.deleteAttachment(props.workspaceId, props.classId, item.id)
    ElMessage.success(t('attachment.deleted'))
    emit('changed')
  } catch (err) {
    ElMessage.error(errorMessage(err))
  }
}
</script>

<style scoped>
.attachment-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  margin-bottom: 10px;
}

.attachment-head h4 {
  margin: 0;
}

.attachment-actions {
  display: flex;
  gap: 6px;
}

.attachment-items {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.attachment-item {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 8px 10px;
  border-radius: 8px;
  background: rgba(0, 0, 0, 0.03);
}

.attachment-icon {
  flex: none;
  color: var(--arsenal-accent, #8a6d3b);
}

.attachment-meta {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
}

.attachment-name {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.attachment-sub {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  color: var(--arsenal-muted);
  font-size: 12px;
}

.attachment-item-actions {
  flex: none;
  display: flex;
  align-items: center;
  gap: 2px;
}

.preview-image {
  display: block;
  max-width: 100%;
  max-height: 65vh;
  margin: 0 auto;
}

.preview-frame {
  width: 100%;
  height: 65vh;
  border: none;
}

.preview-text {
  max-height: 65vh;
  overflow: auto;
  padding: 12px;
  border-radius: 8px;
  background: rgba(0, 0, 0, 0.04);
  white-space: pre-wrap;
  word-break: break-word;
}

.preview-fallback {
  text-align: center;
  padding: 24px;
}

@media (max-width: 720px) {
  .attachment-item {
    flex-wrap: wrap;
  }

  .attachment-item-actions {
    width: 100%;
    justify-content: flex-end;
  }
}
</style>
