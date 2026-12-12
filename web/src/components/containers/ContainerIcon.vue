<template>
  <IconView
    :icon="icon"
    :size="size"
    :resolver="containerIconComponent"
    :url-for="(id: number) => containerIconUrl(workspaceId, id)"
  />
</template>

<script setup lang="ts">
import type { IconRef } from '@/api/types'
import { containerIconUrl } from '@/api/containers'
import IconView from '@/components/icons/IconView.vue'
import { containerIconComponent } from './iconMap'

withDefaults(
  defineProps<{
    icon: IconRef
    workspaceId: number
    size?: number
  }>(),
  { size: 18 },
)
</script>
