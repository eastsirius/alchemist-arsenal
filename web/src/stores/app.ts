import { defineStore } from 'pinia'
import api from '@/api/client'
import type { PublicInfo } from '@/api/types'

export const useAppStore = defineStore('app', {
  state: () => ({
    info: null as PublicInfo | null,
    loaded: false,
  }),
  getters: {
    mode: (state): 'standalone' | 'fnos' => state.info?.mode ?? 'standalone',
    version: (state) => state.info?.version ?? '',
    setupRequired: (state) => state.info?.setup_required ?? false,
    smartAddEnabled: (state) => state.info?.smart_add_enabled ?? false,
    authSource: (state) => state.info?.auth_source ?? 'local',
    serverName: (state) => state.info?.server_name ?? '炼金术士的军火库',
    appDownloadUrl: (state) => state.info?.app_download_url ?? '',
    appAuth: (state) => state.info?.app_auth ?? true,
    locales: (state) => state.info?.locales ?? ['zh-CN'],
  },
  actions: {
    async loadPublicInfo(force = false) {
      if (this.loaded && !force) return this.info
      const { data } = await api.get<PublicInfo>('/system/public-info')
      this.info = data
      this.loaded = true
      return data
    },
  },
})
