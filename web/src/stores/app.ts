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
    authSource: (state) => state.info?.auth_source ?? 'local',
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
