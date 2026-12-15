import type { NativeBridge, NativeProbeResult } from './types'

function readLocal(key: string): string | null {
  try {
    return localStorage.getItem(key)
  } catch {
    return null
  }
}

function writeLocal(key: string, value: string) {
  try {
    localStorage.setItem(key, value)
  } catch {
    /* ignore */
  }
}

function removeLocal(key: string) {
  try {
    localStorage.removeItem(key)
  } catch {
    /* ignore */
  }
}

export const native: NativeBridge = {
  isApp: false,

  async getPreference(key) {
    return readLocal(key)
  },
  async setPreference(key, value) {
    writeLocal(key, value)
  },
  async removePreference(key) {
    removeLocal(key)
  },

  async secureGet(key) {
    return readLocal(key)
  },
  async secureSet(key, value) {
    writeLocal(key, value)
  },
  async secureRemove(key) {
    removeLocal(key)
  },

  async openFnOSBrowser({ url }) {
    window.open(url, '_blank', 'noopener,noreferrer')
  },
  async closeFnOSBrowser() {},
  async fnosGoBack() {
    return false
  },
  async onFnOSPageLoaded() {
    return () => {}
  },
  async onFnOSClosed() {
    return () => {}
  },
  async clearCookies() {},
  async setTrustedHosts() {},

  async onBackButton() {
    return () => {}
  },
  async onResume() {
    return () => {}
  },
  async setStatusBar() {},
  async exitApp() {},

  async appVersion() {
    return { version: '0.0.0', build: '0' }
  },
  async canInstallPackages() {
    return false
  },
  async openInstallSettings() {},
  async downloadAndInstallApk({ url }) {
    window.open(url, '_blank', 'noopener,noreferrer')
    return { path: '', size: 0 }
  },
  async onApkDownloadProgress() {
    return () => {}
  },

  async probe(url, timeoutMs): Promise<NativeProbeResult> {
    const controller = new AbortController()
    const timer = window.setTimeout(() => controller.abort(), timeoutMs)
    try {
      const response = await fetch(url, {
        method: 'GET',
        redirect: 'manual',
        signal: controller.signal,
        credentials: 'include',
      })
      const body = await response.text()
      const headers: Record<string, string> = {}
      response.headers.forEach((value, key) => {
        headers[key] = value
      })
      return { status: response.status, url: response.url, body, headers }
    } finally {
      window.clearTimeout(timer)
    }
  },

  async scanQr() {
    throw new Error('UNSUPPORTED')
  },
  async printerAvailability() {
    return { supported: false, enabled: false, permissionGranted: false }
  },
  async printerRequestPermissions() {
    return { granted: false }
  },
  async printerStartScan() {
    throw new Error('蓝牙标签打印机仅在 Android APP 中可用')
  },
  async printerStopScan() {},
  async printerConnect() {
    throw new Error('蓝牙标签打印机仅在 Android APP 中可用')
  },
  async printerDisconnect() {},
  async printerStatus() {
    return { connected: false, connecting: false, printing: false, address: null, name: null }
  },
  async printerPrint() {
    throw new Error('蓝牙标签打印机仅在 Android APP 中可用')
  },
  async printerOnScanResult() {
    return () => {}
  },
  async printerOnScanFinished() {
    return () => {}
  },
  async printerOnConnectionState() {
    return () => {}
  },
  async printerOnPrinterStatus() {
    return () => {}
  },
  async printerOnPrintProgress() {
    return () => {}
  },
}

export default native
