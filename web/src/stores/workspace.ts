import { defineStore } from 'pinia'
import api from '@/api/client'
import type { Workspace } from '@/api/types'

const LAST_WORKSPACE_KEY = 'arsenal.lastWorkspaceId'

export const useWorkspaceStore = defineStore('workspace', {
  state: () => ({
    list: [] as Workspace[],
    loaded: false,
  }),
  getters: {
    lastWorkspaceId(): number | null {
      const raw = localStorage.getItem(LAST_WORKSPACE_KEY)
      const id = raw ? Number(raw) : NaN
      return Number.isFinite(id) ? id : null
    },
  },
  actions: {
    async load() {
      const { data } = await api.get<Workspace[]>('/workspaces')
      this.list = data
      this.loaded = true
      return data
    },
    async create(name: string, description: string) {
      const { data } = await api.post<Workspace>('/workspaces', { name, description })
      this.list.push(data)
      return data
    },
    async get(id: number) {
      const { data } = await api.get<Workspace>(`/workspaces/${id}`)
      const index = this.list.findIndex((item) => item.id === id)
      if (index >= 0) {
        this.list[index] = data
      } else {
        this.list.push(data)
      }
      return data
    },
    async update(id: number, payload: Partial<Pick<Workspace, 'name' | 'description' | 'global_role'>>) {
      const { data } = await api.patch<Workspace>(`/workspaces/${id}`, payload)
      const index = this.list.findIndex((item) => item.id === id)
      if (index >= 0) {
        this.list[index] = data
      }
      return data
    },
    async remove(id: number) {
      await api.delete(`/workspaces/${id}`)
      this.list = this.list.filter((item) => item.id !== id)
      if (this.lastWorkspaceId === id) {
        localStorage.removeItem(LAST_WORKSPACE_KEY)
      }
    },
    targetId(): number | null {
      const remembered = this.lastWorkspaceId
      const target = this.list.find((item) => item.id === remembered) ?? this.list[0]
      return target?.id ?? null
    },
    async transfer(id: number, username: string) {
      const { data } = await api.post<Workspace>(`/workspaces/${id}/transfer`, { username })
      const index = this.list.findIndex((item) => item.id === id)
      if (index >= 0) {
        this.list[index] = data
      }
      return data
    },
    remember(id: number) {
      localStorage.setItem(LAST_WORKSPACE_KEY, String(id))
    },
  },
})
