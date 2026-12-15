import { defineStore } from 'pinia'
import native from '@native'
import api, { configureApi, resetApi } from '@/api/client'
import { clearAssetCache } from '@/platform/asset-url'
import {
  clearFnOSCookies,
  clearFnOSEndpointCache,
  fnIdToRemoteUrl,
  httpsHost,
  normalizeBaseUrl,
  newServerId,
  resolveFnOSEndpoint,
  type FnOSEndpoint,
  type ServerProfile,
} from '@/connection/servers'
import { resetSessionStores } from './session'

const SERVERS_KEY = 'arsenal.servers.v1'
const ACTIVE_KEY = 'arsenal.activeServerId'
const REFRESH_WINDOW_MS = 72 * 60 * 60 * 1000

interface LoginResponse {
  token: string
  expires_at: string
  me: unknown
}

interface RefreshResponse {
  token: string
  expires_at: string
}

export const useServerStore = defineStore('server', {
  state: () => ({
    profiles: [] as ServerProfile[],
    activeId: null as string | null,
    token: null as string | null,
    tokenExpiresAt: 0,
    ready: false,
    busy: false,
    fnosEndpoint: null as FnOSEndpoint | null,
    trustedHosts: [] as string[],
    temporaryTrustedHosts: [] as string[],
    excludedTrustedHosts: [] as string[],
  }),
  getters: {
    activeServer(state): ServerProfile | null {
      return state.profiles.find((item) => item.id === state.activeId) ?? null
    },
    activeKind(): 'standalone' | 'fnos' | null {
      return this.activeServer?.kind ?? null
    },
    authenticated(state): boolean {
      return Boolean(state.token)
    },
    tokenNeedsRefresh(state): boolean {
      return state.tokenExpiresAt > 0 && state.tokenExpiresAt - Date.now() < REFRESH_WINDOW_MS
    },
  },
  actions: {
    async init() {
      if (this.ready) return
      this.profiles = await this.readProfiles()
      const active = await native.getPreference(ACTIVE_KEY)
      if (active && this.profiles.some((item) => item.id === active)) {
        this.activeId = active
      } else if (this.profiles.length > 0) {
        this.activeId = this.profiles[0].id
      }
      if (this.activeId) {
        await this.loadToken(this.activeId)
      }
      await this.configureActive()
      this.ready = true
    },

    async readProfiles(): Promise<ServerProfile[]> {
      const raw = await native.getPreference(SERVERS_KEY)
      if (!raw) return []
      try {
        const parsed = JSON.parse(raw) as ServerProfile[]
        return Array.isArray(parsed) ? parsed : []
      } catch {
        return []
      }
    },

    async persistProfiles() {
      await native.setPreference(SERVERS_KEY, JSON.stringify(this.profiles))
    },

    async persistActive() {
      if (this.activeId) {
        await native.setPreference(ACTIVE_KEY, this.activeId)
      } else {
        await native.removePreference(ACTIVE_KEY)
      }
    },

    tokenKey(id: string) {
      return `arsenal.token.${id}`
    },
    tokenExpKey(id: string) {
      return `arsenal.tokenExp.${id}`
    },

    async loadToken(id: string) {
      this.token = await native.secureGet(this.tokenKey(id))
      const raw = await native.getPreference(this.tokenExpKey(id))
      this.tokenExpiresAt = raw ? Number(raw) || 0 : 0
    },

    async saveToken(id: string, token: string, expiresAt: string | number) {
      this.token = token
      this.tokenExpiresAt =
        typeof expiresAt === 'number' ? expiresAt : Date.parse(expiresAt) || 0
      await native.secureSet(this.tokenKey(id), token)
      await native.setPreference(this.tokenExpKey(id), String(this.tokenExpiresAt))
    },

    async clearStoredToken(id: string) {
      this.token = null
      this.tokenExpiresAt = 0
      await native.secureRemove(this.tokenKey(id))
      await native.removePreference(this.tokenExpKey(id))
    },

    async addServer(input: Omit<ServerProfile, 'id'> & { id?: string }) {
      const fnId = input.fnId?.trim() || undefined
      const remoteUrl = input.remoteUrl
        ? normalizeBaseUrl(input.remoteUrl)
        : fnId
          ? fnIdToRemoteUrl(fnId)
          : undefined
      const profile: ServerProfile = {
        id: input.id || newServerId(),
        name: input.name.trim(),
        kind: input.kind,
        baseUrl: normalizeBaseUrl(input.baseUrl),
        remoteUrl,
        fnId,
        allowSelfSigned: input.allowSelfSigned ?? false,
        usernameHint: input.usernameHint,
        lastUsedAt: input.lastUsedAt,
      }
      this.profiles.push(profile)
      await this.persistProfiles()
      return profile
    },

    async updateServer(id: string, patch: Partial<ServerProfile>) {
      const index = this.profiles.findIndex((item) => item.id === id)
      if (index < 0) return
      const next: ServerProfile = {
        ...this.profiles[index],
        ...patch,
        id,
      }
      if (patch.baseUrl) next.baseUrl = normalizeBaseUrl(patch.baseUrl)
      if ('fnId' in patch) {
        next.fnId = patch.fnId?.trim() || undefined
      }
      if ('remoteUrl' in patch) {
        next.remoteUrl = patch.remoteUrl ? normalizeBaseUrl(patch.remoteUrl) : undefined
      } else if ('fnId' in patch) {
        next.remoteUrl = next.fnId ? fnIdToRemoteUrl(next.fnId) : undefined
      }
      this.profiles[index] = next
      clearFnOSEndpointCache(id)
      await this.persistProfiles()
      if (id === this.activeId) {
        await this.configureActive()
        resetSessionStores()
      }
    },

    async removeServer(id: string) {
      const wasActive = id === this.activeId
      clearFnOSEndpointCache(id)
      this.profiles = this.profiles.filter((item) => item.id !== id)
      await this.clearStoredToken(id)
      await this.persistProfiles()
      if (wasActive) {
        this.activeId = this.profiles[0]?.id ?? null
        await this.persistActive()
        if (this.activeId) {
          await this.loadToken(this.activeId)
        }
        await this.configureActive()
        resetSessionStores()
      }
    },

    async setActive(id: string) {
      const profile = this.profiles.find((item) => item.id === id)
      if (!profile) return
      this.activeId = id
      profile.lastUsedAt = Date.now()
      await this.persistProfiles()
      await this.persistActive()
      await this.loadToken(id)
      this.temporaryTrustedHosts = []
      this.excludedTrustedHosts = []
      await this.configureActive()
      resetSessionStores()
    },

    async configureActive() {
      const profile = this.activeServer
      if (!profile) {
        this.fnosEndpoint = null
        await this.applyTrustedHosts([])
        resetApi()
        return
      }
      if (profile.kind === 'fnos') {
        try {
          this.fnosEndpoint = await resolveFnOSEndpoint(profile)
        } catch {
          this.fnosEndpoint = null
        }
        if (!this.fnosEndpoint) {
          await this.applyTrustedHosts([])
          resetApi()
          return
        }
        const trustedHosts: string[] = []
        if (profile.allowSelfSigned && this.fnosEndpoint.lan) {
          const host = httpsHost(this.fnosEndpoint.originBase)
          if (host) trustedHosts.push(host)
        }
        await this.applyTrustedHosts(trustedHosts)
        configureApi({
          baseUrl: `${this.fnosEndpoint.gatewayBase}api/v1`,
          mode: 'fnos',
          onUnauthorized: () => {
            void this.handleUnauthorized()
          },
        })
        return
      }
      this.fnosEndpoint = null
      const standardHosts: string[] = []
      if (profile.allowSelfSigned) {
        const host = httpsHost(profile.baseUrl)
        if (host) standardHosts.push(host)
      }
      await this.applyTrustedHosts(standardHosts)
      configureApi({
        baseUrl: `${profile.baseUrl}/api/v1`,
        mode: 'bearer',
        getToken: () => this.token,
        onUnauthorized: () => {
          void this.handleUnauthorized()
        },
      })
    },

    async refreshFnOSEndpoint() {
      if (this.activeServer?.kind !== 'fnos') return
      clearFnOSEndpointCache(this.activeId ?? undefined)
      await this.configureActive()
    },

    async applyTrustedHosts(hosts: string[]) {
      this.trustedHosts = hosts.filter(Boolean)
      await this.syncTrustedHosts()
    },

    async syncTrustedHosts() {
      const baseHosts = this.trustedHosts.filter(
        (host) => !this.excludedTrustedHosts.includes(host),
      )
      const hosts = Array.from(
        new Set([...baseHosts, ...this.temporaryTrustedHosts].filter(Boolean)),
      )
      try {
        await native.setTrustedHosts(hosts)
      } catch {
        /* optional on older clients */
      }
    },

    async setTemporaryTrustedHost(host?: string | null, excludedHost?: string | null) {
      this.temporaryTrustedHosts = host ? [host] : []
      this.excludedTrustedHosts = excludedHost ? [excludedHost] : []
      await this.syncTrustedHosts()
    },

    async clearTemporaryTrustedHost() {
      this.temporaryTrustedHosts = []
      this.excludedTrustedHosts = []
      await this.syncTrustedHosts()
    },

    async checkFnOSSession(): Promise<boolean> {
      const profile = this.activeServer
      if (!profile || profile.kind !== 'fnos') return false
      if (!this.fnosEndpoint) {
        await this.configureActive()
      }
      const endpoint = this.fnosEndpoint
      if (!endpoint) return false
      try {
        const result = await native.probe(`${endpoint.gatewayBase}api/v1/me`, 5000)
        if (result.status < 200 || result.status >= 300) return false
        const data = JSON.parse(result.body) as { user?: unknown }
        return Boolean(data && data.user)
      } catch {
        return false
      }
    },

    async login(username: string, password: string): Promise<unknown> {
      const profile = this.activeServer
      if (!profile || profile.kind !== 'standalone') {
        throw new Error('当前服务器不支持账号登录')
      }
      await this.configureActive()
      const { data } = await api.post<LoginResponse>('/auth/app/login', {
        username,
        password,
        device_name: 'Android APP',
      })
      await this.saveToken(profile.id, data.token, data.expires_at)
      profile.usernameHint = username
      await this.persistProfiles()
      return data.me
    },

    async refreshToken() {
      const profile = this.activeServer
      if (!profile || !this.token) return
      const { data } = await api.post<RefreshResponse>('/auth/app/refresh')
      await this.saveToken(profile.id, data.token, data.expires_at)
    },

    async logout() {
      const profile = this.activeServer
      if (profile?.kind === 'fnos') {
        await clearFnOSCookies(profile)
        clearAssetCache()
        resetSessionStores()
        await this.configureActive()
        return
      }
      try {
        if (this.token) await api.post('/auth/app/logout')
      } catch {
        /* 令牌可能已失效 */
      }
      if (profile) await this.clearStoredToken(profile.id)
      resetApi()
      clearAssetCache()
      resetSessionStores()
    },

    async handleUnauthorized() {
      const profile = this.activeServer
      if (profile?.kind === 'fnos') {
        clearAssetCache()
        resetSessionStores()
        if (typeof window !== 'undefined') {
          window.dispatchEvent(new Event('arsenal:unauthorized'))
        }
        return
      }
      if (profile) await this.clearStoredToken(profile.id)
      resetApi()
      clearAssetCache()
      resetSessionStores()
      if (typeof window !== 'undefined') {
        window.dispatchEvent(new Event('arsenal:unauthorized'))
      }
    },
  },
})
