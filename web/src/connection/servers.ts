import native from '@native'

export type ServerKind = 'standalone' | 'fnos'

export const GATEWAY_PATH = '/app/alchemist-arsenal'

export const APP_MARKER = 'alchemist-arsenal'

export interface ServerProfile {
  id: string
  name: string
  kind: ServerKind
  baseUrl: string
  remoteUrl?: string
  allowSelfSigned?: boolean
  usernameHint?: string
  lastUsedAt?: number
}

export interface ProbeResult {
  ok: boolean
  kind?: ServerKind
  mode?: string
  version?: string
  serverName?: string
  status?: number
  message?: string
}

export function normalizeBaseUrl(input: string): string {
  const raw = input.trim()
  if (!raw) throw new Error('请输入服务器地址')
  let parsed: URL
  try {
    parsed = new URL(raw)
  } catch {
    throw new Error('服务器地址格式不正确')
  }
  if (parsed.protocol !== 'http:' && parsed.protocol !== 'https:') {
    throw new Error('仅支持 http 或 https 地址')
  }
  parsed.hash = ''
  parsed.search = ''
  const pathname = parsed.pathname.replace(/\/+$/, '')
  return `${parsed.origin}${pathname === '/' ? '' : pathname}`
}

export function appLaunchUrl(baseUrl: string): string {
  const normalized = normalizeBaseUrl(baseUrl)
  if (normalized.endsWith(GATEWAY_PATH)) {
    return `${normalized}/`
  }
  if (normalized.includes(`${GATEWAY_PATH}/`)) {
    return normalized.endsWith('/') ? normalized : `${normalized}/`
  }
  return `${normalized}${GATEWAY_PATH}/`
}

export function launchUrl(profile: ServerProfile, preferRemote = false): string {
  const base = preferRemote && profile.remoteUrl ? profile.remoteUrl : profile.baseUrl
  return appLaunchUrl(base)
}

// fnosLoginUrl 返回飞牛登录入口。登录成功后由 fnOS 跳转到应用。
export function fnosLoginUrl(baseUrl: string): string {
  const origin = new URL(normalizeBaseUrl(baseUrl)).origin
  const redirect = `${GATEWAY_PATH}/`
  return `${origin}/login?redirect_uri=${encodeURIComponent(redirect)}`
}

export interface FnOSEndpoint {
  originBase: string
  gatewayBase: string
  loginUrl: string
  lan: boolean
}

export function gatewayBaseUrl(rawBase: string): string {
  const url = appLaunchUrl(rawBase)
  return url.endsWith('/') ? url : `${url}/`
}

export async function resolveFnOSEndpoint(profile: ServerProfile): Promise<FnOSEndpoint> {
  // 飞牛网关要求先建立 NAS 登录会话；直接打开应用路径会返回 invalid token。
  const build = (rawBase: string, lan: boolean): FnOSEndpoint => ({
    originBase: normalizeBaseUrl(rawBase),
    gatewayBase: gatewayBaseUrl(rawBase),
    loginUrl: fnosLoginUrl(rawBase),
    lan,
  })
  const lanEndpoint = build(profile.baseUrl, true)
  if (!profile.remoteUrl) return lanEndpoint
  try {
    const result = await native.probe(launchUrl(profile), 3000)
    if (
      (result.status >= 200 && result.status < 400) ||
      result.status === 401 ||
      result.status === 403
    ) {
      return lanEndpoint
    }
  } catch (error) {
    if (profile.allowSelfSigned && /certificate|ssl/i.test(String(error))) {
      return lanEndpoint
    }
    /* 局域网不可达，使用远程地址 */
  }
  return build(profile.remoteUrl, false)
}

// preferredFnOSLoginUrl 选择飞牛登录入口：局域网可达时优先局域网，否则回退远程地址。
export async function preferredFnOSLoginUrl(
  profile: ServerProfile,
): Promise<{ url: string; lan: boolean }> {
  const endpoint = await resolveFnOSEndpoint(profile)
  return { url: endpoint.loginUrl, lan: endpoint.lan }
}

export function isFnOSGatewayUrl(url: string): boolean {
  try {
    const pathname = new URL(url).pathname
    return pathname === GATEWAY_PATH || pathname.startsWith(`${GATEWAY_PATH}/`)
  } catch {
    return false
  }
}

export async function clearFnOSCookies(profile: ServerProfile): Promise<void> {
  const urls = new Set<string>()
  const addBase = (raw?: string) => {
    if (!raw) return
    try {
      const normalized = normalizeBaseUrl(raw)
      urls.add(`${normalized}/`)
      urls.add(appLaunchUrl(normalized))
    } catch {
      /* ignore invalid url */
    }
  }
  addBase(profile.baseUrl)
  addBase(profile.remoteUrl)
  for (const url of urls) {
    try {
      await native.clearCookies(url)
    } catch {
      /* ignore */
    }
  }
}

export function detectKindFromUrl(raw: string): ServerKind | undefined {
  try {
    const host = new URL(raw).hostname.toLowerCase()
    if (host === 'fnos.net' || host.endsWith('.fnos.net') || host.endsWith('.5ddd.com')) {
      return 'fnos'
    }
  } catch {
    /* ignore */
  }
  return undefined
}

export async function probeStandard(baseUrl: string): Promise<ProbeResult> {
  const url = `${normalizeBaseUrl(baseUrl)}/api/v1/system/public-info`
  try {
    const result = await native.probe(url, 8000)
    if (result.status < 200 || result.status >= 300) {
      return { ok: false, status: result.status, message: `服务器返回 ${result.status}` }
    }
    let data: {
      app?: string
      version?: string
      mode?: string
      server_name?: string
      app_auth?: boolean
    }
    try {
      data = JSON.parse(result.body)
    } catch {
      return { ok: false, status: result.status, message: '返回内容不是本应用的接口' }
    }
    if (data.app !== APP_MARKER) {
      return { ok: false, status: result.status, message: '该地址不是炼金术士的军火库服务' }
    }
    if (data.mode === 'fnos') {
      return {
        ok: true,
        kind: 'fnos',
        mode: data.mode,
        version: data.version,
        serverName: data.server_name,
        status: result.status,
      }
    }
    return {
      ok: true,
      kind: 'standalone',
      mode: data.mode,
      version: data.version,
      serverName: data.server_name,
      status: result.status,
    }
  } catch (error) {
    return { ok: false, message: error instanceof Error ? error.message : '无法连接服务器' }
  }
}

export async function probeFnOS(baseUrl: string, allowSelfSigned = false): Promise<ProbeResult> {
  const url = appLaunchUrl(baseUrl)
  try {
    const result = await native.probe(url, 15000)
    const status = result.status
    if (status >= 200 && status < 400) {
      return { ok: true, kind: 'fnos', mode: 'fnos', status }
    }
    if (status === 401 || status === 403) {
      return { ok: true, kind: 'fnos', mode: 'fnos', status }
    }
    if (status === 404 || status === 502) {
      return {
        ok: false,
        status,
        message: '未找到应用入口，请确认飞牛部署中的应用已启动',
      }
    }
    return { ok: false, status, message: `服务器返回 ${status}` }
  } catch (error) {
    const message = error instanceof Error ? error.message : '无法连接服务器'
    if (allowSelfSigned && /certificate|ssl/i.test(message)) {
      return { ok: true, kind: 'fnos', mode: 'fnos', message: '证书不受信任，请开启自签名证书选项' }
    }
    return { ok: false, message }
  }
}

export async function detectServer(
  rawUrl: string,
  remoteUrl?: string,
): Promise<ProbeResult> {
  const base = normalizeBaseUrl(rawUrl)
  const standard = await probeStandard(base)
  if (standard.ok) return standard

  const fnos = await probeFnOS(base)
  if (fnos.ok) return fnos

  if (remoteUrl) {
    try {
      const remote = normalizeBaseUrl(remoteUrl)
      const remoteStandard = await probeStandard(remote)
      if (remoteStandard.ok) return remoteStandard
      const remoteFnOS = await probeFnOS(remote)
      if (remoteFnOS.ok) return remoteFnOS
    } catch {
      /* ignore invalid remote */
    }
  }

  return {
    ok: false,
    status: standard.status,
    message: standard.message || fnos.message || '无法识别服务器类型',
  }
}

export function newServerId(): string {
  if (typeof crypto !== 'undefined' && 'randomUUID' in crypto) {
    return crypto.randomUUID()
  }
  return `${Date.now()}-${Math.random().toString(36).slice(2, 10)}`
}
