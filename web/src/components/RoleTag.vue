<template>
  <el-tag :type="tagType" effect="light" size="small">{{ $t(`role.${role}`) }}</el-tag>
</template>

<script setup lang="ts">
import { computed } from 'vue'

const props = defineProps<{ role: string }>()

const tagType = computed(() => {
  switch (props.role) {
    case 'super_admin':
      return 'danger'
    case 'owner':
      return 'warning'
    case 'admin':
      return 'primary'
    case 'member':
      return 'success'
    default:
      return 'info'
  }
})
</script>
