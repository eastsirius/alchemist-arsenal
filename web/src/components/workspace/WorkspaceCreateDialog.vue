<template>
  <el-dialog
    :model-value="modelValue"
    :title="t('workspace.create')"
    width="440px"
    class="arsenal-dialog"
    @update:model-value="$emit('update:modelValue', $event)"
  >
    <el-form label-position="top" @submit.prevent="submit">
      <el-form-item :label="t('workspace.name')">
        <el-input v-model="form.name" :placeholder="t('workspace.namePlaceholder')" maxlength="128" />
      </el-form-item>
      <el-form-item :label="t('workspace.description')">
        <el-input
          v-model="form.description"
          type="textarea"
          :rows="3"
          :placeholder="t('workspace.descriptionPlaceholder')"
          maxlength="1024"
        />
      </el-form-item>
    </el-form>
    <template #footer>
      <el-button @click="$emit('update:modelValue', false)">{{ t('common.cancel') }}</el-button>
      <el-button type="primary" :loading="creating" @click="submit">{{ t('common.create') }}</el-button>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { reactive, ref, watch } from 'vue'
import { ElMessage } from 'element-plus'
import { useI18n } from 'vue-i18n'
import type { Workspace } from '@/api/types'
import { useWorkspaceStore } from '@/stores/workspace'
import { errorMessage } from '@/api/client'

const props = defineProps<{ modelValue: boolean }>()

const emit = defineEmits<{
  (e: 'update:modelValue', value: boolean): void
  (e: 'created', workspace: Workspace): void
}>()

const { t } = useI18n()
const workspaces = useWorkspaceStore()
const creating = ref(false)
const form = reactive({ name: '', description: '' })

watch(
  () => props.modelValue,
  (visible) => {
    if (!visible) return
    form.name = ''
    form.description = ''
  },
)

async function submit() {
  if (!form.name.trim()) {
    ElMessage.warning(t('errors.name_required'))
    return
  }
  creating.value = true
  try {
    const workspace = await workspaces.create(form.name.trim(), form.description)
    emit('update:modelValue', false)
    emit('created', workspace)
    ElMessage.success(t('workspace.created'))
  } catch (err) {
    ElMessage.error(errorMessage(err))
  } finally {
    creating.value = false
  }
}
</script>
