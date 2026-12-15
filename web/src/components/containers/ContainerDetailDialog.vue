<template>
  <el-dialog
    :model-value="modelValue"
    :title="t('container.detailTitle')"
    width="min(520px, 94vw)"
    append-to-body
    @update:model-value="$emit('update:modelValue', $event)"
  >
    <el-descriptions v-if="target" :column="1" border>
      <el-descriptions-item :label="t('container.name')">{{ target.name }}</el-descriptions-item>
      <el-descriptions-item :label="t('container.type')">{{ target.type_name || '—' }}</el-descriptions-item>
      <el-descriptions-item :label="t('container.path')">{{ target.path || '—' }}</el-descriptions-item>
      <el-descriptions-item :label="t('common.description')">
        {{ target.description || '—' }}
      </el-descriptions-item>
      <el-descriptions-item :label="t('container.childCount')">{{ childrenCount }}</el-descriptions-item>
      <el-descriptions-item :label="t('item.createdAt')">
        {{ formatTime(target.created_at) }}
      </el-descriptions-item>
    </el-descriptions>

    <template #footer>
      <el-button @click="$emit('update:modelValue', false)">{{ t('common.close') }}</el-button>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import type { ContainerLabelTarget } from '@/platform/printer/label-template'

withDefaults(
  defineProps<{
    modelValue: boolean
    target: ContainerLabelTarget | null
    childrenCount?: number
  }>(),
  { childrenCount: 0 },
)

defineEmits<{
  (e: 'update:modelValue', value: boolean): void
}>()

const { t } = useI18n()

function formatTime(value: string) {
  if (!value) return '—'
  const date = new Date(value)
  return Number.isNaN(date.getTime()) ? value : date.toLocaleString()
}
</script>
