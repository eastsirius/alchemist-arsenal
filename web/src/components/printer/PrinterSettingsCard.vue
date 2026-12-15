<template>
  <div class="section-card">
    <div class="toolbar printer-head">
      <div>
        <h3 class="section-title" style="margin: 0">{{ t('printer.title') }}</h3>
        <p class="section-hint">{{ t('printer.settingsHint') }}</p>
      </div>
      <div class="toolbar-spacer" />
      <el-button size="small" :loading="printer.loading" @click="refresh">
        {{ t('printer.refresh') }}
      </el-button>
    </div>

    <el-alert
      v-if="!printer.supported"
      :title="t('printer.unsupported')"
      type="info"
      :closable="false"
      show-icon
      class="printer-alert"
    />

    <template v-else>
      <div class="printer-status">
        <el-tag :type="printer.permissionGranted ? 'success' : 'warning'" effect="light">
          {{ printer.permissionGranted ? t('printer.permissionGranted') : t('printer.permissionRequired') }}
        </el-tag>
        <el-tag
          v-if="printer.permissionGranted"
          :type="printer.enabled ? 'success' : 'warning'"
          effect="light"
        >
          {{ printer.enabled ? t('printer.bluetoothEnabled') : t('printer.bluetoothDisabled') }}
        </el-tag>
        <el-button
          v-if="!printer.permissionGranted"
          size="small"
          type="primary"
          plain
          @click="grantPermission"
        >
          {{ t('printer.grantPermission') }}
        </el-button>
      </div>

      <div class="printer-device">
        <template v-if="printer.connected && printer.connectedDevice">
          <div class="printer-device-info">
            <span class="printer-device-name">{{ printer.connectedDevice.name }}</span>
            <span class="printer-device-meta">{{ printer.connectedDevice.address }}</span>
          </div>
          <el-tag type="success" effect="light">{{ t('printer.statusConnected') }}</el-tag>
        </template>
        <template v-else-if="printer.savedPrinter">
          <div class="printer-device-info">
            <span class="printer-device-name">{{ printer.savedPrinter.name }}</span>
            <span class="printer-device-meta">{{ printer.savedPrinter.address }}</span>
          </div>
          <el-tag type="info" effect="light">{{ t('printer.statusDisconnected') }}</el-tag>
        </template>
        <span v-else class="printer-device-meta">{{ t('printer.noSavedPrinter') }}</span>
      </div>

      <div class="printer-actions">
        <el-button type="primary" @click="scanVisible = true">
          {{ printer.savedPrinter ? t('printer.changePrinter') : t('printer.addPrinter') }}
        </el-button>
        <el-button
          v-if="printer.savedPrinter && !printer.connected"
          :loading="printer.connecting"
          @click="reconnect"
        >
          {{ t('printer.connectSaved') }}
        </el-button>
        <el-button v-if="printer.connected" @click="disconnect">
          {{ t('printer.disconnect') }}
        </el-button>
        <el-button v-if="printer.savedPrinter" type="danger" plain @click="forget">
          {{ t('printer.forget') }}
        </el-button>
      </div>

      <el-alert
        v-if="actionError"
        :title="actionError"
        type="error"
        :closable="false"
        show-icon
        class="printer-alert"
      />

      <p class="printer-footnote">{{ t('printer.compatHint') }}</p>
    </template>

    <PrinterScanDialog v-model="scanVisible" @connected="onConnected" />
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { useI18n } from 'vue-i18n'
import { printerErrorCode, usePrinterStore } from '@/stores/printer'
import PrinterScanDialog from './PrinterScanDialog.vue'

const { t } = useI18n()
const printer = usePrinterStore()
const scanVisible = ref(false)
const actionErrorCode = ref('')

const actionError = computed(() => {
  if (!actionErrorCode.value) return ''
  const key = `printer.errors.${actionErrorCode.value}`
  const text = t(key)
  if (text !== key) return text
  const base = actionErrorCode.value.split(':')[0]
  const baseKey = `printer.errors.${base}`
  const baseText = t(baseKey)
  return baseText !== baseKey ? baseText : actionErrorCode.value
})

onMounted(() => {
  void printer.ensureReady()
})

async function refresh() {
  actionErrorCode.value = ''
  await printer.ensureReady(true)
  await printer.syncStatus()
}

async function grantPermission() {
  actionErrorCode.value = ''
  const granted = await printer.grantPermission()
  if (!granted) actionErrorCode.value = 'PERMISSION_REQUIRED'
}

async function reconnect() {
  if (!printer.savedPrinter) return
  actionErrorCode.value = ''
  try {
    await printer.connect(printer.savedPrinter.address, printer.savedPrinter.name)
    ElMessage.success(t('printer.connectedTo', { name: printer.savedPrinter.name }))
  } catch (error) {
    actionErrorCode.value = printerErrorCode(error, 'CONNECT_FAILED')
  }
}

function onConnected() {
  actionErrorCode.value = ''
}

async function disconnect() {
  actionErrorCode.value = ''
  await printer.disconnect()
  ElMessage.success(t('printer.disconnected'))
}

async function forget() {
  try {
    await ElMessageBox.confirm(t('printer.forgetConfirm'), t('printer.forget'), {
      type: 'warning',
      confirmButtonText: t('common.confirm'),
      cancelButtonText: t('common.cancel'),
    })
  } catch {
    return
  }
  await printer.forgetPrinter()
  ElMessage.success(t('printer.forgotten'))
}
</script>

<style scoped>
.printer-head {
  align-items: flex-start;
  gap: 12px;
  margin-bottom: 14px;
}

.printer-head .section-hint {
  margin: 4px 0 0;
}

.printer-status {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
  margin-bottom: 12px;
}

.printer-device {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  padding: 12px 14px;
  border: 1px solid var(--border);
  border-radius: 12px;
  background: var(--surface);
}

.printer-device-info {
  display: flex;
  flex-direction: column;
  gap: 2px;
  min-width: 0;
}

.printer-device-name {
  font-size: 14px;
  font-weight: 600;
}

.printer-device-meta {
  color: var(--text-3);
  font-family: var(--font-mono);
  font-size: 12px;
  word-break: break-all;
}

.printer-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin-top: 12px;
}

.printer-actions .el-button + .el-button {
  margin-left: 0;
}

.printer-alert {
  margin-bottom: 12px;
}

.printer-footnote {
  margin: 12px 0 0;
  color: var(--text-3);
  font-size: 12px;
  line-height: 1.7;
}
</style>
