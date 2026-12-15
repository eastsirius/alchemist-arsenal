<template>
  <div class="template-preview" :style="{ aspectRatio: `${logicalWidth} / ${logicalHeight}` }">
    <img v-if="previewUrl" :src="previewUrl" :alt="alt" />
    <el-icon v-else class="is-loading"><Loading /></el-icon>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { Loading } from '@element-plus/icons-vue'
import type { LabelTemplateElement, LabelTemplateOrientation, LabelTemplatePaperSize } from '@/api/types'
import type { LabelTarget } from '@/platform/printer/label-template'
import {
  canvasSizeFor,
  renderLabelTemplate,
  sampleLabelTarget,
} from '@/platform/printer/label-template'

const props = withDefaults(
  defineProps<{
    paperSize: LabelTemplatePaperSize
    orientation: LabelTemplateOrientation
    elements: LabelTemplateElement[]
    kind?: 'item' | 'container'
    target?: LabelTarget
    alt?: string
  }>(),
  {
    kind: 'item',
    target: undefined,
    alt: '',
  },
)

const { t } = useI18n()

const logicalSize = computed(() => canvasSizeFor(props.paperSize, props.orientation))
const logicalWidth = computed(() => logicalSize.value.width)
const logicalHeight = computed(() => logicalSize.value.height)

const previewUrl = computed(() => {
  try {
    const target = props.target ?? sampleLabelTarget(props.kind)
    return renderLabelTemplate(
      {
        paper_size: props.paperSize,
        orientation: props.orientation,
        elements: props.elements,
      },
      target,
      (key) => t(key),
    ).previewUrl
  } catch {
    return ''
  }
})
</script>

<style scoped>
.template-preview {
  display: grid;
  place-items: center;
  width: auto;
  height: 100%;
  max-width: 100%;
  overflow: hidden;
  border-radius: 6px;
  background: #ffffff;
}

.template-preview img {
  display: block;
  width: 100%;
  height: 100%;
  object-fit: contain;
  image-rendering: pixelated;
}
</style>
