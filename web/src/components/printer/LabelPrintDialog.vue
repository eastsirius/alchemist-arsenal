<template>
  <el-dialog
    :model-value="modelValue"
    :title="t('printer.printDialogTitle')"
    width="min(620px, 94vw)"
    append-to-body
    @update:model-value="$emit('update:modelValue', $event)"
  >
    <div class="print-body">
      <div class="label-preview">
        <div
          class="label-paper"
          :class="{ landscape: selectedTemplate?.orientation === 'landscape' }"
        >
          <img v-if="previewUrl" :src="previewUrl" :alt="t('printer.previewAlt')" />
          <el-icon v-else-if="loadingTemplates || renderLoading" class="is-loading"><Loading /></el-icon>
          <span v-else class="preview-empty">{{ t('labelTemplate.noPreview') }}</span>
        </div>
        <span class="label-spec">{{ labelSpec }}</span>
      </div>

      <div class="print-form">
        <div v-if="targetTitle" class="print-item">
          <div class="print-item-name">{{ targetTitle }}</div>
          <div class="print-item-meta">{{ targetMeta }}</div>
        </div>

        <div v-if="!loadingTemplates && templates.length === 0" class="no-templates">
          <p>{{ t('labelTemplate.noTemplates') }}</p>
          <el-button
            v-if="canManageTemplate"
            size="small"
            type="primary"
            plain
            @click="goCreateTemplate"
          >
            {{ t('labelTemplate.create') }}
          </el-button>
        </div>

        <template v-else>
          <el-form label-position="top" class="print-options">
            <el-form-item :label="t('labelTemplate.selectTemplate')" class="template-field">
              <el-select
                v-model="selectedTemplateId"
                style="width: 100%"
                :disabled="printer.printing"
                :placeholder="t('labelTemplate.selectTemplate')"
              >
                <el-option
                  v-for="template in templates"
                  :key="template.id"
                  :value="template.id"
                  :label="template.name"
                />
              </el-select>
            </el-form-item>
          </el-form>

          <template v-if="isApp">
            <div class="printer-row">
              <div class="printer-row-text">
                <template v-if="printer.connected && printer.connectedDevice">
                  <span class="printer-row-name">{{ printer.connectedDevice.name }}</span>
                  <span class="printer-row-meta">{{ printer.connectedDevice.address }}</span>
                </template>
                <template v-else-if="printer.savedPrinter">
                  <span class="printer-row-name">{{ printer.savedPrinter.name }}</span>
                  <span class="printer-row-meta">{{ printer.savedPrinter.address }}</span>
                </template>
                <span v-else class="printer-row-meta">{{ t('printer.noSavedPrinter') }}</span>
              </div>
              <el-button size="small" :disabled="printer.printing" @click="scanVisible = true">
                {{ printer.savedPrinter ? t('printer.changePrinter') : t('printer.selectPrinter') }}
              </el-button>
            </div>

            <el-form label-position="top" class="print-options">
              <el-form-item :label="t('printer.density')">
                <el-radio-group v-model="density" :disabled="printer.printing">
                  <el-radio-button :value="0">{{ t('printer.densityLight') }}</el-radio-button>
                  <el-radio-button :value="1">{{ t('printer.densityNormal') }}</el-radio-button>
                  <el-radio-button :value="2">{{ t('printer.densityDark') }}</el-radio-button>
                </el-radio-group>
              </el-form-item>
              <el-form-item :label="t('printer.copies')">
                <el-input-number v-model="copies" :min="1" :max="5" :disabled="printer.printing" />
              </el-form-item>
            </el-form>
          </template>

          <el-alert
            v-else
            :title="t('printer.onlyAndroid')"
            type="info"
            :closable="false"
            show-icon
          />

          <el-alert
            v-if="errorText"
            :title="errorText"
            type="error"
            :closable="false"
            show-icon
          />
        </template>
      </div>
    </div>

    <template #footer>
      <el-button :disabled="printer.printing" @click="close">{{ t('common.close') }}</el-button>
      <el-button
        type="primary"
        :loading="printer.printing"
        :disabled="!canPrint"
        @click="print"
      >
        {{ printLabel }}
      </el-button>
    </template>
  </el-dialog>

  <PrinterScanDialog v-if="isApp" v-model="scanVisible" @connected="onConnected" />
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { Loading } from '@element-plus/icons-vue'
import { useI18n } from 'vue-i18n'
import type { LabelTemplate, LabelTemplateKind } from '@/api/types'
import { labelTemplatesApi } from '@/api/label-templates'
import { errorMessage } from '@/api/client'
import native from '@native'
import { isAppBuild } from '@/platform/target'
import {
  canvasSizeFor,
  renderLabelTemplate,
  type LabelTarget,
} from '@/platform/printer/label-template'
import { printerErrorCode, usePrinterStore } from '@/stores/printer'
import PrinterScanDialog from './PrinterScanDialog.vue'

const props = withDefaults(
  defineProps<{
    modelValue: boolean
    workspaceId: number
    kind: LabelTemplateKind
    target: LabelTarget | null
    canManageTemplate?: boolean
  }>(),
  { canManageTemplate: false },
)

const emit = defineEmits<{
  (e: 'update:modelValue', value: boolean): void
}>()

const { t } = useI18n()
const router = useRouter()
const printer = usePrinterStore()

const isApp = isAppBuild
const templates = ref<LabelTemplate[]>([])
const selectedTemplateId = ref<number | null>(null)
const loadingTemplates = ref(false)
const density = ref(1)
const copies = ref(1)
const errorCode = ref('')
const scanVisible = ref(false)

const selectedTemplate = computed(
  () => templates.value.find((template) => template.id === selectedTemplateId.value) ?? null,
)

const lastTemplateKey = computed(
  () => `arsenal.labelPrint.lastTemplate.${props.workspaceId}.${props.kind}`,
)

const targetTitle = computed(() => {
  if (!props.target) return ''
  return props.target.kind === 'item'
    ? props.target.item.item_class?.name || props.target.item.uid
    : props.target.container.name
})

const targetMeta = computed(() => {
  if (!props.target) return ''
  return props.target.kind === 'item' ? props.target.item.remark || props.target.item.uid : props.target.container.path
})

const labelSpec = computed(() => {
  const template = selectedTemplate.value
  if (!template) return t('printer.labelSpec')
  const size = canvasSizeFor(template.paper_size, template.orientation)
  return `${t('labelTemplate.paperDeliQ1A')} · ${size.width} × ${size.height} ${t('labelTemplate.dots')}`
})

const renderState = ref({
  previewUrl: '',
  bitmapBase64: '',
  error: '',
  loading: false,
})
let renderGeneration = 0

watch(
  () => [props.modelValue, selectedTemplate.value, props.target] as const,
  async ([visible, template, target]) => {
    const current = ++renderGeneration
    if (!visible || !template || !target) {
      renderState.value = { previewUrl: '', bitmapBase64: '', error: '', loading: false }
      return
    }
    renderState.value = { ...renderState.value, error: '', loading: true }
    try {
      const rendered = await renderLabelTemplate(template, target, (key) => t(key))
      if (current !== renderGeneration) return
      renderState.value = {
        previewUrl: rendered.previewUrl,
        bitmapBase64: rendered.bitmapBase64,
        error: '',
        loading: false,
      }
    } catch (error) {
      if (current !== renderGeneration) return
      renderState.value = {
        previewUrl: '',
        bitmapBase64: '',
        error: printerErrorCode(error, 'LABEL_RENDER_UNAVAILABLE'),
        loading: false,
      }
    }
  },
  { immediate: true },
)

const previewUrl = computed(() => renderState.value.previewUrl)
const renderLoading = computed(() => renderState.value.loading)

const errorText = computed(() => {
  const code = errorCode.value || renderState.value.error
  if (!code) return ''
  const key = `printer.errors.${code}`
  const text = t(key)
  if (text !== key) return text
  const base = code.split(':')[0]
  const baseKey = `printer.errors.${base}`
  const baseText = t(baseKey)
  return baseText !== baseKey ? baseText : code
})

const canPrint = computed(
  () =>
    Boolean(
      isApp &&
        props.target &&
        selectedTemplate.value &&
        renderState.value.bitmapBase64 &&
        !renderState.value.loading &&
        !printer.printing &&
        !loadingTemplates.value,
    ),
)

const printLabel = computed(() => {
  if (printer.printing && printer.printCopies > 1) {
    return t('printer.printingProgress', {
      copy: Math.max(printer.printCopy, 1),
      copies: printer.printCopies,
    })
  }
  return printer.printing ? t('printer.printing') : t('printer.print')
})

async function loadTemplates() {
  loadingTemplates.value = true
  selectedTemplateId.value = null
  try {
    const list = await labelTemplatesApi.list(props.workspaceId, props.kind)
    templates.value = list
    if (list.length === 0) return
    let lastId: number | null = null
    try {
      const raw = await native.getPreference(lastTemplateKey.value)
      if (raw) {
        const parsed = Number(raw)
        if (Number.isFinite(parsed) && parsed > 0) lastId = parsed
      }
    } catch {
      /* ignore preference errors */
    }
    const preferred = lastId ? list.find((template) => template.id === lastId) : null
    selectedTemplateId.value = preferred ? preferred.id : list[0].id
  } catch (err) {
    templates.value = []
    ElMessage.error(errorMessage(err))
  } finally {
    loadingTemplates.value = false
  }
}

watch(
  () => [props.modelValue, props.kind, props.workspaceId] as const,
  async ([visible]) => {
    if (!visible) return
    errorCode.value = ''
    scanVisible.value = false
    if (isApp) await printer.ensureReady()
    await loadTemplates()
  },
)

async function print() {
  if (!canPrint.value || !selectedTemplate.value || !props.target) return
  errorCode.value = ''
  const templateId = selectedTemplate.value.id
  try {
    if (!renderState.value.bitmapBase64) return
    await printer.printLabel(renderState.value.bitmapBase64, {
      density: density.value,
      copies: copies.value,
    })
    try {
      await native.setPreference(lastTemplateKey.value, String(templateId))
    } catch {
      /* ignore preference errors */
    }
    ElMessage.success(t('printer.printSuccess', { copies: copies.value }))
  } catch (error) {
    const code = printerErrorCode(error, 'PRINT_FAILED')
    errorCode.value = code
    if (code === 'NO_PRINTER') {
      scanVisible.value = true
    }
  }
}

function onConnected() {
  errorCode.value = ''
}

function goCreateTemplate() {
  emit('update:modelValue', false)
  void router.push({
    name: 'workspace-label-template-new',
    params: { id: String(props.workspaceId) },
    query: { kind: props.kind },
  })
}

function close() {
  emit('update:modelValue', false)
}
</script>

<style scoped>
.print-body {
  display: flex;
  gap: 20px;
  align-items: flex-start;
}

.label-preview {
  display: flex;
  flex: none;
  flex-direction: column;
  align-items: center;
  gap: 8px;
}

.label-paper {
  display: grid;
  place-items: center;
  width: 144px;
  aspect-ratio: 96 / 240;
  padding: 8px;
  border: 1px solid var(--border);
  border-radius: 12px;
  background: var(--surface);
  box-shadow: var(--shadow-1);
}

.label-paper.landscape {
  width: 220px;
  aspect-ratio: 240 / 96;
}

.label-paper img {
  width: 100%;
  height: 100%;
  object-fit: contain;
  image-rendering: auto;
  border-radius: 4px;
  background: #ffffff;
}

.preview-empty {
  color: var(--text-3);
  font-size: 12px;
  text-align: center;
}

.label-spec {
  color: var(--text-3);
  font-size: 11px;
  text-align: center;
}

.print-form {
  display: flex;
  flex: 1;
  flex-direction: column;
  gap: 14px;
  min-width: 0;
}

.print-item {
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.print-item-name {
  font-size: 15px;
  font-weight: 600;
  word-break: break-word;
}

.print-item-meta {
  color: var(--text-2);
  font-size: 12px;
  word-break: break-all;
}

.no-templates {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 8px;
  padding: 12px;
  border: 1px solid var(--border);
  border-radius: 10px;
  background: var(--surface);
}

.no-templates p {
  margin: 0;
  color: var(--text-2);
  font-size: 13px;
}

.printer-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  padding: 10px 12px;
  border: 1px solid var(--border);
  border-radius: 10px;
  background: var(--surface);
}

.printer-row-text {
  display: flex;
  flex-direction: column;
  gap: 2px;
  min-width: 0;
}

.printer-row-name {
  font-size: 13px;
  font-weight: 600;
}

.printer-row-meta {
  color: var(--text-2);
  font-size: 12px;
  word-break: break-all;
}

.template-field {
  width: 100%;
}

.template-field :deep(.el-form-item__content) {
  width: 100%;
}

.print-options {
  display: flex;
  flex-wrap: wrap;
  gap: 8px 18px;
}

.print-options :deep(.el-form-item) {
  margin-bottom: 0;
}

@media (max-width: 560px) {
  .print-body {
    flex-direction: column;
    align-items: stretch;
  }

  .label-preview {
    align-self: center;
  }
}
</style>
