<template>
  <el-dialog
    :model-value="modelValue"
    :title="isEdit ? t('itemClass.edit') : t('itemClass.create')"
    width="720px"
    top="4vh"
    class="arsenal-dialog class-dialog"
    @update:model-value="$emit('update:modelValue', $event)"
  >
    <el-alert
      v-if="activePrefill"
      type="info"
      :closable="false"
      show-icon
      :title="t('smartItemClass.prefillNotice')"
      class="prefill-alert"
    >
      <ul v-if="activePrefill.warnings.length" class="prefill-warnings">
        <li v-for="(warning, index) in activePrefill.warnings" :key="index">{{ warning }}</li>
      </ul>
    </el-alert>

    <el-form ref="formRef" :model="form" :rules="rules" label-position="top" @submit.prevent="submit">
      <div class="class-top">
        <ItemClassPreviewPicker
          class="class-preview-picker"
          :existing-src="existingPreviewSrc"
          :pending-url="pendingPreviewUrl"
          :disabled="saving"
          @select="onPreviewSelected"
          @remove="onPreviewRemoved"
        />
        <div class="class-fields">
          <el-row :gutter="12">
            <el-col :xs="24" :sm="12">
              <el-form-item :label="t('itemClass.name')" prop="name">
                <el-input
                  v-model="form.name"
                  maxlength="128"
                  show-word-limit
                  :placeholder="t('itemClass.namePlaceholder')"
                />
              </el-form-item>
            </el-col>
            <el-col :xs="12" :sm="6">
              <el-form-item :label="t('itemClass.price')">
                <el-input-number
                  v-model="form.priceYuan"
                  :precision="2"
                  :min="0"
                  :step="1"
                  controls-position="right"
                  style="width: 100%"
                />
              </el-form-item>
            </el-col>
            <el-col :xs="12" :sm="6">
              <el-form-item :label="t('itemClass.status')">
                <el-select v-model="form.status" style="width: 100%">
                  <el-option :value="'normal'" :label="t('item.status.class.normal')" />
                  <el-option :value="'out_of_stock'" :label="t('item.status.class.out_of_stock')" />
                </el-select>
              </el-form-item>
            </el-col>
          </el-row>

          <el-form-item :label="t('itemClass.description')">
            <el-input
              v-model="form.description"
              maxlength="1024"
              :placeholder="t('itemClass.descriptionPlaceholder')"
            />
          </el-form-item>

          <el-form-item :label="t('itemClass.tags')">
            <el-select
              v-model="form.tagIds"
              multiple
              filterable
              clearable
              :placeholder="t('itemClass.tagsPlaceholder')"
              style="width: 100%"
            >
              <el-option-group
                v-for="group in labelGroups"
                :key="group.typeId"
                :label="group.typeName"
              >
                <el-option
                  v-for="label in group.labels"
                  :key="label.id"
                  :value="label.id"
                  :label="label.name"
                />
              </el-option-group>
            </el-select>
          </el-form-item>
        </div>
      </div>

      <el-form-item :label="t('itemClass.detail')">
        <MarkdownEditor v-model="form.detailMd" />
      </el-form-item>
    </el-form>

    <template #footer>
      <el-button @click="$emit('update:modelValue', false)">{{ t('common.cancel') }}</el-button>
      <el-button type="primary" :loading="saving" @click="submit">{{ t('common.save') }}</el-button>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, reactive, ref, watch } from 'vue'
import { ElMessage, type FormInstance, type FormRules } from 'element-plus'
import { useI18n } from 'vue-i18n'
import type { ItemClass, LabelGroup } from '@/api/types'
import { itemClassPreviewUrl, itemsApi } from '@/api/items'
import { errorMessage } from '@/api/client'
import MarkdownEditor from '@/components/markdown/MarkdownEditor.vue'
import ItemClassPreviewPicker from './ItemClassPreviewPicker.vue'
import type { SmartItemClassPrefill } from './smartPrefill'

const props = withDefaults(
  defineProps<{
    modelValue: boolean
    workspaceId: number
    itemClass: ItemClass | null
    labelGroups: LabelGroup[]
    prefill?: SmartItemClassPrefill | null
  }>(),
  { prefill: null },
)

const emit = defineEmits<{
  (e: 'update:modelValue', value: boolean): void
  (e: 'saved', itemClass: ItemClass): void
}>()

const { t } = useI18n()
const formRef = ref<FormInstance>()
const saving = ref(false)
const form = reactive({
  name: '',
  description: '',
  detailMd: '',
  priceYuan: 0,
  status: 'normal',
  tagIds: [] as number[],
})

const rules: FormRules = {
  name: [{ required: true, message: t('errors.name_required'), trigger: 'blur' }],
}

const isEdit = computed(() => props.itemClass !== null)
const activePrefill = ref<SmartItemClassPrefill | null>(null)
const pendingPreviewFile = ref<File | null>(null)
const pendingPreviewUrl = ref('')
const removeExistingPreview = ref(false)
const existingPreviewSrc = computed(() => {
  const itemClass = props.itemClass
  if (!itemClass || !itemClass.has_preview || removeExistingPreview.value) return ''
  return itemClassPreviewUrl(props.workspaceId, itemClass.id, itemClass.updated_at)
})

function clearPendingPreview() {
  if (pendingPreviewUrl.value) URL.revokeObjectURL(pendingPreviewUrl.value)
  pendingPreviewFile.value = null
  pendingPreviewUrl.value = ''
}

function resetPreviewState() {
  clearPendingPreview()
  removeExistingPreview.value = false
}

function onPreviewSelected(file: File) {
  clearPendingPreview()
  pendingPreviewFile.value = file
  pendingPreviewUrl.value = URL.createObjectURL(file)
  removeExistingPreview.value = false
}

function onPreviewRemoved() {
  clearPendingPreview()
  if (props.itemClass?.has_preview) {
    removeExistingPreview.value = true
  }
}

onBeforeUnmount(clearPendingPreview)

function prefillFromSmart() {
  const prefill = props.prefill
  if (!prefill) {
    activePrefill.value = null
    return
  }
  const fields = prefill.fields
  form.name = fields.name ?? ''
  form.description = fields.description ?? ''
  form.detailMd = fields.detail_md ?? ''
  form.priceYuan = (fields.unit_price_cents ?? 0) / 100
  form.status = fields.status === 'out_of_stock' ? 'out_of_stock' : 'normal'
  const availableTagIds = new Set<number>()
  for (const group of props.labelGroups) {
    for (const label of group.labels) availableTagIds.add(label.id)
  }
  form.tagIds = (fields.tag_ids || []).filter((id) => availableTagIds.has(id))
  activePrefill.value = prefill
  if (prefill.previewFile) {
    pendingPreviewFile.value = prefill.previewFile
    pendingPreviewUrl.value = URL.createObjectURL(prefill.previewFile)
  }
}

watch(
  () => props.modelValue,
  (visible) => {
    if (!visible) {
      clearPendingPreview()
      activePrefill.value = null
      removeExistingPreview.value = false
      return
    }
    resetPreviewState()
    activePrefill.value = null
    if (props.itemClass) {
      form.name = props.itemClass.name
      form.description = props.itemClass.description
      form.detailMd = props.itemClass.detail_md ?? ''
      form.priceYuan = props.itemClass.unit_price_cents / 100
      form.status = props.itemClass.status === 'out_of_stock' ? 'out_of_stock' : 'normal'
      form.tagIds = props.itemClass.tags.map((item) => item.id)
    } else if (props.prefill) {
      prefillFromSmart()
    } else {
      form.name = ''
      form.description = ''
      form.detailMd = ''
      form.priceYuan = 0
      form.status = 'normal'
      form.tagIds = []
    }
  },
)

async function uploadSmartAttachments(classId: number, prefill: SmartItemClassPrefill): Promise<void> {
  let failed = 0
  const text = prefill.text.trim()
  if (text) {
    try {
      const textFile = new File([text], '物品信息文本.txt', {
        type: 'text/plain;charset=utf-8',
      })
      await itemsApi.uploadAttachment(props.workspaceId, classId, textFile, textFile.name)
    } catch {
      failed += 1
    }
  }
  for (const image of prefill.images) {
    try {
      await itemsApi.uploadAttachment(props.workspaceId, classId, image, image.name)
    } catch {
      failed += 1
    }
  }
  if (failed > 0) {
    ElMessage.warning(t('smartItemClass.attachmentsPartialFailed', { count: failed }))
  }
}

async function submit() {
  if (!form.name.trim()) {
    ElMessage.warning(t('errors.name_required'))
    return
  }
  if (formRef.value) {
    const valid = await formRef.value.validate().catch(() => false)
    if (!valid) return
  }
  saving.value = true
  try {
    const payload = {
      name: form.name.trim(),
      description: form.description,
      detail_md: form.detailMd,
      unit_price_cents: Math.round(form.priceYuan * 100),
      status: form.status,
      tag_ids: form.tagIds,
    }
    const prefill = activePrefill.value
    const result = props.itemClass
      ? await itemsApi.updateClass(props.workspaceId, props.itemClass.id, payload)
      : await itemsApi.createClass(props.workspaceId, payload)
    if (pendingPreviewFile.value) {
      try {
        await itemsApi.uploadPreview(props.workspaceId, result.id, pendingPreviewFile.value)
      } catch (previewErr) {
        ElMessage.warning(
          t('itemClass.previewUploadFailedAfterSave', { message: errorMessage(previewErr) }),
        )
      }
    } else if (removeExistingPreview.value && props.itemClass?.has_preview) {
      try {
        await itemsApi.deletePreview(props.workspaceId, props.itemClass.id)
      } catch (previewErr) {
        ElMessage.warning(
          t('itemClass.previewDeleteFailedAfterSave', { message: errorMessage(previewErr) }),
        )
      }
    }
    if (!props.itemClass && prefill) {
      await uploadSmartAttachments(result.id, prefill)
    }
    ElMessage.success(props.itemClass ? t('itemClass.updated') : t('itemClass.created'))
    clearPendingPreview()
    activePrefill.value = null
    emit('saved', result)
    emit('update:modelValue', false)
  } catch (err) {
    ElMessage.error(errorMessage(err))
  } finally {
    saving.value = false
  }
}
</script>

<style scoped>
.prefill-alert {
  margin-bottom: 14px;
}

.prefill-warnings {
  margin: 6px 0 0;
  padding-left: 18px;
  font-size: 12px;
  line-height: 1.6;
}

.class-top {
  display: flex;
  align-items: flex-start;
  gap: 16px;
}

.class-fields {
  flex: 1;
  min-width: 0;
}

@media (max-width: 640px) {
  .class-top {
    flex-direction: column;
  }

  .class-preview-picker {
    align-self: center;
  }
}
</style>
