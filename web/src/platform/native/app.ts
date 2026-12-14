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
}

export default native
