<template>
  <el-tag :type="tagType" size="small" effect="plain">{{ label }}</el-tag>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

const props = withDefaults(
  defineProps<{
    status: string
    kind?: 'item' | 'class' | 'outbound'
  }>(),
  { kind: 'item' },
)

const { t } = useI18n()

const label = computed(() => t(`item.status.${props.kind}.${props.status}`))

const tagType = computed(() => {
  if (props.status === 'deprecated') return 'info'
  if (props.status === 'out_of_stock' || props.status === 'out_stock') return 'warning'
  if (props.status === 'attached') return 'success'
  return 'primary'
})
</script>
