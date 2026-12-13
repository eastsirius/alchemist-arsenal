<template>
  <el-icon v-if="icon.kind === 'builtin'" :size="size" class="label-icon">
    <component :is="component" />
  </el-icon>
  <AuthedImage
    v-else-if="icon.kind === 'upload' && icon.id"
    :src="labelIconUrl(workspaceId, icon.id)"
    class="label-icon label-icon-upload"
    :style="{ width: `${size}px`, height: `${size}px` }"
    alt=""
  />
  <el-icon v-else :size="size" class="label-icon">
    <CollectionTag />
  </el-icon>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { CollectionTag } from '@element-plus/icons-vue'
import type { LabelIconRef } from '@/api/types'
import { labelIconUrl } from '@/api/labels'
import AuthedImage from '@/components/base/AuthedImage.vue'
import { labelIconComponent } from './iconMap'

const props = withDefaults(
  defineProps<{
    icon: LabelIconRef
    workspaceId: number
    size?: number
  }>(),
  { size: 18 },
)

const component = computed(() => labelIconComponent(props.icon.key))
</script>

<style scoped>
.label-icon {
  flex: none;
  color: var(--arsenal-accent, #8a6d3b);
}

.label-icon-upload {
  object-fit: contain;
  border-radius: 4px;
}
</style>
