<template>
  <div class="variable-panel">
    <div class="panel-title">{{ t('labelTemplate.textVariables') }}</div>
    <p class="panel-hint">{{ t('labelTemplate.dragHint') }}</p>
    <div class="variable-list">
      <button
        v-for="variable in variables"
        :key="variable.key"
        class="variable-item"
        type="button"
        draggable="true"
        @dragstart="onDragStart($event, variable.key)"
        @click="$emit('add-variable', variable.key)"
      >
        <el-icon><Plus /></el-icon>
        <span>{{ t(variable.labelKey) }}</span>
      </button>
    </div>

    <div class="panel-title" style="margin-top: 18px">{{ t('labelTemplate.qrCode') }}</div>
    <el-button :icon="Grid" :disabled="hasQr" @click="$emit('add-qr')">
      {{ hasQr ? t('labelTemplate.qrAdded') : t('labelTemplate.addQr') }}
    </el-button>
    <p class="panel-hint">{{ t('labelTemplate.qrRule') }}</p>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { Grid, Plus } from '@element-plus/icons-vue'
import type { LabelTemplateKind } from '@/api/types'
import { labelVariablesFor } from '@/platform/printer/label-template'

const props = defineProps<{
  kind: LabelTemplateKind
  hasQr: boolean
}>()

defineEmits<{
  (e: 'add-variable', variable: string): void
  (e: 'add-qr'): void
}>()

const { t } = useI18n()
const variables = computed(() => labelVariablesFor(props.kind))

function onDragStart(event: DragEvent, variable: string) {
  if (!event.dataTransfer) return
  event.dataTransfer.setData('application/x-label-variable', variable)
  event.dataTransfer.setData('text/plain', variable)
  event.dataTransfer.effectAllowed = 'copy'
}
</script>

<style scoped>
.variable-panel {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.panel-title {
  font-size: 13px;
  font-weight: 600;
}

.panel-hint {
  margin: 0;
  color: var(--text-3);
  font-size: 12px;
  line-height: 1.5;
}

.variable-list {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.variable-item {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 8px 10px;
  border: 1px solid var(--border);
  border-radius: 8px;
  color: var(--text-1);
  font-size: 13px;
  text-align: left;
  background: var(--surface);
  cursor: grab;
}

.variable-item:hover {
  border-color: var(--el-color-primary);
  color: var(--el-color-primary);
}
</style>
