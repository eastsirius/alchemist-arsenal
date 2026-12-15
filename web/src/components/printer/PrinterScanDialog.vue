<template>
  <el-dialog
    :model-value="modelValue"
    :title="t('printer.scanDialogTitle')"
    width="min(520px, 94vw)"
    append-to-body
    @update:model-value="$emit('update:modelValue', $event)"
  >
    <div class="scan-head">
      <p class="scan-hint">{{ t('printer.scanHint') }}</p>
      <el-button :loading="printer.scanning" size="small" @click="rescan">
        {{ printer.scanning ? t('printer.scanning') : t('printer.rescan') }}
      </el-button>
    </div>

    <el-alert
      v-if="errorText"
      :title="errorText"
      :type="errorType"
      :closable="false"
      show-icon
      class="scan-alert"
    >
      <template v-if="permissionBlocked" #default>
        <el-button type="primary" size="small" @click="requestAndRescan">
          {{ t('printer.grantPermission') }}
        </el-button>
      </template>
    </el-alert>

    <div v-if="printer.supported" class="device-list">
      <div v-if="printer.devices.length === 0" class="scan-empty">
        <el-icon class="is-loading" v-if="printer.scanning"><Loading /></el-icon>
        <p>{{ printer.scanning ? t('printer.noDevicesScanning') : t('printer.noDevices') }}</p>
      </div>
      <div
        v-for="device in printer.devices"
        :key="device.address"
        class="device-row"
        :class="{ disabled: Boolean(connectingAddress) }"
        role="button"
        tabindex="0"
        @click="connectDevice(device)"
        @keydown.enter="connectDevice(device)"
      >
        <span class="device-badge" aria-hidden="true">Q1A</span>
        <span class="device-main">
          <span class="device-name">{{ device.name }}</span>
          <span class="device-meta">{{ device.address }} · {{ signalLabel(device.rssi) }}</span>
        </span>
        <el-button
          type="primary"
          size="small"
          :loading="connectingAddress === device.address"
          :disabled="Boolean(connectingAddress) && connectingAddress !== device.address"
          @click.stop="connectDevice(device)"
        >
          {{ t('printer.connect') }}
        </el-button>
      </div>
    </div>

    <template #footer>
      <el-button @click="close">{{ t('common.close') }}</el-button>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { ElMessage } from 'element-plus'
import { Loading } from '@element-plus/icons-vue'
import { useI18n } from 'vue-i18n'
import type { PrinterScanResult } from '@/platform/native/types'
import { usePrinterStore, printerErrorCode } from '@/stores/printer'

const props = defineProps<{
  modelValue: boolean
}>()

const emit = defineEmits<{
  (e: 'update:modelValue', value: boolean): void
  (e: 'connected', device: { address: string; name: string }): void
}>()

const { t } = useI18n()
const printer = usePrinterStore()
const connectingAddress = ref('')
const localError = ref('')

const errorText = computed(() => {
  const code = localError.value || printer.lastError
  if (!code) return ''
  const key = `printer.errors.${code}`
  const text = t(key)
  if (text !== key) return text
  const base = code.split(':')[0]
  const baseKey = `printer.errors.${base}`
  const baseText = t(baseKey)
  return baseText !== baseKey ? baseText : code
})

const permissionBlocked = computed(() => {
  const code = localError.value || printer.lastError
  return code.startsWith('PERMISSION_REQUIRED') || !printer.permissionGranted
})

const errorType = computed<'error' | 'warning' | 'info'>(() => {
  const code = localError.value || printer.lastError
  if (code === 'BLUETOOTH_DISABLED') return 'warning'
  if (code === 'UNSUPPORTED') return 'info'
  return 'error'
})

watch(
  () => props.modelValue,
  async (visible) => {
    if (visible) {
      localError.value = ''
      await printer.ensureReady()
      await startScan()
    } else {
      await printer.stopScan()
      connectingAddress.value = ''
    }
  },
)

async function startScan() {
  localError.value = ''
  const ok = await printer.startScan()
  if (!ok) localError.value = printer.lastError || 'SCAN_FAILED'
}

async function rescan() {
  await startScan()
}

async function requestAndRescan() {
  localError.value = ''
  const granted = await printer.grantPermission()
  if (!granted) {
    localError.value = 'PERMISSION_REQUIRED'
    return
  }
  await startScan()
}

async function connectDevice(device: PrinterScanResult) {
  localError.value = ''
  connectingAddress.value = device.address
  try {
    await printer.stopScan()
    const connected = await printer.connect(device.address, device.name)
    ElMessage.success(t('printer.connectedTo', { name: connected.name }))
    emit('connected', connected)
    emit('update:modelValue', false)
  } catch (error) {
    localError.value = printerErrorCode(error, 'CONNECT_FAILED')
  } finally {
    connectingAddress.value = ''
  }
}

function signalLabel(rssi: number): string {
  if (rssi >= -60) return t('printer.signalStrong')
  if (rssi >= -80) return t('printer.signalMedium')
  return t('printer.signalWeak')
}

function close() {
  emit('update:modelValue', false)
}
</script>

<style scoped>
.scan-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 12px;
}

.scan-hint {
  margin: 0;
  color: var(--text-2);
  font-size: 12px;
  line-height: 1.6;
}

.scan-alert {
  margin-bottom: 12px;
}

.device-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
  max-height: 52vh;
  overflow-y: auto;
}

.scan-empty {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 8px;
  padding: 28px 12px;
  color: var(--text-3);
  font-size: 12px;
}

.scan-empty p {
  margin: 0;
}

.device-row {
  display: flex;
  align-items: center;
  gap: 12px;
  width: 100%;
  padding: 10px 12px;
  border: 1px solid var(--border);
  border-radius: 12px;
  background: var(--surface);
  color: var(--text);
  text-align: left;
  cursor: pointer;
  transition: border-color 0.15s ease, background 0.15s ease;
}

.device-row:hover:not(.disabled) {
  border-color: var(--brass);
  background: var(--brass-tint);
}

.device-row.disabled {
  cursor: default;
  opacity: 0.75;
}

.device-badge {
  display: grid;
  place-items: center;
  flex: none;
  width: 38px;
  height: 38px;
  border-radius: 10px;
  background: var(--brass-soft);
  color: var(--brass);
  font-family: var(--font-mono);
  font-size: 10px;
  font-weight: 700;
}

.device-main {
  display: flex;
  flex: 1;
  flex-direction: column;
  gap: 2px;
  min-width: 0;
}

.device-name {
  overflow: hidden;
  font-size: 13px;
  font-weight: 600;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.device-meta {
  color: var(--text-3);
  font-family: var(--font-mono);
  font-size: 11px;
}
</style>
