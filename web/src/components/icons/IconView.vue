<template>
  <el-icon v-if="icon.kind === 'builtin'" :size="size" class="arsenal-icon">
    <component :is="resolver(icon.key)" />
  </el-icon>
  <AuthedImage
    v-else-if="icon.kind === 'upload' && icon.id"
    :src="urlFor(icon.id)"
    class="arsenal-icon arsenal-icon-upload"
    :style="{ width: `${size}px`, height: `${size}px` }"
    alt=""
  />
  <el-icon v-else :size="size" class="arsenal-icon">
    <component :is="resolver()" />
  </el-icon>
</template>

<script setup lang="ts">
import type { Component } from 'vue'
import type { IconRef } from '@/api/types'
import AuthedImage from '@/components/base/AuthedImage.vue'

withDefaults(
  defineProps<{
    icon: IconRef
    resolver: (key?: string) => Component
    urlFor: (id: number) => string
    size?: number
  }>(),
  { size: 18 },
)
</script>

<style scoped>
.arsenal-icon {
  flex: none;
  color: var(--arsenal-accent, #8a6d3b);
}

.arsenal-icon-upload {
  object-fit: contain;
  border-radius: 4px;
}
</style>
