/// <reference types="vite/client" />

declare module '*.vue' {
  import type { DefineComponent } from 'vue'
  const component: DefineComponent<Record<string, unknown>, Record<string, unknown>, unknown>
  export default component
}

declare module '*.ttf?url' {
  const src: string
  export default src
}

declare const __APP_TARGET__: 'web' | 'app'

declare global {
  interface Window {
    __ARSENAL_BASE__?: string
  }
}

export {}
