export interface NativeProbeResult {
  status: number
  url: string
  body: string
  headers: Record<string, string>
}

export interface FnOSBrowserOptions {
  url: string
  title?: string
  allowSelfSigned?: boolean
  dark?: boolean
}

export interface AppVersionInfo {
  version: string
  build: string
}

export interface ApkInstallOptions {
  url: string
  fileName?: string
}

export interface ApkInstallResult {
  path: string
  size: number
}

export interface QrScanResult {
  text: string
}

export interface PrinterAvailability {
  supported: boolean
  enabled: boolean
  permissionGranted: boolean
}

export interface PrinterScanResult {
  name: string
  address: string
  rssi: number
}

export interface PrinterConnectionState {
  state: 'disconnected' | 'connecting' | 'connected' | 'error'
  address: string | null
  name: string | null
  message?: string
}

export interface PrinterStatusInfo {
  source: 'status' | 'event'
  hex: string
}

export interface PrinterStatusResponse {
  connected: boolean
  connecting: boolean
  printing: boolean
  address: string | null
  name: string | null
}

export interface PrinterPrintOptions {
  bitmapBase64: string
  density: number
  copies: number
}

export interface PrinterPrintResult {
  copies: number
}

export interface PrinterPrintProgress {
  copy: number
  copies: number
  state: 'printing' | 'done'
}

export interface PrinterScanFinished {
  reason: string
  errorCode?: number
}

export interface NativeBridge {
  readonly isApp: boolean

  getPreference(key: string): Promise<string | null>
  setPreference(key: string, value: string): Promise<void>
  removePreference(key: string): Promise<void>

  secureGet(key: string): Promise<string | null>
  secureSet(key: string, value: string): Promise<void>
  secureRemove(key: string): Promise<void>

  openFnOSBrowser(options: FnOSBrowserOptions): Promise<void>
  closeFnOSBrowser(): Promise<void>
  fnosGoBack(): Promise<boolean>
  onFnOSPageLoaded(callback: (url: string) => void): Promise<() => void>
  onFnOSClosed(callback: () => void): Promise<() => void>
  clearCookies(url: string): Promise<void>
  setTrustedHosts(hosts: string[]): Promise<void>

  onBackButton(callback: () => void): Promise<() => void>
  onResume(callback: () => void): Promise<() => void>
  setStatusBar(dark: boolean): Promise<void>
  exitApp(): Promise<void>

  appVersion(): Promise<AppVersionInfo>
  canInstallPackages(): Promise<boolean>
  openInstallSettings(): Promise<void>
  downloadAndInstallApk(options: ApkInstallOptions): Promise<ApkInstallResult>
  onApkDownloadProgress(callback: (percent: number) => void): Promise<() => void>

  probe(url: string, timeoutMs: number): Promise<NativeProbeResult>
  scanQr(): Promise<QrScanResult>

  printerAvailability(): Promise<PrinterAvailability>
  printerRequestPermissions(): Promise<{ granted: boolean }>
  printerStartScan(options?: { timeoutMs?: number }): Promise<void>
  printerStopScan(): Promise<void>
  printerConnect(address: string): Promise<{ address: string; name: string }>
  printerDisconnect(): Promise<void>
  printerStatus(): Promise<PrinterStatusResponse>
  printerPrint(options: PrinterPrintOptions): Promise<PrinterPrintResult>
  printerOnScanResult(callback: (device: PrinterScanResult) => void): Promise<() => void>
  printerOnScanFinished(callback: (data: PrinterScanFinished) => void): Promise<() => void>
  printerOnConnectionState(callback: (state: PrinterConnectionState) => void): Promise<() => void>
  printerOnPrinterStatus(callback: (status: PrinterStatusInfo) => void): Promise<() => void>
  printerOnPrintProgress(callback: (progress: PrinterPrintProgress) => void): Promise<() => void>
}
