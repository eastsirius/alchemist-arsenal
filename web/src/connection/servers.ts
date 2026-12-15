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
  fnId?: string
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

export function httpsHost(rawUrl?: string): string {
  if (!rawUrl || !rawUrl.trim()) return ''
  try {
    const parsed = new URL(rawUrl.trim())
    return parsed.protocol === 'https:' ? parsed.hostname : ''
  } catch {
    return ''
  }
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
  const remote = profileRemoteBase(profile)
  const base = preferRemote && remote ? remote : profile.baseUrl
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

export const STANDARD_PROBE_TIMEOUT_MS = 15000
export const FNOS_DIRECT_PROBE_TIMEOUT_MS = 5000
export const FNOS_REMOTE_PROBE_TIMEOUT_MS = 15000

const FNOS_HOST_SUFFIX = '.fnos.net'
const FN_ID_PATTERN = /^[a-z0-9][a-z0-9-]{0,62}$/
const ENDPOINT_CACHE_TTL_MS = 5 * 60 * 1000

interface EndpointCacheEntry {
  endpoint: FnOSEndpoint
  at: number
}

const endpointCache = new Map<string, EndpointCacheEntry>()

export function normalizeFnId(input: string): string {
  let raw = input.trim().toLowerCase()
  if (!raw) return ''
  if (/^[a-z][a-z0-9+.-]*:\/\//i.test(raw)) {
    try {
      raw = new URL(raw).hostname.toLowerCase()
    } catch {
      throw new Error('请输入正确的 FN ID')
    }
  } else {
    raw = raw.replace(/\/+$/, '')
  }
  if (raw.endsWith(FNOS_HOST_SUFFIX)) {
    raw = raw.slice(0, -FNOS_HOST_SUFFIX.length)
  }
  if (!FN_ID_PATTERN.test(raw)) {
    throw new Error('请输入正确的 FN ID')
  }
  return raw
}

export function fnIdToRemoteUrl(fnId?: string): string {
  const normalized = fnId ? fnId.trim().toLowerCase() : ''
  return normalized ? `https://${normalized}${FNOS_HOST_SUFFIX}` : ''
}

export function extractFnId(raw?: string): string {
  if (!raw) return ''
  let host = raw.trim().toLowerCase()
  if (/^[a-z][a-z0-9+.-]*:\/\//i.test(host)) {
    try {
      host = new URL(host).hostname.toLowerCase()
    } catch {
      return ''
    }
  } else {
    host = host.replace(/\/+$/, '')
  }
  if (!host.endsWith(FNOS_HOST_SUFFIX)) return ''
  const id = host.slice(0, -FNOS_HOST_SUFFIX.length)
  return FN_ID_PATTERN.test(id) ? id : ''
}

export function profileRemoteBase(
  profile: Pick<ServerProfile, 'remoteUrl' | 'fnId'>,
): string | undefined {
  if (profile.remoteUrl) return profile.remoteUrl
  return fnIdToRemoteUrl(profile.fnId) || undefined
}

function endpointCacheKey(profile: ServerProfile): string {
  return [
    profile.id,
    profile.baseUrl,
    profileRemoteBase(profile) ?? '',
    profile.allowSelfSigned ? '1' : '0',
  ].join('|')
}

export function clearFnOSEndpointCache(profileId?: string) {
  if (!profileId) {
    endpointCache.clear()
    return
  }
  const prefix = `${profileId}|`
  for (const key of endpointCache.keys()) {
    if (key.startsWith(prefix)) endpointCache.delete(key)
  }
}

async function canReachFnOS(
  baseUrl: string,
  allowSelfSigned: boolean,
  timeoutMs: number,
): Promise<boolean> {
  try {
    const result = await native.probe(appLaunchUrl(baseUrl), timeoutMs)
    return (
      (result.status >= 200 && result.status < 400) ||
      result.status === 401 ||
      result.status === 403
    )
  } catch (error) {
    return allowSelfSigned && /certificate|ssl/i.test(String(error))
  }
}

export async function resolveFnOSEndpoint(profile: ServerProfile): Promise<FnOSEndpoint> {
  // 飞牛网关要求先建立 NAS 登录会话；直接打开应用路径会返回 invalid token。
  const build = (rawBase: string, lan: boolean): FnOSEndpoint => ({
    originBase: normalizeBaseUrl(rawBase),
    gatewayBase: gatewayBaseUrl(rawBase),
    loginUrl: fnosLoginUrl(rawBase),
    lan,
  })
  const remoteBase = profileRemoteBase(profile)
  if (!remoteBase) return build(profile.baseUrl, true)

  const key = endpointCacheKey(profile)
  const cached = endpointCache.get(key)
  if (cached && Date.now() - cached.at < ENDPOINT_CACHE_TTL_MS) {
    return cached.endpoint
  }

  const lanEndpoint = build(profile.baseUrl, true)
  const remoteEndpoint = build(remoteBase, false)
  const directPromise = canReachFnOS(
    profile.baseUrl,
    Boolean(profile.allowSelfSigned),
    FNOS_DIRECT_PROBE_TIMEOUT_MS,
  )
  const remotePromise = canReachFnOS(remoteBase, false, FNOS_REMOTE_PROBE_TIMEOUT_MS)
  const directOk = await directPromise
  if (directOk) {
    endpointCache.set(key, { endpoint: lanEndpoint, at: Date.now() })
    return lanEndpoint
  }
  const remoteOk = await remotePromise
  if (remoteOk) {
    endpointCache.set(key, { endpoint: remoteEndpoint, at: Date.now() })
  }
  return remoteEndpoint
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
  addBase(fnIdToRemoteUrl(profile.fnId) || undefined)
  for (const url of urls) {
    try {
      await native.clearCookies(url)
    } catch {
      /* ignore */
    }
  }
}

export async function probeStandard(
  baseUrl: string,
  timeoutMs = STANDARD_PROBE_TIMEOUT_MS,
): Promise<ProbeResult> {
  const url = `${normalizeBaseUrl(baseUrl)}/api/v1/system/public-info`
  try {
    const result = await native.probe(url, timeoutMs)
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

export async function probeFnOS(
  baseUrl: string,
  allowSelfSigned = false,
  timeoutMs = FNOS_REMOTE_PROBE_TIMEOUT_MS,
): Promise<ProbeResult> {
  const url = appLaunchUrl(baseUrl)
  try {
    const result = await native.probe(url, timeoutMs)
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

export interface FnOSTestResult {
  ok: boolean
  directOk: boolean
  remoteOk: boolean
  directMessage?: string
  remoteMessage?: string
}

export async function testFnOSConnection(input: {
  baseUrl: string
  remoteUrl?: string
  allowSelfSigned?: boolean
}): Promise<FnOSTestResult> {
  const remoteBase = input.remoteUrl?.trim() || undefined
  const directPromise = probeFnOS(
    input.baseUrl,
    Boolean(input.allowSelfSigned),
    FNOS_DIRECT_PROBE_TIMEOUT_MS,
  )
  const remotePromise = remoteBase
    ? probeFnOS(remoteBase, false, FNOS_REMOTE_PROBE_TIMEOUT_MS)
    : Promise.resolve(null)

  const direct = await directPromise
  if (direct.ok) {
    return { ok: true, directOk: true, remoteOk: false, directMessage: direct.message }
  }
  const remote = await remotePromise
  const remoteOk = Boolean(remote?.ok)
  return {
    ok: remoteOk,
    directOk: false,
    remoteOk,
    directMessage: direct.message,
    remoteMessage: remote?.message,
  }
}

export function newServerId(): string {
  if (typeof crypto !== 'undefined' && 'randomUUID' in crypto) {
    return crypto.randomUUID()
  }
  return `${Date.now()}-${Math.random().toString(36).slice(2, 10)}`
}
