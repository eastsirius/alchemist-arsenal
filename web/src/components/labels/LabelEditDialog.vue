<template>
  <el-dialog
    :model-value="modelValue"
    :title="isEdit ? t('label.editLabel') : t('label.newLabel')"
    width="520px"
    top="6vh"
    class="arsenal-dialog"
    @update:model-value="$emit('update:modelValue', $event)"
  >
    <el-form ref="formRef" :model="form" :rules="rules" label-position="top" @submit.prevent="submit">
      <el-form-item :label="t('label.name')" prop="name">
        <el-input
          v-model="form.name"
          maxlength="64"
          show-word-limit
          :placeholder="t('label.namePlaceholder')"
        />
      </el-form-item>

      <el-form-item :label="t('label.childOf')">
        <el-tree-select
          v-model="parentId"
          :data="parentOptions"
          check-strictly
          default-expand-all
          :render-after-expand="false"
          style="width: 100%"
        />
      </el-form-item>

      <el-form-item :label="t('label.icon')">
        <IconPicker v-model="icon" :workspace-id="workspaceId" />
      </el-form-item>

      <el-form-item :label="t('label.description')">
        <el-input
          v-model="form.description"
          type="textarea"
          :rows="3"
          maxlength="1024"
          :placeholder="t('label.descriptionPlaceholder')"
        />
      </el-form-item>
    </el-form>

    <template #footer>
      <el-button @click="$emit('update:modelValue', false)">{{ t('common.cancel') }}</el-button>
      <el-button type="primary" :loading="saving" @click="submit">{{ t('common.save') }}</el-button>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import { ElMessage, type FormInstance, type FormRules } from 'element-plus'
import { useI18n } from 'vue-i18n'
import type { Label, LabelIconRef } from '@/api/types'
import { labelsApi } from '@/api/labels'
import { errorMessage } from '@/api/client'
import IconPicker from './IconPicker.vue'

interface ParentOption {
  value: number
  label: string
  children?: ParentOption[]
}

const props = defineProps<{
  modelValue: boolean
  workspaceId: number
  typeId: number
  label: Label | null
  parentId: number
  nodes: Label[]
}>()

const emit = defineEmits<{
  (e: 'update:modelValue', value: boolean): void
  (e: 'saved', label: Label): void
}>()

const { t } = useI18n()
const formRef = ref<FormInstance>()
const saving = ref(false)
const form = reactive({ name: '', description: '' })
const parentId = ref(0)
const icon = ref<LabelIconRef>({ kind: 'builtin', key: 'CollectionTag' })

const rules: FormRules = {
  name: [{ required: true, message: t('errors.name_required'), trigger: 'blur' }],
}

const isEdit = computed(() => props.label !== null)

const excludedIds = computed(() => {
  const ids = new Set<number>()
  if (!props.label) return ids
  ids.add(props.label.id)
  const walk = (list: Label[]) => {
    for (const item of list) {
      ids.add(item.id)
      walk(item.children || [])
    }
  }
  walk(props.label.children || [])
  return ids
})

const parentOptions = computed<ParentOption[]>(() => {
  const build = (list: Label[]): ParentOption[] =>
    list
      .filter((item) => !excludedIds.value.has(item.id))
      .map((item) => ({
        value: item.id,
        label: item.name,
        children: build(item.children || []),
      }))
  return [{ value: 0, label: t('label.root'), children: build(props.nodes) }]
})

watch(
  () => props.modelValue,
  (visible) => {
    if (!visible) return
    form.name = props.label?.name ?? ''
    form.description = props.label?.description ?? ''
    parentId.value = props.label ? props.label.parent_id : props.parentId || 0
    icon.value = props.label ? { ...props.label.icon } : { kind: 'builtin', key: 'CollectionTag' }
  },
)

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
      parent_id: parentId.value,
      icon: icon.value,
    }
    const result = props.label
      ? await labelsApi.updateLabel(props.workspaceId, props.typeId, props.label.id, payload)
      : await labelsApi.createLabel(props.workspaceId, props.typeId, payload)
    ElMessage.success(props.label ? t('label.labelUpdated') : t('label.labelCreated'))
    emit('saved', result)
    emit('update:modelValue', false)
  } catch (err) {
    ElMessage.error(errorMessage(err))
  } finally {
    saving.value = false
  }
}
</script>
