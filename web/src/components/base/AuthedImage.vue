<template>
  <img v-if="resolved" :src="resolved" :alt="alt" />
</template>

<script setup lang="ts">
import { useAssetUrl } from '@/platform/asset-url'

const props = defineProps<{
  src?: string
  alt?: string
}>()

const resolved = useAssetUrl(() => props.src)
</script>
