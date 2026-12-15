import { CapacitorHttp, registerPlugin } from '@capacitor/core'
import type { PluginListenerHandle } from '@capacitor/core'
import { App } from '@capacitor/app'
import { Preferences } from '@capacitor/preferences'
import { StatusBar, Style } from '@capacitor/status-bar'
import { SecureStoragePlugin } from 'capacitor-secure-storage-plugin'
import type {
  ApkInstallOptions,
  ApkInstallResult,
  AppVersionInfo,
  FnOSBrowserOptions,
  NativeBridge,
  NativeProbeResult,
  PrinterAvailability,
  PrinterConnectionState,
  PrinterPrintOptions,
  PrinterPrintProgress,
  PrinterPrintResult,
  PrinterScanFinished,
  PrinterScanResult,
  PrinterStatusInfo,
  PrinterStatusResponse,
  QrScanResult,
} from './types'

interface FnOSBrowserPlugin {
  open(options: FnOSBrowserOptions): Promise<void>
  close(): Promise<void>
  goBack(): Promise<{ canGoBack: boolean }>
  clearCookies(options: { url: string }): Promise<void>
  addListener(
    eventName: 'pageLoaded',
    listener: (data: { url: string }) => void,
  ): Promise<PluginListenerHandle>
  addListener(
    eventName: 'browserClosed',
    listener: () => void,
  ): Promise<PluginListenerHandle>
}

const FnOSBrowser = registerPlugin<FnOSBrowserPlugin>('FnOSBrowser')

interface FnOSSessionPlugin {
  setTrustedHosts(options: { hosts: string[] }): Promise<void>
  flushCookies(): Promise<void>
}

const FnOSSession = registerPlugin<FnOSSessionPlugin>('FnOSSession')

interface SystemBarsPlugin {
  setTheme(options: { dark: boolean }): Promise<void>
}

const SystemBars = registerPlugin<SystemBarsPlugin>('SystemBars')

interface AppUpdaterPlugin {
  canInstallPackages(): Promise<{ allowed: boolean }>
  openInstallSettings(): Promise<void>
  downloadAndInstall(options: { url: string; fileName?: string }): Promise<{ path: string; size: number }>
  addListener(
    eventName: 'downloadProgress',
    listener: (data: { percent: number }) => void,
  ): Promise<PluginListenerHandle>
}

const AppUpdater = registerPlugin<AppUpdaterPlugin>('AppUpdater')

interface DeliPrinterPlugin {
  availability(): Promise<PrinterAvailability>
  requestPermissions(): Promise<{ granted: boolean }>
  startScan(options: { timeoutMs?: number }): Promise<void>
  stopScan(): Promise<void>
  connect(options: { address: string }): Promise<{ address: string; name: string }>
  disconnect(): Promise<void>
  status(): Promise<PrinterStatusResponse>
  printLabel(options: PrinterPrintOptions): Promise<{ copies: number }>
  addListener(
    eventName: string,
    listener: (data: unknown) => void,
  ): Promise<PluginListenerHandle>
}

const DeliPrinter = registerPlugin<DeliPrinterPlugin>('DeliPrinter')

interface QrScannerPlugin {
  scan(): Promise<{ text?: string }>
}

const QrScanner = registerPlugin<QrScannerPlugin>('QrScanner')

async function subscribePrinter<T>(
  eventName: string,
  callback: (data: T) => void,
): Promise<() => void> {
  const handle = await DeliPrinter.addListener(eventName, (data) => callback(data as T))
  return () => {
    void handle.remove()
  }
}

function bodyText(data: unknown): string {
  if (typeof data === 'string') return data
  if (data == null) return ''
  try {
    return JSON.stringify(data)
  } catch {
    return String(data)
  }
}

export const native: NativeBridge = {
  isApp: true,

  async getPreference(key) {
    const { value } = await Preferences.get({ key })
    return value
  },
  async setPreference(key, value) {
    await Preferences.set({ key, value })
  },
  async removePreference(key) {
    await Preferences.remove({ key })
  },

  async secureGet(key) {
    try {
      const { value } = await SecureStoragePlugin.get({ key })
      return value
    } catch {
      return null
    }
  },
  async secureSet(key, value) {
    await SecureStoragePlugin.set({ key, value })
  },
  async secureRemove(key) {
    try {
      await SecureStoragePlugin.remove({ key })
    } catch {
      /* ignore missing key */
    }
  },

  async openFnOSBrowser(options) {
    await FnOSBrowser.open(options)
  },
  async closeFnOSBrowser() {
    await FnOSBrowser.close()
  },
  async fnosGoBack() {
    const result = await FnOSBrowser.goBack()
    return result.canGoBack
  },
  async onFnOSPageLoaded(callback) {
    const handle = await FnOSBrowser.addListener('pageLoaded', (data) => callback(data.url))
    return () => {
      void handle.remove()
    }
  },
  async onFnOSClosed(callback) {
    const handle = await FnOSBrowser.addListener('browserClosed', () => callback())
    return () => {
      void handle.remove()
    }
  },
  async clearCookies(url) {
    await FnOSBrowser.clearCookies({ url })
  },
  async setTrustedHosts(hosts) {
    await FnOSSession.setTrustedHosts({ hosts })
  },

  async onBackButton(callback) {
    const handle = await App.addListener('backButton', () => callback())
    return () => {
      void handle.remove()
    }
  },
  async onResume(callback) {
    const handle = await App.addListener('appStateChange', ({ isActive }) => {
      if (isActive) callback()
    })
    return () => {
      void handle.remove()
    }
  },
  async setStatusBar(dark) {
    try {
      await SystemBars.setTheme({ dark })
    } catch {
      /* system bars are optional */
    }
    try {
      await StatusBar.setStyle({ style: dark ? Style.Dark : Style.Light })
      await StatusBar.setBackgroundColor({ color: dark ? '#121009' : '#f6f1e7' })
    } catch {
      /* status bar is optional */
    }
  },
  async exitApp() {
    await App.exitApp()
  },

  async appVersion(): Promise<AppVersionInfo> {
    const info = await App.getInfo()
    return { version: info.version, build: info.build }
  },
  async canInstallPackages() {
    try {
      const result = await AppUpdater.canInstallPackages()
      return Boolean(result.allowed)
    } catch {
      return false
    }
  },
  async openInstallSettings() {
    await AppUpdater.openInstallSettings()
  },
  async downloadAndInstallApk(options: ApkInstallOptions): Promise<ApkInstallResult> {
    const result = await AppUpdater.downloadAndInstall({
      url: options.url,
      fileName: options.fileName,
    })
    return { path: result.path, size: result.size }
  },
  async onApkDownloadProgress(callback) {
    const handle = await AppUpdater.addListener('downloadProgress', (data) => callback(data.percent))
    return () => {
      void handle.remove()
    }
  },

  async probe(url, timeoutMs): Promise<NativeProbeResult> {
    const response = await CapacitorHttp.get({
      url,
      connectTimeout: timeoutMs,
      readTimeout: timeoutMs,
    })
    const headers: Record<string, string> = {}
    for (const [key, value] of Object.entries(response.headers || {})) {
      headers[key.toLowerCase()] = String(value)
    }
    return {
      status: response.status,
      url: response.url || url,
      body: bodyText(response.data),
      headers,
    }
  },

  async scanQr(): Promise<QrScanResult> {
    const result = await QrScanner.scan()
    return { text: typeof result?.text === 'string' ? result.text : '' }
  },

  async printerAvailability(): Promise<PrinterAvailability> {
    try {
      return await DeliPrinter.availability()
    } catch {
      return { supported: false, enabled: false, permissionGranted: false }
    }
  },
  async printerRequestPermissions() {
    try {
      return await DeliPrinter.requestPermissions()
    } catch {
      return { granted: false }
    }
  },
  async printerStartScan(options) {
    await DeliPrinter.startScan({ timeoutMs: options?.timeoutMs ?? 10000 })
  },
  async printerStopScan() {
    await DeliPrinter.stopScan()
  },
  async printerConnect(address) {
    return await DeliPrinter.connect({ address })
  },
  async printerDisconnect() {
    await DeliPrinter.disconnect()
  },
  async printerStatus(): Promise<PrinterStatusResponse> {
    try {
      return await DeliPrinter.status()
    } catch {
      return { connected: false, connecting: false, printing: false, address: null, name: null }
    }
  },
  async printerPrint(options): Promise<PrinterPrintResult> {
    return await DeliPrinter.printLabel({
      bitmapBase64: options.bitmapBase64,
      density: options.density,
      copies: options.copies,
    })
  },
  async printerOnScanResult(callback: (device: PrinterScanResult) => void) {
    return subscribePrinter('scanResult', callback)
  },
  async printerOnScanFinished(callback: (data: PrinterScanFinished) => void) {
    return subscribePrinter('scanFinished', callback)
  },
  async printerOnConnectionState(callback: (state: PrinterConnectionState) => void) {
    return subscribePrinter('connectionState', callback)
  },
  async printerOnPrinterStatus(callback: (status: PrinterStatusInfo) => void) {
    return subscribePrinter('printerStatus', callback)
  },
  async printerOnPrintProgress(callback: (progress: PrinterPrintProgress) => void) {
    return subscribePrinter('printProgress', callback)
  },
}

export default native
