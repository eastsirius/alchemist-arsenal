import { defineStore } from 'pinia'
import api, { isBearerMode, isFnOSMode } from '@/api/client'
import type { Me } from '@/api/types'

export const useAuthStore = defineStore('auth', {
  state: () => ({
    me: null as Me | null,
    loaded: false,
  }),
  getters: {
    user: (state) => state.me?.user ?? null,
    superAdminMode: (state) => state.me?.super_admin_mode ?? false,
    canToggleSuperAdmin: (state) => state.me?.can_toggle_super_admin ?? false,
    isPlatformAdmin: (state) => state.me?.user.is_platform_admin ?? false,
  },
  actions: {
    setSession(me: Me) {
      this.me = me
      this.loaded = true
    },
    async fetchMe() {
      const { data } = await api.get<Me>('/me')
      this.me = data
      this.loaded = true
      return data
    },
    async login(username: string, password: string) {
      const { data } = await api.post<Me>('/auth/login', { username, password })
      this.me = data
      this.loaded = true
      return data
    },
    async setup(password: string, displayName: string) {
      const { data } = await api.post<Me>('/setup/admin', {
        password,
        display_name: displayName,
      })
      this.me = data
      this.loaded = true
      return data
    },
    async logout() {
      if (isBearerMode() || isFnOSMode()) {
        const { useServerStore } = await import('./server')
        await useServerStore().logout()
      } else {
        try {
          await api.post('/auth/logout')
        } catch {
          /* ignore */
        }
      }
      this.me = null
      this.loaded = false
    },
    async changePassword(oldPassword: string, newPassword: string) {
      await api.post('/auth/password', {
        old_password: oldPassword,
        new_password: newPassword,
      })
    },
    async toggleSuperAdmin(enabled: boolean) {
      const { data } = await api.post<{ enabled: boolean }>('/system/super-admin-mode', { enabled })
      if (this.me) {
        this.me.super_admin_mode = data.enabled
      }
      return data.enabled
    },
  },
})
