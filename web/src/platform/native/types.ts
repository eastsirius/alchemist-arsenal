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

  onBackButton(callback: () => void): Promise<() => void>
  onResume(callback: () => void): Promise<() => void>
  setStatusBar(dark: boolean): Promise<void>
  exitApp(): Promise<void>

  probe(url: string, timeoutMs: number): Promise<NativeProbeResult>
}
