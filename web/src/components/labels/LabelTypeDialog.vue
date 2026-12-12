<template>
  <el-dialog
    :model-value="modelValue"
    :title="isEdit ? t('label.editType') : t('label.newType')"
    width="460px"
    top="6vh"
    class="arsenal-dialog"
    @update:model-value="$emit('update:modelValue', $event)"
  >
    <el-form ref="formRef" :model="form" :rules="rules" label-position="top" @submit.prevent="submit">
      <el-form-item :label="t('label.typeName')" prop="name">
        <el-input
          v-model="form.name"
          maxlength="64"
          show-word-limit
          :placeholder="t('label.typeNamePlaceholder')"
        />
      </el-form-item>
      <el-form-item :label="t('label.typeDescription')">
        <el-input
          v-model="form.description"
          type="textarea"
          :rows="3"
          maxlength="1024"
          :placeholder="t('label.typeDescriptionPlaceholder')"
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
import type { LabelType } from '@/api/types'
import { labelsApi } from '@/api/labels'
import { errorMessage } from '@/api/client'

const props = defineProps<{
  modelValue: boolean
  workspaceId: number
  type: LabelType | null
}>()

const emit = defineEmits<{
  (e: 'update:modelValue', value: boolean): void
  (e: 'saved', type: LabelType): void
}>()

const { t } = useI18n()
const formRef = ref<FormInstance>()
const saving = ref(false)
const form = reactive({ name: '', description: '' })
const rules: FormRules = {
  name: [{ required: true, message: t('errors.name_required'), trigger: 'blur' }],
}

const isEdit = computed(() => props.type !== null)

watch(
  () => props.modelValue,
  (visible) => {
    if (!visible) return
    form.name = props.type?.name ?? ''
    form.description = props.type?.description ?? ''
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
    const payload = { name: form.name.trim(), description: form.description }
    const result = props.type
      ? await labelsApi.updateType(props.workspaceId, props.type.id, payload)
      : await labelsApi.createType(props.workspaceId, payload)
    ElMessage.success(props.type ? t('label.typeUpdated') : t('label.typeCreated'))
    emit('saved', result)
    emit('update:modelValue', false)
  } catch (err) {
    ElMessage.error(errorMessage(err))
  } finally {
    saving.value = false
  }
}
</script>
