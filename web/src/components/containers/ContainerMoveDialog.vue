<template>
  <el-dialog
    :model-value="modelValue"
    :title="t('container.move')"
    width="420px"
    top="6vh"
    class="arsenal-dialog"
    @update:model-value="$emit('update:modelValue', $event)"
  >
    <p class="move-hint">{{ t('container.moveHint', { name: container?.name || '' }) }}</p>
    <el-tree-select
      v-model="targetParentId"
      :data="parentOptions"
      check-strictly
      default-expand-all
      :render-after-expand="false"
      style="width: 100%"
    />
    <template #footer>
      <el-button @click="$emit('update:modelValue', false)">{{ t('common.cancel') }}</el-button>
      <el-button type="primary" :loading="saving" @click="submit">{{ t('common.confirm') }}</el-button>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { ElMessage } from 'element-plus'
import { useI18n } from 'vue-i18n'
import type { Container } from '@/api/types'
import { containersApi } from '@/api/containers'
import { errorMessage } from '@/api/client'

interface ParentOption {
  value: number
  label: string
  children?: ParentOption[]
}

const props = defineProps<{
  modelValue: boolean
  workspaceId: number
  container: Container | null
  nodes: Container[]
}>()

const emit = defineEmits<{
  (e: 'update:modelValue', value: boolean): void
  (e: 'moved', container: Container): void
}>()

const { t } = useI18n()
const saving = ref(false)
const targetParentId = ref(0)

const excludedIds = computed(() => {
  const ids = new Set<number>()
  if (!props.container) return ids
  ids.add(props.container.id)
  const walk = (list: Container[]) => {
    for (const item of list) {
      ids.add(item.id)
      walk(item.children || [])
    }
  }
  walk(props.container.children || [])
  return ids
})

const parentOptions = computed<ParentOption[]>(() => {
  const build = (list: Container[]): ParentOption[] =>
    list
      .filter((item) => !excludedIds.value.has(item.id))
      .map((item) => ({
        value: item.id,
        label: item.name,
        children: build(item.children || []),
      }))
  return [{ value: 0, label: t('container.root'), children: build(props.nodes) }]
})

watch(
  () => props.modelValue,
  (visible) => {
    if (visible) {
      targetParentId.value = props.container?.parent_id ?? 0
    }
  },
)

async function submit() {
  if (!props.container) return
  saving.value = true
  try {
    const result = await containersApi.moveContainer(
      props.workspaceId,
      props.container.id,
      targetParentId.value,
    )
    ElMessage.success(t('container.moved'))
    emit('moved', result)
    emit('update:modelValue', false)
  } catch (err) {
    ElMessage.error(errorMessage(err))
  } finally {
    saving.value = false
  }
}
</script>

<style scoped>
.move-hint {
  margin: 0 0 12px;
  color: var(--arsenal-muted);
  font-size: 13px;
  line-height: 1.6;
}
</style>
