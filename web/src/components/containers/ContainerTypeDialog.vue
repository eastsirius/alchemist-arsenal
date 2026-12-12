<template>
  <el-dialog
    :model-value="modelValue"
    :title="isEdit ? t('container.editType') : t('container.newType')"
    width="460px"
    top="6vh"
    class="arsenal-dialog"
    @update:model-value="$emit('update:modelValue', $event)"
  >
    <el-form ref="formRef" :model="form" :rules="rules" label-position="top" @submit.prevent="submit">
      <el-form-item :label="t('container.typeName')" prop="name">
        <el-input
          v-model="form.name"
          maxlength="64"
          show-word-limit
          :placeholder="t('container.typeNamePlaceholder')"
        />
      </el-form-item>
      <el-form-item :label="t('container.icon')">
        <ContainerIconPicker v-model="icon" :workspace-id="workspaceId" />
      </el-form-item>
      <el-form-item :label="t('container.description')">
        <el-input
          v-model="form.description"
          type="textarea"
          :rows="3"
          maxlength="1024"
          :placeholder="t('container.typeDescriptionPlaceholder')"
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
import type { ContainerType, IconRef } from '@/api/types'
import { containersApi } from '@/api/containers'
import { errorMessage } from '@/api/client'
import ContainerIconPicker from './ContainerIconPicker.vue'

const props = defineProps<{
  modelValue: boolean
  workspaceId: number
  type: ContainerType | null
}>()

const emit = defineEmits<{
  (e: 'update:modelValue', value: boolean): void
  (e: 'saved', type: ContainerType): void
}>()

const { t } = useI18n()
const formRef = ref<FormInstance>()
const saving = ref(false)
const form = reactive({ name: '', description: '' })
const icon = ref<IconRef>({ kind: 'builtin', key: 'CollectionTag' })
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
    icon.value = props.type ? { ...props.type.icon } : { kind: 'builtin', key: 'CollectionTag' }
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
    const payload = { name: form.name.trim(), description: form.description, icon: icon.value }
    const result = props.type
      ? await containersApi.updateType(props.workspaceId, props.type.id, payload)
      : await containersApi.createType(props.workspaceId, payload)
    ElMessage.success(props.type ? t('container.typeUpdated') : t('container.typeCreated'))
    emit('saved', result)
    emit('update:modelValue', false)
  } catch (err) {
    ElMessage.error(errorMessage(err))
  } finally {
    saving.value = false
  }
}
</script>
