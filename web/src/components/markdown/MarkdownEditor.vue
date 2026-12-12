<template>
  <MdEditor
    v-model="value"
    language="zh-CN"
    :sanitize="sanitize"
    :preview="true"
    class="markdown-editor"
  />
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { MdEditor } from 'md-editor-v3'
import DOMPurify from 'dompurify'
import 'md-editor-v3/lib/style.css'

const props = defineProps<{ modelValue: string }>()
const emit = defineEmits<{
  (e: 'update:modelValue', value: string): void
}>()

const value = computed({
  get: () => props.modelValue,
  set: (val: string) => emit('update:modelValue', val),
})

function sanitize(html: string) {
  return DOMPurify.sanitize(html)
}
</script>

<style scoped>
.markdown-editor {
  height: 340px;
}

@media (max-width: 720px) {
  .markdown-editor {
    height: 300px;
  }
}
</style>
