<template>
  <div class="template-preview" :style="{ aspectRatio: `${logicalWidth} / ${logicalHeight}` }">
    <img v-if="previewUrl" :src="previewUrl" :alt="alt" />
    <el-icon v-else class="is-loading"><Loading /></el-icon>
  </div>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { Loading } from '@element-plus/icons-vue'
import type {
  LabelTemplateBackground,
  LabelTemplateElement,
  LabelTemplateOrientation,
  LabelTemplatePaperSize,
} from '@/api/types'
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
    background?: LabelTemplateBackground
    workspaceId?: number
    templateId?: number
    updatedAt?: string
  }>(),
  {
    kind: 'item',
    target: undefined,
    alt: '',
    background: () => ({ kind: 'none' }),
    workspaceId: undefined,
    templateId: undefined,
    updatedAt: undefined,
  },
)

const { t } = useI18n()
const previewUrl = ref('')
let generation = 0

const logicalSize = computed(() => canvasSizeFor(props.paperSize, props.orientation))
const logicalWidth = computed(() => logicalSize.value.width)
const logicalHeight = computed(() => logicalSize.value.height)

watch(
  () => [
    props.paperSize,
    props.orientation,
    props.elements,
    props.kind,
    props.target,
    props.background?.kind,
    props.background?.builtin,
    props.workspaceId,
    props.templateId,
    props.updatedAt,
  ],
  async () => {
    const current = ++generation
    try {
      const target = props.target ?? sampleLabelTarget(props.kind)
      const rendered = await renderLabelTemplate(
        {
          paper_size: props.paperSize,
          orientation: props.orientation,
          elements: props.elements,
          background: props.background,
          workspace_id: props.workspaceId,
          id: props.templateId,
          updated_at: props.updatedAt,
        },
        target,
        (key) => t(key),
      )
      if (current === generation) previewUrl.value = rendered.previewUrl
    } catch {
      if (current === generation) previewUrl.value = ''
    }
  },
  { immediate: true, deep: true },
)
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
  image-rendering: auto;
}
</style>
