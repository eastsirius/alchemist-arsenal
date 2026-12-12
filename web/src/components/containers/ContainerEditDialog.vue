<template>
  <el-dialog
    :model-value="modelValue"
    :title="isEdit ? t('container.editContainer') : t('container.newContainer')"
    width="480px"
    top="6vh"
    class="arsenal-dialog"
    @update:model-value="$emit('update:modelValue', $event)"
  >
    <el-form ref="formRef" :model="form" :rules="rules" label-position="top" @submit.prevent="submit">
      <el-form-item :label="t('container.name')" prop="name">
        <el-input
          v-model="form.name"
          maxlength="64"
          show-word-limit
          :placeholder="t('container.namePlaceholder')"
        />
      </el-form-item>

      <el-form-item :label="t('container.type')">
        <el-select v-model="typeId" style="width: 100%">
          <el-option
            v-for="item in types"
            :key="item.id"
            :value="item.id"
            :label="item.name"
          >
            <span class="type-option">
              <ContainerIcon :icon="item.icon" :workspace-id="workspaceId" :size="16" />
              <span>{{ item.name }}</span>
            </span>
          </el-option>
        </el-select>
      </el-form-item>

      <el-form-item v-if="!isEdit" :label="t('container.parent')">
        <el-tree-select
          v-model="parentId"
          :data="parentOptions"
          check-strictly
          default-expand-all
          :render-after-expand="false"
          style="width: 100%"
        />
      </el-form-item>

      <el-form-item :label="t('container.description')">
        <el-input
          v-model="form.description"
          type="textarea"
          :rows="3"
          maxlength="1024"
          :placeholder="t('container.descriptionPlaceholder')"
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
import type { Container, ContainerType } from '@/api/types'
import { containersApi } from '@/api/containers'
import { errorMessage } from '@/api/client'
import ContainerIcon from './ContainerIcon.vue'

interface ParentOption {
  value: number
  label: string
  children?: ParentOption[]
}

const props = defineProps<{
  modelValue: boolean
  workspaceId: number
  container: Container | null
  parentId: number
  types: ContainerType[]
  nodes: Container[]
}>()

const emit = defineEmits<{
  (e: 'update:modelValue', value: boolean): void
  (e: 'saved', container: Container): void
}>()

const { t } = useI18n()
const formRef = ref<FormInstance>()
const saving = ref(false)
const form = reactive({ name: '', description: '' })
const typeId = ref(0)
const parentId = ref(0)
const rules: FormRules = {
  name: [{ required: true, message: t('errors.name_required'), trigger: 'blur' }],
}

const isEdit = computed(() => props.container !== null)

const parentOptions = computed<ParentOption[]>(() => {
  const build = (list: Container[]): ParentOption[] =>
    list.map((item) => ({
      value: item.id,
      label: item.name,
      children: build(item.children || []),
    }))
  return [{ value: 0, label: t('container.root'), children: build(props.nodes) }]
})

watch(
  () => props.modelValue,
  (visible) => {
    if (!visible) return
    form.name = props.container?.name ?? ''
    form.description = props.container?.description ?? ''
    typeId.value = props.container?.container_type_id ?? props.types[0]?.id ?? 0
    parentId.value = props.container ? props.container.parent_id : props.parentId || 0
  },
)

async function submit() {
  if (!form.name.trim()) {
    ElMessage.warning(t('errors.name_required'))
    return
  }
  if (!typeId.value) {
    ElMessage.warning(t('container.typeRequired'))
    return
  }
  if (formRef.value) {
    const valid = await formRef.value.validate().catch(() => false)
    if (!valid) return
  }
  saving.value = true
  try {
    if (props.container) {
      const result = await containersApi.updateContainer(props.workspaceId, props.container.id, {
        name: form.name.trim(),
        description: form.description,
        container_type_id: typeId.value,
      })
      ElMessage.success(t('container.containerUpdated'))
      emit('saved', result)
    } else {
      const result = await containersApi.createContainer(props.workspaceId, {
        name: form.name.trim(),
        description: form.description,
        container_type_id: typeId.value,
        parent_id: parentId.value,
      })
      ElMessage.success(t('container.containerCreated'))
      emit('saved', result)
    }
    emit('update:modelValue', false)
  } catch (err) {
    ElMessage.error(errorMessage(err))
  } finally {
    saving.value = false
  }
}
</script>

<style scoped>
.type-option {
  display: flex;
  align-items: center;
  gap: 8px;
}
</style>
