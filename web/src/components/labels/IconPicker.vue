<template>
  <div class="icon-picker">
    <el-tabs v-model="tab">
      <el-tab-pane :label="t('label.iconBuiltin')" name="builtin">
        <div class="icon-grid">
          <button
            v-for="item in builtins"
            :key="item.key"
            type="button"
            :title="t(item.label_key)"
            :class="[
              'icon-cell',
              { active: modelValue.kind === 'builtin' && modelValue.key === item.key },
            ]"
            @click="selectBuiltin(item.key)"
          >
            <el-icon :size="22"><component :is="labelIconComponent(item.key)" /></el-icon>
          </button>
        </div>
      </el-tab-pane>

      <el-tab-pane :label="t('label.iconUpload')" name="upload">
        <div class="upload-bar">
          <el-button :loading="uploading" @click="pickFile">{{ t('label.upload') }}</el-button>
          <span class="upload-hint">{{ t('label.uploadHint') }}</span>
          <input
            ref="fileInput"
            type="file"
            accept="image/png,image/jpeg,image/webp"
            hidden
            @change="onFileChange"
          />
        </div>

        <el-empty v-if="icons.length === 0" :image-size="48" :description="t('label.noUploaded')" />

        <div v-else class="icon-grid">
          <div v-for="icon in icons" :key="icon.id" class="icon-cell-wrap">
            <button
              type="button"
              :class="[
                'icon-cell',
                { active: modelValue.kind === 'upload' && modelValue.id === icon.id },
              ]"
              :title="icon.original_name"
              @click="selectUpload(icon.id)"
            >
              <img class="upload-thumb" :src="labelIconUrl(workspaceId, icon.id)" alt="" />
            </button>
            <button
              type="button"
              class="icon-delete"
              :title="t('label.deleteIcon')"
              @click.stop="removeIcon(icon)"
            >
              ×
            </button>
          </div>
        </div>
      </el-tab-pane>
    </el-tabs>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { useI18n } from 'vue-i18n'
import type { BuiltinLabelIcon, LabelIcon, LabelIconRef } from '@/api/types'
import { labelIconUrl, labelsApi } from '@/api/labels'
import { errorMessage } from '@/api/client'
import { labelIconComponent } from './iconMap'

const props = defineProps<{
  modelValue: LabelIconRef
  workspaceId: number
}>()

const emit = defineEmits<{
  (e: 'update:modelValue', value: LabelIconRef): void
}>()

const { t } = useI18n()
const tab = ref('builtin')
const builtins = ref<BuiltinLabelIcon[]>([])
const icons = ref<LabelIcon[]>([])
const uploading = ref(false)
const fileInput = ref<HTMLInputElement | null>(null)

const allowedTypes = ['image/png', 'image/jpeg', 'image/webp']

onMounted(async () => {
  try {
    const [catalog, uploaded] = await Promise.all([
      labelsApi.builtinIcons(),
      labelsApi.listIcons(props.workspaceId),
    ])
    builtins.value = catalog
    icons.value = uploaded
  } catch (err) {
    ElMessage.error(errorMessage(err))
  }
})

function selectBuiltin(key: string) {
  emit('update:modelValue', { kind: 'builtin', key })
}

function selectUpload(id: number) {
  emit('update:modelValue', { kind: 'upload', id })
}

function pickFile() {
  fileInput.value?.click()
}

async function onFileChange(event: Event) {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  input.value = ''
  if (!file) return
  const name = file.name.toLowerCase()
  const allowedExt =
    name.endsWith('.png') || name.endsWith('.jpg') || name.endsWith('.jpeg') || name.endsWith('.webp')
  if (!allowedTypes.includes(file.type) && !allowedExt) {
    ElMessage.error(t('errors.label_icon_type_unsupported'))
    return
  }
  if (file.size > 512 * 1024) {
    ElMessage.error(t('errors.label_icon_too_large'))
    return
  }
  uploading.value = true
  try {
    const icon = await labelsApi.uploadIcon(props.workspaceId, file)
    icons.value = [icon, ...icons.value]
    selectUpload(icon.id)
    tab.value = 'upload'
    ElMessage.success(t('label.uploaded'))
  } catch (err) {
    ElMessage.error(errorMessage(err))
  } finally {
    uploading.value = false
  }
}

async function removeIcon(icon: LabelIcon) {
  try {
    await ElMessageBox.confirm(t('label.deleteIconConfirm'), t('label.deleteIcon'), {
      type: 'warning',
    })
  } catch {
    return
  }
  try {
    await labelsApi.deleteIcon(props.workspaceId, icon.id)
    icons.value = icons.value.filter((item) => item.id !== icon.id)
    if (props.modelValue.kind === 'upload' && props.modelValue.id === icon.id) {
      emit('update:modelValue', { kind: 'builtin', key: 'CollectionTag' })
    }
  } catch (err) {
    ElMessage.error(errorMessage(err))
  }
}
</script>

<style scoped>
.icon-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(42px, 1fr));
  gap: 6px;
  max-height: 220px;
  overflow-y: auto;
  padding: 2px;
}

.icon-cell {
  position: relative;
  display: flex;
  align-items: center;
  justify-content: center;
  width: 100%;
  aspect-ratio: 1;
  padding: 0;
  border: 1px solid var(--arsenal-border, #e4e7ed);
  border-radius: 8px;
  background: var(--arsenal-surface, #fff);
  color: var(--arsenal-text, #303133);
  cursor: pointer;
}

.icon-cell:hover {
  border-color: var(--arsenal-accent, #8a6d3b);
}

.icon-cell.active {
  border-color: var(--arsenal-accent, #8a6d3b);
  box-shadow: 0 0 0 2px rgba(138, 109, 59, 0.18);
}

.icon-cell-wrap {
  position: relative;
}

.icon-delete {
  position: absolute;
  top: -5px;
  right: -5px;
  width: 18px;
  height: 18px;
  line-height: 14px;
  border: none;
  border-radius: 50%;
  background: rgba(0, 0, 0, 0.6);
  color: #fff;
  font-size: 13px;
  cursor: pointer;
  padding: 0;
}

.upload-thumb {
  width: 100%;
  height: 100%;
  object-fit: contain;
  border-radius: 7px;
}

.upload-bar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 10px;
  margin-bottom: 10px;
}

.upload-hint {
  color: var(--arsenal-muted);
  font-size: 12px;
}
</style>
