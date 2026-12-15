<template>
  <el-dialog
    :model-value="modelValue"
    :title="t('printer.printDialogTitle')"
    width="min(580px, 94vw)"
    append-to-body
    @update:model-value="$emit('update:modelValue', $event)"
  >
    <div v-if="item" class="print-body">
      <div class="label-preview">
        <div class="label-paper">
          <img v-if="previewUrl" :src="previewUrl" :alt="t('printer.previewAlt')" />
          <el-icon v-else class="is-loading"><Loading /></el-icon>
        </div>
        <span class="label-spec">{{ t('printer.labelSpec') }}</span>
      </div>

      <div class="print-form">
        <div class="print-item">
          <div class="print-item-name">{{ item.item_class.name }}</div>
          <div class="print-item-meta">{{ item.remark || item.uid }}</div>
        </div>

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

        <el-alert
          v-if="errorText"
          :title="errorText"
          type="error"
          :closable="false"
          show-icon
        />
      </div>
    </div>

    <template #footer>
      <el-button :disabled="printer.printing" @click="close">{{ t('common.close') }}</el-button>
      <el-button type="primary" :loading="printer.printing" :disabled="!canPrint" @click="print">
        {{ printLabel }}
      </el-button>
    </template>
  </el-dialog>

  <PrinterScanDialog v-model="scanVisible" @connected="onConnected" />
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { ElMessage } from 'element-plus'
import { Loading } from '@element-plus/icons-vue'
import { useI18n } from 'vue-i18n'
import type { Item } from '@/api/types'
import { renderItemLabel } from '@/platform/printer/label'
import { printerErrorCode, usePrinterStore } from '@/stores/printer'
import PrinterScanDialog from './PrinterScanDialog.vue'

const props = defineProps<{
  modelValue: boolean
  item: Item | null
}>()

const emit = defineEmits<{
  (e: 'update:modelValue', value: boolean): void
}>()

const { t } = useI18n()
const printer = usePrinterStore()

const density = ref(1)
const copies = ref(1)
const previewUrl = ref('')
const previewError = ref('')
const errorCode = ref('')
const scanVisible = ref(false)

const canPrint = computed(() => Boolean(props.item && previewUrl.value && !printer.printing))

const errorText = computed(() => {
  const code = errorCode.value || previewError.value
  if (!code) return ''
  const key = `printer.errors.${code}`
  const text = t(key)
  if (text !== key) return text
  const base = code.split(':')[0]
  const baseKey = `printer.errors.${base}`
  const baseText = t(baseKey)
  return baseText !== baseKey ? baseText : code
})

const printLabel = computed(() => {
  if (printer.printing && printer.printCopies > 1) {
    return t('printer.printingProgress', {
      copy: Math.max(printer.printCopy, 1),
      copies: printer.printCopies,
    })
  }
  return printer.printing ? t('printer.printing') : t('printer.print')
})

watch(
  () => [props.modelValue, props.item] as const,
  async ([visible, item]) => {
    if (!visible) return
    errorCode.value = ''
    previewError.value = ''
    await printer.ensureReady()
    if (!item) {
      previewUrl.value = ''
      return
    }
    try {
      previewUrl.value = renderItemLabel(item).previewUrl
    } catch (error) {
      previewUrl.value = ''
      previewError.value = printerErrorCode(error, 'LABEL_RENDER_UNAVAILABLE')
    }
  },
)

async function print() {
  if (!props.item || printer.printing) return
  errorCode.value = ''
  try {
    await printer.printItemLabel(props.item, {
      density: density.value,
      copies: copies.value,
    })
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

.label-paper img {
  width: 100%;
  height: 100%;
  image-rendering: pixelated;
  border-radius: 4px;
  background: #ffffff;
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
  color: var(--text-3);
  font-family: var(--font-mono);
  font-size: 11px;
  word-break: break-all;
}

.print-options {
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.print-options :deep(.el-form-item) {
  margin-bottom: 12px;
}

@media (max-width: 560px) {
  .print-body {
    flex-direction: column;
    align-items: center;
  }

  .label-paper {
    width: 120px;
  }

  .print-form {
    width: 100%;
  }
}
</style>
