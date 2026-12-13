import { defineStore } from 'pinia'

export type ThemeMode = 'system' | 'light' | 'dark'

const STORAGE_KEY = 'arsenal.theme'
const media = typeof window !== 'undefined' ? window.matchMedia('(prefers-color-scheme: dark)') : null

function storedMode(): ThemeMode {
  try {
    const raw = localStorage.getItem(STORAGE_KEY)
    if (raw === 'light' || raw === 'dark' || raw === 'system') return raw
  } catch {
    /* ignore */
  }
  return 'system'
}

export const useThemeStore = defineStore('theme', {
  state: () => ({
    mode: storedMode() as ThemeMode,
    systemDark: media?.matches ?? false,
    initialized: false,
  }),
  getters: {
    dark: (state): boolean =>
      state.mode === 'dark' || (state.mode === 'system' && state.systemDark),
  },
  actions: {
    init() {
      if (this.initialized) return
      this.initialized = true
      media?.addEventListener('change', (event) => {
        this.systemDark = event.matches
        this.apply()
      })
      this.apply()
    },
    setMode(mode: ThemeMode) {
      this.mode = mode
      try {
        localStorage.setItem(STORAGE_KEY, mode)
      } catch {
        /* ignore */
      }
      this.apply()
    },
    toggle() {
      this.setMode(this.dark ? 'light' : 'dark')
    },
    cycle() {
      const order: ThemeMode[] = ['system', 'light', 'dark']
      const index = order.indexOf(this.mode)
      this.setMode(order[(index + 1) % order.length])
    },
    apply() {
      if (typeof document === 'undefined') return
      const dark = this.dark
      const root = document.documentElement
      root.classList.toggle('dark', dark)
      root.dataset.theme = dark ? 'dark' : 'light'
      root.style.colorScheme = dark ? 'dark' : 'light'
      const meta = document.querySelector('meta[name="theme-color"]')
      if (meta) meta.setAttribute('content', dark ? '#121009' : '#f6f1e7')
    },
  },
})
