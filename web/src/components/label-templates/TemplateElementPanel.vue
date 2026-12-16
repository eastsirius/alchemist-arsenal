<template>
  <div v-if="element" class="element-panel">
    <template v-if="element.type === 'text'">
      <div class="panel-title">{{ t('labelTemplate.textProperties') }}</div>
      <div class="field">
        <span class="field-label">{{ t('labelTemplate.variable') }}</span>
        <span class="field-value">{{ t(variableLabelKey) }}</span>
      </div>
      <div class="field">
        <span class="field-label">{{ t('labelTemplate.align') }}</span>
        <el-radio-group
          :model-value="element.align"
          size="small"
          @update:model-value="update({ align: $event as LabelTemplateTextElement['align'] })"
        >
          <el-radio-button value="left">{{ t('labelTemplate.alignLeft') }}</el-radio-button>
          <el-radio-button value="center">{{ t('labelTemplate.alignCenter') }}</el-radio-button>
          <el-radio-button value="right">{{ t('labelTemplate.alignRight') }}</el-radio-button>
        </el-radio-group>
      </div>
      <div class="field">
        <span class="field-label">{{ t('labelTemplate.fontSize') }}</span>
        <el-input-number
          :model-value="element.font_size"
          :min="6"
          :max="32"
          size="small"
          @update:model-value="update({ font_size: Number($event) || 14 })"
        />
      </div>
      <div class="field">
        <span class="field-label">{{ t('labelTemplate.bold') }}</span>
        <el-switch
          :model-value="Boolean(element.bold)"
          @update:model-value="update({ bold: Boolean($event) })"
        />
      </div>
    </template>

    <template v-else>
      <div class="panel-title">{{ t('labelTemplate.qrCode') }}</div>
      <p class="panel-hint">{{ t('labelTemplate.qrRule') }}</p>
    </template>

    <el-button type="danger" plain :icon="Delete" @click="$emit('remove')">
      {{ t('labelTemplate.removeElement') }}
    </el-button>
  </div>
  <div v-else class="panel-empty">{{ t('labelTemplate.selectElementHint') }}</div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { Delete } from '@element-plus/icons-vue'
import type { LabelTemplateElement, LabelTemplateTextElement } from '@/api/types'
import { labelVariablesFor } from '@/platform/printer/label-template'

const props = defineProps<{
  element: LabelTemplateElement | null
  kind: 'item' | 'container'
}>()

const emit = defineEmits<{
  (e: 'update', patch: Partial<LabelTemplateTextElement>): void
  (e: 'remove'): void
}>()

const { t } = useI18n()

const variableLabelKey = computed(() => {
  const element = props.element
  if (!element || element.type !== 'text') return ''
  const found = labelVariablesFor(props.kind).find((entry) => entry.key === element.variable)
  return found?.labelKey ?? element.variable
})

function update(patch: Partial<LabelTemplateTextElement>) {
  emit('update', patch)
}
</script>

<style scoped>
.element-panel {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.panel-title {
  font-size: 13px;
  font-weight: 600;
}

.panel-hint,
.panel-empty {
  margin: 0;
  color: var(--text-3);
  font-size: 12px;
  line-height: 1.5;
}

.panel-empty {
  padding: 12px 0;
}

.field {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.field-label {
  color: var(--text-2);
  font-size: 12px;
}

.field-value {
  font-size: 13px;
  font-weight: 500;
  text-align: right;
}
</style>
