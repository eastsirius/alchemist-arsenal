<template>
  <span class="price-text">{{ text }}</span>
</template>

<script setup lang="ts">
import { computed } from 'vue'

const props = defineProps<{ cents: number }>()

const text = computed(() => `¥${(props.cents / 100).toFixed(2)}`)
</script>

<style scoped>
.price-text {
  font-variant-numeric: tabular-nums;
}
</style>
