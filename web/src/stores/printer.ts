import { defineStore } from 'pinia'
import native from '@native'
import type { Item } from '@/api/types'
import type { PrinterConnectionState, PrinterScanResult } from '@/platform/native/types'
import { renderItemLabel } from '@/platform/printer/label'

const PRINTER_KEY = 'arsenal.printer.deli'

interface SavedPrinter {
  address: string
  name: string
}

function parseSavedPrinter(raw: string | null): SavedPrinter | null {
  if (!raw) return null
  try {
    const parsed = JSON.parse(raw) as Partial<SavedPrinter>
    if (typeof parsed.address === 'string' && parsed.address) {
      return { address: parsed.address, name: typeof parsed.name === 'string' && parsed.name ? parsed.name : '得力 Q1A' }
    }
  } catch {
    /* ignore malformed value */
  }
  return null
}

export function printerErrorCode(error: unknown, fallback = 'PRINTER_ERROR'): string {
  if (error && typeof error === 'object') {
    const code = (error as { code?: unknown }).code
    if (typeof code === 'string' && code) return code
    const message = (error as { message?: unknown }).message
    if (typeof message === 'string' && message) return message
  }
  if (typeof error === 'string' && error) return error
  return fallback
}

let listenersBound = false
const unsubscribers: Array<() => void> = []

export const usePrinterStore = defineStore('printer', {
  state: () => ({
    initialized: false,
    loading: false,
    supported: false,
    enabled: false,
    permissionGranted: false,
    scanning: false,
    devices: [] as PrinterScanResult[],
    connected: false,
    connecting: false,
    connectedDevice: null as SavedPrinter | null,
    savedPrinter: null as SavedPrinter | null,
    printing: false,
    printCopy: 0,
    printCopies: 0,
    lastStatusHex: '',
    lastError: '',
  }),
  getters: {
    displayDevice(state): SavedPrinter | null {
      return state.connectedDevice ?? state.savedPrinter
    },
  },
  actions: {
    async ensureReady(force = false) {
      await this.bindListeners()
      if (this.initialized && !force) {
        await this.refreshAvailability()
        return
      }
      if (this.initialized && force) {
        await this.refreshAvailability()
        return
      }
      this.loading = true
      try {
        const raw = await native.getPreference(PRINTER_KEY)
        this.savedPrinter = parseSavedPrinter(raw)
        await this.refreshAvailability()
        await this.syncStatus()
        this.initialized = true
      } finally {
        this.loading = false
      }
    },

    async bindListeners() {
      if (listenersBound) return
      listenersBound = true
      try {
        unsubscribers.push(await native.printerOnScanResult((device) => this.upsertDevice(device)))
        unsubscribers.push(
          await native.printerOnScanFinished((data) => {
            this.scanning = false
            if (data.reason === 'error') {
              this.lastError = data.errorCode != null ? `SCAN_FAILED:${data.errorCode}` : 'SCAN_FAILED'
            }
          }),
        )
        unsubscribers.push(
          await native.printerOnConnectionState((state) => this.applyConnectionState(state)),
        )
        unsubscribers.push(
          await native.printerOnPrintProgress((progress) => {
            this.printing = progress.state === 'printing'
            this.printCopy = progress.copy
            this.printCopies = progress.copies
          }),
        )
        unsubscribers.push(
          await native.printerOnPrinterStatus((status) => {
            this.lastStatusHex = status.hex
          }),
        )
      } catch {
        listenersBound = false
      }
    },

    async refreshAvailability() {
      try {
        const availability = await native.printerAvailability()
        this.supported = availability.supported
        this.permissionGranted = availability.permissionGranted
        this.enabled = availability.enabled
        if (!availability.supported) {
          this.scanning = false
          this.connected = false
          this.connecting = false
        }
      } catch {
        this.supported = false
        this.permissionGranted = false
        this.enabled = false
      }
    },

    async syncStatus() {
      try {
        const status = await native.printerStatus()
        this.connected = status.connected
        this.connecting = status.connecting
        this.printing = status.printing
        if (status.connected && status.address) {
          const device: SavedPrinter = {
            address: status.address,
            name: status.name || this.savedPrinter?.name || '得力 Q1A',
          }
          this.connectedDevice = device
          this.savedPrinter = device
          await this.persistSaved(device)
        } else if (!status.connecting) {
          this.connectedDevice = null
        }
      } catch {
        /* ignore status errors */
      }
    },

    async persistSaved(device: SavedPrinter) {
      try {
        await native.setPreference(PRINTER_KEY, JSON.stringify(device))
      } catch {
        /* ignore */
      }
    },

    upsertDevice(device: PrinterScanResult) {
      const index = this.devices.findIndex(
        (existing) => existing.address.toUpperCase() === device.address.toUpperCase(),
      )
      if (index >= 0) {
        const next = [...this.devices]
        next[index] = device
        next.sort((a, b) => b.rssi - a.rssi)
        this.devices = next
      } else {
        this.devices = [...this.devices, device].sort((a, b) => b.rssi - a.rssi)
      }
    },

    applyConnectionState(state: PrinterConnectionState) {
      if (state.state === 'connecting') {
        this.connecting = true
        this.connected = false
        return
      }
      if (state.state === 'connected') {
        this.connecting = false
        this.connected = true
        if (state.address) {
          const device: SavedPrinter = {
            address: state.address,
            name: state.name || '得力 Q1A',
          }
          this.connectedDevice = device
          this.savedPrinter = device
          void this.persistSaved(device)
        }
        return
      }
      if (state.state === 'error') {
        this.connecting = false
        this.connected = false
        this.connectedDevice = null
        if (state.message) this.lastError = state.message
        return
      }
      this.connecting = false
      this.connected = false
      this.connectedDevice = null
    },

    async grantPermission(): Promise<boolean> {
      try {
        const result = await native.printerRequestPermissions()
        this.permissionGranted = result.granted
        await this.refreshAvailability()
        return result.granted
      } catch {
        return false
      }
    },

    async startScan(timeoutMs = 10000): Promise<boolean> {
      this.lastError = ''
      await this.refreshAvailability()
      if (!this.supported) {
        this.lastError = 'UNSUPPORTED'
        return false
      }
      if (!this.permissionGranted) {
        this.lastError = 'PERMISSION_REQUIRED'
        return false
      }
      if (!this.enabled) {
        this.lastError = 'BLUETOOTH_DISABLED'
        return false
      }
      try {
        this.devices = []
        this.scanning = true
        await native.printerStartScan({ timeoutMs })
        return true
      } catch (error) {
        this.scanning = false
        this.lastError = printerErrorCode(error, 'SCAN_FAILED')
        return false
      }
    },

    async stopScan() {
      try {
        await native.printerStopScan()
      } catch {
        /* ignore */
      } finally {
        this.scanning = false
      }
    },

    async connect(address: string, name?: string): Promise<SavedPrinter> {
      this.lastError = ''
      await this.refreshAvailability()
      if (!this.permissionGranted) {
        const granted = await this.grantPermission()
        if (!granted) {
          this.lastError = 'PERMISSION_REQUIRED'
          throw new Error('PERMISSION_REQUIRED')
        }
      }
      this.connecting = true
      try {
        const result = await native.printerConnect(address)
        const device: SavedPrinter = {
          address: result.address,
          name: result.name || name || '得力 Q1A',
        }
        this.connecting = false
        this.connected = true
        this.connectedDevice = device
        this.savedPrinter = device
        await this.persistSaved(device)
        return device
      } catch (error) {
        this.connecting = false
        this.connected = false
        this.connectedDevice = null
        const code = printerErrorCode(error, 'CONNECT_FAILED')
        this.lastError = code
        throw error instanceof Error ? error : new Error(code)
      }
    },

    async disconnect() {
      try {
        await native.printerDisconnect()
      } catch {
        /* ignore */
      } finally {
        this.connected = false
        this.connecting = false
        this.connectedDevice = null
      }
    },

    async forgetPrinter() {
      await this.disconnect()
      this.savedPrinter = null
      try {
        await native.removePreference(PRINTER_KEY)
      } catch {
        /* ignore */
      }
    },

    async printItemLabel(
      item: Item,
      options: { density: number; copies: number },
    ): Promise<void> {
      if (this.printing) {
        this.lastError = 'PRINT_BUSY'
        throw new Error('PRINT_BUSY')
      }
      this.lastError = ''
      this.printing = true
      this.printCopy = 0
      this.printCopies = options.copies
      try {
        await this.ensureReady()
        if (!this.supported) {
          this.lastError = 'UNSUPPORTED'
          throw new Error('UNSUPPORTED')
        }
        if (!this.connected) {
          if (!this.savedPrinter) {
            this.lastError = 'NO_PRINTER'
            throw new Error('NO_PRINTER')
          }
          await this.connect(this.savedPrinter.address, this.savedPrinter.name)
        }
        const label = renderItemLabel(item)
        await native.printerPrint({
          bitmapBase64: label.bitmapBase64,
          density: options.density,
          copies: options.copies,
        })
      } catch (error) {
        const code = printerErrorCode(error, 'PRINT_FAILED')
        this.lastError = code
        throw error instanceof Error ? error : new Error(code)
      } finally {
        this.printing = false
      }
    },
  },
})
