<template>
  <el-drawer
    :model-value="modelValue"
    :title="itemClass?.name || t('itemClass.detailTitle')"
    size="min(680px, 96vw)"
    class="item-drawer"
    @update:model-value="$emit('update:modelValue', $event)"
  >
    <el-skeleton v-if="loading" :rows="6" animated />

    <template v-else-if="itemClass">
      <div class="class-hero">
        <div class="preview-box">
          <AuthedImage
            v-if="itemClass.has_preview"
            :src="previewUrl"
            class="preview-image"
            :alt="itemClass.name"
          />
          <div v-else class="preview-placeholder">
            <el-icon :size="34"><Picture /></el-icon>
          </div>
        </div>
        <div class="hero-info">
          <div class="hero-tags">
            <ItemStatusTag :status="itemClass.status" kind="class" />
            <span class="hero-count">{{ t('itemClass.countValue', { count: itemClass.item_count }) }}</span>
            <PriceText :cents="itemClass.unit_price_cents" />
          </div>
          <p class="hero-desc">{{ itemClass.description || t('common.none') }}</p>
          <div v-if="itemClass.tags.length" class="hero-label-tags">
            <el-tag
              v-for="tag in itemClass.tags"
              :key="tag.id"
              size="small"
              effect="plain"
            >
              {{ tag.type_name }} / {{ tag.name }}
            </el-tag>
          </div>
        </div>
      </div>

      <div v-if="canManage" class="drawer-actions">
        <el-button v-if="itemClass.status !== 'deprecated'" size="small" @click="emit('edit', itemClass)">
          {{ t('common.edit') }}
        </el-button>
        <el-button size="small" :loading="previewUploading" @click="pickPreview">
          {{ itemClass.has_preview ? t('itemClass.replacePreview') : t('itemClass.uploadPreview') }}
        </el-button>
        <el-button v-if="itemClass.has_preview" size="small" @click="removePreview">
          {{ t('itemClass.deletePreview') }}
        </el-button>
        <input ref="previewInput" type="file" accept="image/png,image/jpeg,image/webp" hidden @change="onPreviewChange" />
        <el-button
          v-if="itemClass.status !== 'deprecated'"
          size="small"
          type="warning"
          @click="deprecateClass"
        >
          {{ t('item.actions.deprecate') }}
        </el-button>
        <el-button v-else size="small" type="success" @click="restoreClass">
          {{ t('item.actions.restore') }}
        </el-button>
      </div>

      <section class="detail-section">
        <h4>{{ t('itemClass.detail') }}</h4>
        <MarkdownView v-if="itemClass.detail_md" :content="itemClass.detail_md" />
        <p v-else class="muted">{{ t('common.none') }}</p>
      </section>

      <section class="detail-section">
        <AttachmentList
          :workspace-id="workspaceId"
          :class-id="itemClass.id"
          :attachments="itemClass.attachments || []"
          :can-manage="canManage && itemClass.status !== 'deprecated'"
          @changed="onAttachmentsChanged"
        />
      </section>

      <section class="detail-section">
        <ItemLogTimeline
          :workspace-id="workspaceId"
          entity-type="item_class"
          :entity-id="itemClass.id"
          :reload-token="(reloadToken || 0) + logToken"
        />
      </section>
    </template>
  </el-drawer>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Picture } from '@element-plus/icons-vue'
import { useI18n } from 'vue-i18n'
import type { ItemClass } from '@/api/types'
import { itemClassPreviewUrl, itemsApi } from '@/api/items'
import { errorMessage } from '@/api/client'
import AuthedImage from '@/components/base/AuthedImage.vue'
import ItemStatusTag from './ItemStatusTag.vue'
import PriceText from './PriceText.vue'
import MarkdownView from '@/components/markdown/MarkdownView.vue'
import AttachmentList from './AttachmentList.vue'
import ItemLogTimeline from './ItemLogTimeline.vue'

const props = defineProps<{
  modelValue: boolean
  workspaceId: number
  classId: number | null
  canManage: boolean
  reloadToken?: number
}>()

const emit = defineEmits<{
  (e: 'update:modelValue', value: boolean): void
  (e: 'edit', itemClass: ItemClass): void
  (e: 'changed'): void
}>()

const { t } = useI18n()
const itemClass = ref<ItemClass | null>(null)
const loading = ref(false)
const previewUploading = ref(false)
const previewInput = ref<HTMLInputElement | null>(null)
const logToken = ref(0)

async function onAttachmentsChanged() {
  await load()
  logToken.value++
}

const previewUrl = computed(() => {
  if (!itemClass.value) return ''
  return itemClassPreviewUrl(props.workspaceId, itemClass.value.id, itemClass.value.updated_at)
})

async function load() {
  if (!props.classId) return
  loading.value = true
  try {
    itemClass.value = await itemsApi.getClass(props.workspaceId, props.classId)
  } catch (err) {
    ElMessage.error(errorMessage(err))
  } finally {
    loading.value = false
  }
}

watch(
  () => [props.modelValue, props.classId, props.reloadToken],
  () => {
    if (props.modelValue && props.classId) load()
  },
)

function pickPreview() {
  previewInput.value?.click()
}

async function onPreviewChange(event: Event) {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  input.value = ''
  if (!file) return
  if (!['image/png', 'image/jpeg', 'image/webp'].includes(file.type)) {
    ElMessage.error(t('errors.item_preview_invalid'))
    return
  }
  if (file.size > 2 * 1024 * 1024) {
    ElMessage.error(t('errors.item_preview_too_large'))
    return
  }
  previewUploading.value = true
  try {
    await itemsApi.uploadPreview(props.workspaceId, props.classId!, file)
    ElMessage.success(t('itemClass.previewUploaded'))
    await load()
    logToken.value++
    emit('changed')
  } catch (err) {
    ElMessage.error(errorMessage(err))
  } finally {
    previewUploading.value = false
  }
}

async function removePreview() {
  try {
    await ElMessageBox.confirm(t('itemClass.deletePreviewConfirm'), t('common.delete'), {
      type: 'warning',
    })
  } catch {
    return
  }
  try {
    await itemsApi.deletePreview(props.workspaceId, props.classId!)
    ElMessage.success(t('itemClass.previewDeleted'))
    await load()
    logToken.value++
    emit('changed')
  } catch (err) {
    ElMessage.error(errorMessage(err))
  }
}

async function deprecateClass() {
  let remark = ''
  try {
    const result = await ElMessageBox.prompt(t('item.deprecateRemark'), t('item.actions.deprecate'), {
      inputType: 'textarea',
      inputPlaceholder: t('common.optional'),
      inputValidator: () => true,
      confirmButtonText: t('common.confirm'),
      cancelButtonText: t('common.cancel'),
    })
    remark = result.value || ''
  } catch {
    return
  }
  try {
    await itemsApi.deprecateClass(props.workspaceId, props.classId!, remark)
    ElMessage.success(t('itemClass.deprecated'))
    await load()
    logToken.value++
    emit('changed')
  } catch (err) {
    ElMessage.error(errorMessage(err))
  }
}

async function restoreClass() {
  try {
    await ElMessageBox.confirm(t('itemClass.restoreConfirm'), t('item.actions.restore'), {
      type: 'warning',
    })
  } catch {
    return
  }
  try {
    await itemsApi.restoreClass(props.workspaceId, props.classId!)
    ElMessage.success(t('itemClass.restored'))
    await load()
    logToken.value++
    emit('changed')
  } catch (err) {
    ElMessage.error(errorMessage(err))
  }
}
</script>

<style scoped>
.class-hero {
  display: flex;
  gap: 16px;
  margin-bottom: 12px;
}

.preview-box {
  flex: none;
  width: 120px;
  height: 120px;
  border-radius: 12px;
  overflow: hidden;
  background: rgba(0, 0, 0, 0.04);
  display: flex;
  align-items: center;
  justify-content: center;
}

.preview-image {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.preview-placeholder {
  color: var(--arsenal-muted);
}

.hero-info {
  min-width: 0;
  flex: 1;
}

.hero-tags {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 10px;
}

.hero-count {
  color: var(--arsenal-muted);
  font-size: 13px;
}

.hero-desc {
  margin: 8px 0;
  color: var(--arsenal-muted);
}

.hero-label-tags {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}

.drawer-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin-bottom: 16px;
}

.detail-section {
  margin-top: 20px;
}

.detail-section h4 {
  margin: 0 0 10px;
}

.muted {
  color: var(--arsenal-muted);
}

@media (max-width: 720px) {
  .class-hero {
    flex-direction: column;
  }

  .preview-box {
    width: 100%;
    height: 180px;
  }
}
</style>
