declare const __APP_TARGET__: 'web' | 'app'

export const APP_TARGET: 'web' | 'app' =
  typeof __APP_TARGET__ === 'undefined' ? 'web' : __APP_TARGET__

const devAppPreview =
  import.meta.env.DEV &&
  typeof window !== 'undefined' &&
  new URLSearchParams(window.location.search).get('app') === '1'

export const isAppBuild = APP_TARGET === 'app' || devAppPreview
