<template>
  <el-dialog
    :model-value="modelValue"
    :title="t('item.createTitle')"
    width="760px"
    top="4vh"
    class="arsenal-dialog"
    @update:model-value="$emit('update:modelValue', $event)"
  >
    <el-radio-group v-model="mode" class="mode-switch">
      <el-radio-button value="existing">{{ t('item.createFromClass') }}</el-radio-button>
      <el-radio-button value="new">{{ t('item.createWithClass') }}</el-radio-button>
    </el-radio-group>

    <el-form ref="formRef" :model="form" :rules="rules" label-position="top" @submit.prevent="submit">
      <template v-if="mode === 'existing'">
        <el-form-item :label="t('item.class')" prop="classId">
          <el-select
            v-model="form.classId"
            filterable
            :placeholder="t('item.classPlaceholder')"
            style="width: 100%"
          >
            <el-option
              v-for="item in availableClasses"
              :key="item.id"
              :value="item.id"
              :label="item.name"
            />
          </el-select>
        </el-form-item>
      </template>

      <template v-else>
        <div class="class-top">
          <ItemClassPreviewPicker
            class="class-preview-picker"
            :pending-url="pendingPreviewUrl"
            :disabled="saving"
            @select="onPreviewSelected"
            @remove="clearPendingPreview"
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
              <el-input v-model="form.description" maxlength="1024" />
            </el-form-item>

            <el-form-item :label="t('itemClass.tags')">
              <el-select v-model="form.tagIds" multiple filterable clearable style="width: 100%">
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
      </template>

      <el-row :gutter="12">
        <el-col :xs="24" :sm="12">
          <el-form-item :label="t('item.container')" prop="containerId">
            <el-tree-select
              v-model="form.containerId"
              :data="containerOptions"
              check-strictly
              default-expand-all
              :render-after-expand="false"
              :placeholder="t('item.containerPlaceholder')"
              style="width: 100%"
            />
          </el-form-item>
        </el-col>
        <el-col :xs="12" :sm="6">
          <el-form-item :label="t('item.quantity')">
            <el-input-number
              v-model="form.quantity"
              :min="1"
              :max="100"
              controls-position="right"
              style="width: 100%"
            />
          </el-form-item>
        </el-col>
        <el-col :xs="12" :sm="6">
          <el-form-item :label="t('item.remark')">
            <el-input v-model="form.remark" maxlength="1024" />
          </el-form-item>
        </el-col>
      </el-row>
    </el-form>

    <template #footer>
      <el-button @click="$emit('update:modelValue', false)">{{ t('common.cancel') }}</el-button>
      <el-button type="primary" :loading="saving" @click="submit">{{ t('common.create') }}</el-button>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, reactive, ref, watch } from 'vue'
import { ElMessage, type FormInstance, type FormRules } from 'element-plus'
import { useI18n } from 'vue-i18n'
import type { Container, ItemClass, LabelGroup } from '@/api/types'
import { itemsApi } from '@/api/items'
import { errorMessage } from '@/api/client'
import MarkdownEditor from '@/components/markdown/MarkdownEditor.vue'
import ItemClassPreviewPicker from './ItemClassPreviewPicker.vue'
import { toContainerOptions } from './containerOptions'

const props = defineProps<{
  modelValue: boolean
  workspaceId: number
  classes: ItemClass[]
  containers: Container[]
  labelGroups: LabelGroup[]
}>()

const emit = defineEmits<{
  (e: 'update:modelValue', value: boolean): void
  (e: 'saved'): void
}>()

const { t } = useI18n()
const formRef = ref<FormInstance>()
const saving = ref(false)
const mode = ref<'existing' | 'new'>('existing')
const pendingPreviewFile = ref<File | null>(null)
const pendingPreviewUrl = ref('')

function clearPendingPreview() {
  if (pendingPreviewUrl.value) URL.revokeObjectURL(pendingPreviewUrl.value)
  pendingPreviewFile.value = null
  pendingPreviewUrl.value = ''
}

function onPreviewSelected(file: File) {
  clearPendingPreview()
  pendingPreviewFile.value = file
  pendingPreviewUrl.value = URL.createObjectURL(file)
}

onBeforeUnmount(clearPendingPreview)

const form = reactive({
  classId: undefined as number | undefined,
  containerId: undefined as number | undefined,
  quantity: 1,
  remark: '',
  name: '',
  description: '',
  priceYuan: 0,
  status: 'normal',
  tagIds: [] as number[],
  detailMd: '',
})

const availableClasses = computed(() => props.classes.filter((item) => item.status !== 'deprecated'))
const containerOptions = computed(() => toContainerOptions(props.containers))

const rules = computed<FormRules>(() => ({
  classId:
    mode.value === 'existing'
      ? [{ required: true, message: t('item.classRequired'), trigger: 'change' }]
      : [],
  name:
    mode.value === 'new'
      ? [{ required: true, message: t('errors.name_required'), trigger: 'blur' }]
      : [],
  containerId: [{ required: true, message: t('errors.item_container_required'), trigger: 'change' }],
}))

watch(
  () => props.modelValue,
  (visible) => {
    if (!visible) return
    clearPendingPreview()
    mode.value = 'existing'
    form.classId = availableClasses.value[0]?.id ?? undefined
    form.containerId = undefined
    form.quantity = 1
    form.remark = ''
    form.name = ''
    form.description = ''
    form.priceYuan = 0
    form.status = 'normal'
    form.tagIds = []
    form.detailMd = ''
  },
)

async function submit() {
  const containerId = form.containerId
  const classId = form.classId
  if (!containerId) {
    ElMessage.warning(t('errors.item_container_required'))
    return
  }
  if (mode.value === 'existing' && !classId) {
    ElMessage.warning(t('item.classRequired'))
    return
  }
  if (mode.value === 'new' && !form.name.trim()) {
    ElMessage.warning(t('errors.name_required'))
    return
  }
  if (formRef.value) {
    const valid = await formRef.value.validate().catch(() => false)
    if (!valid) return
  }
  saving.value = true
  try {
    if (mode.value === 'existing') {
      await itemsApi.createItems(props.workspaceId, {
        item_class_id: classId as number,
        container_id: containerId,
        quantity: form.quantity,
        remark: form.remark,
      })
    } else {
      const result = await itemsApi.createWithClass(props.workspaceId, {
        class: {
          name: form.name.trim(),
          description: form.description,
          detail_md: form.detailMd,
          unit_price_cents: Math.round(form.priceYuan * 100),
          status: form.status,
          tag_ids: form.tagIds,
        },
        container_id: containerId,
        quantity: form.quantity,
        remark: form.remark,
      })
      if (pendingPreviewFile.value) {
        try {
          await itemsApi.uploadPreview(props.workspaceId, result.class.id, pendingPreviewFile.value)
        } catch (previewErr) {
          ElMessage.warning(
            t('itemClass.previewUploadFailedAfterSave', { message: errorMessage(previewErr) }),
          )
        }
      }
    }
    ElMessage.success(t('item.created'))
    clearPendingPreview()
    emit('saved')
    emit('update:modelValue', false)
  } catch (err) {
    ElMessage.error(errorMessage(err))
  } finally {
    saving.value = false
  }
}
</script>

<style scoped>
.mode-switch {
  margin-bottom: 16px;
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
